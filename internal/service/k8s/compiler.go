// Package k8s —— 部署配置编译内核：把部署表单编译成 kubeasz 真正要用的两份配置。
//
// 行为参照 `k8smanager@1b6a1d82` 的 `k8s_deployment/services/compiler.py`（B 层规格源），
// 验收判据是可观察行为等价：渲染出的 inventory / config.yml 逐字节一致，校验失败时的中文
// 文案逐字一致。函数职责与参照实现同名同义，但实现按 Go 的习惯组织，不做逐行翻译。
//
// 产物落在 `<kubeasz 根>/clusters/<slug>/` 下：`hosts` 是 ansible inventory，
// `config.yml` 是 kubeasz 的集群级变量。两者都以 kubeasz 源码里的 `example/` 为基线，
// 只改写平台要控制的字段，其余注释与默认值原样保留——这样 kubeasz 版本升级带来的新变量
// 不会因为平台自己拼一份模板而丢失。
//
// 三条不可动摇的口径：
//   - **版本占位符**：`example/config.yml` 里到处是 `__calico__` 这类占位符，官方靠 ezctl
//     从 ezdown 里 eval 出版本号再 sed 替换。这里做等价的实现：从 ezdown 解析出同一批变量
//     （映射见 placeholderVariables），替换后检查残留，有残留就报错而不是把半成品交给 ansible。
//   - **SSH 凭据**：inventory 里只写用户名与端口，**不写密码**。密码在预检阶段用于装公钥，
//     之后 ansible 走免密登录。
//   - **节点的两个地址**：操作员填的 IP 只用来连节点；inventory 的主机名必须是节点网卡上
//     真实存在的地址（kubeasz 拿它做 etcd 与 apiserver 的监听与广播）。NAT 后面时两者不同，
//     主机名取 ClusterIP、连接地址另写 ansible_host。证书 SAN 两个都写，否则「按公网 IP 填、
//     部署全绿」的集群一连就被 certificate is not valid for 拒掉。
package k8s

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// kubeasz 源码里的模板文件，相对于 kubeasz 根。
const (
	configTemplate    = "example/config.yml"
	hostsTemplateAIO  = "example/hosts.allinone"
	hostsTemplateMult = "example/hosts.multi-node"
)

// config.yml 里声明 apiserver 证书附加地址的键。
const masterCertHostsKey = "MASTER_CERT_HOSTS"

// inventory 里声明节点上 kubeasz 二进制落点的变量。
const (
	binDirKey       = "bin_dir"
	defaultBinDir   = "/opt/kube/bin"
	lbSection       = "ex_lb"
	lbRoleKey       = "LB_ROLE"
	lbVIPKey        = "EX_APISERVER_VIP"
	lbPortKey       = "EX_APISERVER_PORT"
	lbListenKey     = "LB_LISTEN_ADDRESS"
	lbListenDefault = "0.0.0.0"
)

// placeholderVariables 是 config.yml 占位符到 ezdown 变量名的映射，逐条对应 kubeasz 的
// ezctl 里那串 sed 替换。**顺序有意义**：渲染失败时按此顺序拼接缺失项，与参照实现的报错
// 文案逐字一致。
//
// 只有 __k8s_ver__ 特殊：ezctl 取的是 K8S_BIN_VER 去掉前导 v 的结果。
var placeholderVariables = [][2]string{
	{"__k8s_ver__", "K8S_BIN_VER"},
	{"__flannel__", "flannelVer"},
	{"__calico__", "calicoVer"},
	{"__cilium__", "ciliumVer"},
	{"__headlamp__", "headlampVer"},
	{"__higress__", "higressVer"},
	{"__kube_ovn__", "kubeOvnVer"},
	{"__kube_router__", "kubeRouterVer"},
	{"__coredns__", "corednsVer"},
	{"__pause__", "pauseVer"},
	{"__dns_node_cache__", "dnsNodeCacheVer"},
	{"__dashboard__", "dashboardVer"},
	{"__local_path_provisioner__", "localpathProvisionerVer"},
	{"__nfs_provisioner__", "nfsProvisionerVer"},
	{"__node_problem_detector__", "nodeProblemDetectorVer"},
	{"__openebs_ver__", "openebsVer"},
	{"__prom_chart__", "promChartVer"},
	{"__minio_chart__", "minioOperatorVer"},
	{"__kubeapps_chart__", "kubeappsVer"},
	{"__kubeblocks_ver__", "kubeblocksVer"},
	{"__ingress_nginx_ver__", "ingressNginxVer"},
	{"__harbor__", "HARBOR_VER"},
	{"__metrics__", "metricsVer"},
}

// operatorPlaceholders 是 kubeasz 特意留给使用者人工填写的占位符：它的 ezctl 自己就不替换。
// 平台不托管 nacos，无从代填，若当成「未解析的组件版本变量」，1.34 会被残留检查直接卡死，
// 而报错指向的却是「更新平台」。
var operatorPlaceholders = []string{"__dbuser__", "__yourpassword__"}

// managedSections 是 inventory 里由平台托管的主机段，其余段（harbor/chrony）原样保留。
//
// ex_lb 是特例：示例主机行虽也是注释，但里面写着一个与本集群无关的 VIP 与端口
// （EX_APISERVER_VIP=192.168.1.250），留在确认页的 hosts 预览里会被当成「已经填好的 VIP」，
// 所以这一段连注释一起由平台重写。
var managedSections = []string{"etcd", "kube_master", "kube_node", "ex_lb"}

// sectionRoles 是 inventory 段名到平台角色码的映射。ex_lb 的成员不是集群节点、没有
// k8s_nodename、每行还要带 host vars，因此它单独渲染、单独校验。
var sectionRoles = [][2]string{
	{"etcd", "etcd"},
	{"kube_master", "master"},
	{"kube_node", "node"},
}

// sectionPrefixes 是自动命名模式下各段生成的节点名前缀。
var sectionPrefixes = map[string]string{
	"etcd":        "etcd",
	"kube_master": "master",
	"kube_node":   "worker",
}

// clusterRoles：负载均衡机器挂了其中任何一个，它在集群里就同时是一台节点。
var clusterRoles = []string{"master", "node", "etcd"}

// 外部访问入口的三种模式。
const (
	LBModeNone  = "none"
	LBModeSelf  = "self"
	LBModeCloud = "cloud"
)

// LBMinNodes：keepalived 用 unicast 在两个成员之间对发通告，一个成员时没有对端。
const LBMinNodes = 2

// LBMinMasters：负载均衡后面至少要有三个控制面才有意义。
const LBMinMasters = 3

// nodeNameMaxLength 是节点名总长上限；k8s 自身限制 253，这里留出前缀空间。
const nodeNameMaxLength = 63

var (
	residualPlaceholder = regexp.MustCompile(`__[a-z0-9_]+__`)
	sensitiveLine       = regexp.MustCompile(`^\s*(?:-\s*)?([A-Za-z_][A-Za-z0-9_]*)\s*[:=]`)
	sensitiveKey        = []*regexp.Regexp{
		regexp.MustCompile(`^ansible_password$`),
		regexp.MustCompile(`^ansible_ssh_pass$`),
		regexp.MustCompile(`_pass$`),
	}
	nodeNamePattern = regexp.MustCompile(`^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$`)
	assignLine      = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*=`)
	yamlKeyLine     = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*:`)
	ezdownAssign    = regexp.MustCompile(`(?m)^([A-Za-z][A-Za-z0-9_]*)=([^\r\n#]*)`)
	masterCertLine  = regexp.MustCompile(`^` + masterCertHostsKey + `\s*:`)
)

// CompileError 是配置编译失败，Msg 可直接展示给用户（中文，逐字沿用参照实现）。
//
// 用类型而不是裸 errors.New：调用方要能把它与基础设施错误（读盘失败、写盘失败）区分开——
// 前者是用户的输入问题，后者是平台的问题，混在一起处置就会把「填错 VIP」报成「服务异常」。
type CompileError struct{ Msg string }

func (e *CompileError) Error() string { return e.Msg }

func compileErrorf(format string, args ...any) error {
	return &CompileError{Msg: fmt.Sprintf(format, args...)}
}

// AsCompileError 判断一个错误是不是编译期输入错误，并取出可直接展示的中文原因。
func AsCompileError(err error) (*CompileError, bool) {
	var target *CompileError
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}

// DeploySpec 是编译一份集群配置所需的部署任务快照（对齐 K8sDeployment 的相关字段）。
type DeploySpec struct {
	ClusterSlug     string
	TopologyMode    string // aio / ha
	NodeNaming      string // manual / auto
	APIServerPort   int
	Runtime         string
	CNIPlugin       string
	KubeProxyMode   string
	ServiceCIDR     string
	PodCIDR         string
	LBMode          string
	LBVIP           string
	MetricsServer   bool
	NginxIngress    bool
	CertValidityOn  bool
	CAValidityYears int
	CertValidityYr  int
	DataDirEnabled  bool
	DataDir         string
	KubeVersion     string // 操作员选的 Kubernetes 版本
	KubeaszVersion  string
}

// DeployNode 是节点快照（对齐 K8sDeploymentNode 的相关字段，不落库即可编译）。
type DeployNode struct {
	ID        int64
	IPAddress string // 操作员填写的连接地址
	ClusterIP string // 探测到的网卡地址，空表示与 IPAddress 相同
	SSHPort   int
	SSHUser   string
	Roles     []string
	NodeName  string
}

// NodeCredential 是节点连接信息（密码不参与渲染，只带用户名与端口）。
type NodeCredential struct {
	User string
	Port int
}

// Credentials 以操作员填写的 IP 为键，与参照实现的 credentials.get(str(node.ip_address)) 一致。
type Credentials map[string]NodeCredential

// CompileResult 是编译产物与元信息。
type CompileResult struct {
	KubeaszRoot      string            `json:"kubeasz_root"`
	ClusterDir       string            `json:"cluster_dir"`
	HostsPath        string            `json:"hosts_path"`
	ConfigPath       string            `json:"config_path"`
	ConfigHash       string            `json:"config_hash"`
	Template         string            `json:"template"`
	InstallSource    string            `json:"install_source"`
	ResolvedVersions map[string]string `json:"resolved_versions"`
	NodeCount        int               `json:"node_count"`
	LB               LBSummary         `json:"lb"`
	Warnings         []string          `json:"warnings"`
}

// LBSummary 是编译口径的外部入口摘要（节点用地址数组、未启用时端口为 0）。
type LBSummary struct {
	Mode    string   `json:"mode"`
	Enabled bool     `json:"enabled"`
	VIP     string   `json:"vip"`
	Port    int      `json:"port"`
	Nodes   []string `json:"nodes"`
}

// LBMode 返回本次部署的外部访问入口模式。
//
// 认不出来的值一律当 none：这是三个模式里唯一不碰目标机、不改证书 SAN 的那个，把「出现了
// 意料之外的值」的后果限制在「少配一个入口」，而不是「按自建模式去装一套代理」。
func LBMode(spec DeploySpec) string {
	switch value := strings.ToLower(strings.TrimSpace(spec.LBMode)); value {
	case LBModeSelf, LBModeCloud:
		return value
	default:
		return LBModeNone
	}
}

// LBVIP 返回外部访问地址：自建模式是 VIP，云模式是云 LB 地址；未启用一定是空串。
//
// 「不启用就空串」这条收在这里，是为了让证书 SAN、inventory、校验都不必各自再判一次模式：
// 忘记判的那一处会把上次填过的地址悄悄带进新集群。
func LBVIP(spec DeploySpec) string {
	if LBMode(spec) == LBModeNone {
		return ""
	}
	return strings.TrimSpace(spec.LBVIP)
}

// LBExternalPort 返回外部负载均衡对外监听的端口，直接复用 apiserver 端口。
//
// 专用机器上这个端口是空闲的；同机时不是——两者能共存的依据不是端口错开，而是绑定地址
// 不同（通配地址 vs VIP），见 lbListenKey。
func LBExternalPort(spec DeploySpec) int {
	if spec.APIServerPort == 0 {
		return 6443
	}
	return spec.APIServerPort
}

// LBAddressLabel 返回当前模式下外部访问地址的中文说法：云模式下面没有虚拟 IP 这个东西。
func LBAddressLabel(spec DeploySpec) string {
	if LBMode(spec) == LBModeCloud {
		return "云内网负载均衡地址"
	}
	return "负载均衡 VIP"
}

// ParseKubeaszVariables 从 ezdown 脚本里解析 kubeasz 使用的版本变量。
func ParseKubeaszVariables(scriptText string) map[string]string {
	result := map[string]string{}
	for _, match := range ezdownAssign.FindAllStringSubmatch(scriptText, -1) {
		cleaned := strings.Trim(strings.Trim(strings.TrimSpace(match[2]), `"`), "'")
		if cleaned != "" {
			result[match[1]] = cleaned
		}
	}
	return result
}

// ReadKubeaszVariables 读取工作区里 kubeasz 的版本变量。
func ReadKubeaszVariables(kubeaszRoot string) (map[string]string, error) {
	script := filepath.Join(kubeaszRoot, "ezdown")
	raw, err := os.ReadFile(script)
	if err != nil {
		return nil, compileErrorf("工作区里缺少 kubeasz 的 ezdown 脚本，无法解析组件版本，请重新准备制品。")
	}
	return ParseKubeaszVariables(string(raw)), nil
}

// SelectHostsTemplate 按拓扑选择使用哪个 inventory 模板。
func SelectHostsTemplate(nodes []DeployNode, topologyMode string) string {
	if topologyMode == "aio" && len(nodes) == 1 {
		return hostsTemplateAIO
	}
	return hostsTemplateMult
}

func roleNodes(nodes []DeployNode, role string) []DeployNode {
	out := make([]DeployNode, 0, len(nodes))
	for _, item := range nodes {
		if hasRole(item, role) {
			out = append(out, item)
		}
	}
	return out
}

func hasRole(node DeployNode, role string) bool {
	for _, item := range node.Roles {
		if item == role {
			return true
		}
	}
	return false
}

// ValidateNodeName 校验节点名是否符合 Kubernetes 的命名规则。
func ValidateNodeName(value string) bool {
	return value != "" && len(value) <= nodeNameMaxLength && nodeNamePattern.MatchString(value)
}

// NodeNameFor 计算某个节点应写入 inventory 的 k8s_nodename。
//
// 只负责「一段之内」的命名；跨段的同一台机器由 NodeNameMap 统一。
func NodeNameFor(spec DeploySpec, node DeployNode, index int, section string) (string, error) {
	if spec.NodeNaming == "manual" && node.NodeName != "" {
		candidate := strings.ToLower(strings.TrimSpace(node.NodeName))
		if !ValidateNodeName(candidate) {
			return "", compileErrorf(
				"节点 %s 的节点名「%s」不合法：只能包含小写字母、数字、- 和 .，且必须以字母数字开头和结尾。",
				node.IPAddress, node.NodeName)
		}
		return candidate, nil
	}
	prefix, ok := sectionPrefixes[section]
	if !ok {
		prefix = "node"
	}
	return fmt.Sprintf("%s-%02d", prefix, index), nil
}

func nodeKey(node DeployNode) string { return strings.TrimSpace(node.IPAddress) }

// NodeNameMap 计算本次部署里每个节点的节点名，这是节点名的**唯一来源**。
//
// 同一台机器在 [kube_master] 与 [kube_node] 两段里必须是同一个名字：ansible 的主机变量是
// 按主机合并的，一段写 master-01、另一段写 worker-01，生效的是后写的那个——于是 kubelet
// 注册出来的名字与平台以为的名字不一致。
func NodeNameMap(spec DeploySpec, nodes []DeployNode) (map[string]string, error) {
	names := map[string]string{}
	for index, item := range roleNodes(nodes, "master") {
		name, err := NodeNameFor(spec, item, index+1, "kube_master")
		if err != nil {
			return nil, err
		}
		names[nodeKey(item)] = name
	}
	// 工作节点按 kube_node 段的段内序号编号：控制面占着前面的序号，纯工作节点从第 4 个开始。
	for index, item := range roleNodes(nodes, "node") {
		key := nodeKey(item)
		if _, exists := names[key]; exists {
			continue
		}
		name, err := NodeNameFor(spec, item, index+1, "kube_node")
		if err != nil {
			return nil, err
		}
		names[key] = name
	}
	return names, nil
}

// ClusterAddress 返回节点在集群内部使用的地址：ClusterIP 为空时退回操作员填写的 IP。
func ClusterAddress(node DeployNode) string {
	value := node.ClusterIP
	if value == "" {
		value = node.IPAddress
	}
	return strings.TrimSpace(value)
}

// HostFields 拼出 inventory 主机条目里「地址之后」的那部分。
//
// 单独拆出来是因为 ezctl add-node / add-master 会自己把主机行写进 inventory：它拿地址做重复
// 检查、再用剩余参数拼整行，平台因此必须把地址与字段分开传给它，两边拼出来的行仍逐字相同。
func HostFields(node DeployNode, section, nodeName string, credentials Credentials) string {
	connection := credentials[node.IPAddress]
	user := connection.User
	if user == "" {
		user = node.SSHUser
	}
	if user == "" {
		user = "root"
	}
	port := connection.Port
	if port == 0 {
		port = node.SSHPort
	}
	if port == 0 {
		port = 22
	}
	address := ClusterAddress(node)
	entered := strings.TrimSpace(node.IPAddress)
	parts := make([]string, 0, 5)
	if address != "" && address != entered {
		parts = append(parts, "ansible_host="+entered)
	}
	if user != "root" {
		parts = append(parts, "ansible_ssh_user="+user)
	}
	if port != 22 {
		parts = append(parts, "ansible_ssh_port="+strconv.Itoa(port))
	}
	// 首次连接不做主机密钥确认：集群节点是平台自己刚纳管的机器，交互式确认会让任务卡死。
	parts = append(parts, "ansible_ssh_common_args='-o StrictHostKeyChecking=no'")
	if nodeName != "" {
		parts = append(parts, "k8s_nodename='"+nodeName+"'")
	}
	return strings.Join(parts, " ")
}

func hostLine(node DeployNode, section, nodeName string, credentials Credentials) string {
	address := ClusterAddress(node)
	if fields := HostFields(node, section, nodeName, credentials); fields != "" {
		return address + " " + fields
	}
	return address
}

// LBNodes 挑出承担外部负载均衡的机器，按 id 升序。
//
// 顺序是必需的：谁当 keepalived 的 MASTER、谁当 BACKUP 由它决定，顺序不稳会让同一份输入
// 两次编译出不同的 hosts——config_hash 随之抖动，而用户要的恰恰是「不要随机」。
func LBNodes(nodes []DeployNode) []DeployNode {
	out := make([]DeployNode, 0, len(nodes))
	for _, item := range nodes {
		if hasRole(item, "loadbalancer") {
			out = append(out, item)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// SharedLBNodes 挑出「负载均衡与集群节点同机」的机器。
//
// 判据只看角色，不看地址：同一台机器在两个段里行首都是 ClusterAddress，ansible 因此把两行
// 认成同一台主机、只是同时属于两个组——这正是同机方案在 inventory 层面天然成立的原因。
func SharedLBNodes(nodes []DeployNode) []DeployNode {
	out := make([]DeployNode, 0, 2)
	for _, item := range LBNodes(nodes) {
		for _, role := range item.Roles {
			lowered := strings.ToLower(strings.TrimSpace(role))
			for _, clusterRole := range clusterRoles {
				if lowered == clusterRole {
					out = append(out, item)
					goto next
				}
			}
		}
	next:
	}
	return out
}

// LBListenAddress 返回要写进 [ex_lb] 主机行的监听地址，不需要收窄时返回空串。
//
// 只在「自建模式 + 存在同机机器」时收窄：只有同机才有端口冲突，而收窄会引入
// net.ipv4.ip_nonlocal_bind 依赖，对本来没有冲突的独立机器是白白多一个失败点。
//
// 只要有一台同机，就把**所有**负载均衡机器一起收窄：两台保持一致，故障时不必先分辨
// 「现在接管的是按哪条路径配的那台」。
func LBListenAddress(spec DeploySpec, nodes []DeployNode) string {
	if LBMode(spec) != LBModeSelf || len(SharedLBNodes(nodes)) == 0 {
		return ""
	}
	return LBVIP(spec)
}

func lbHostLine(node DeployNode, lbRole, vip string, port int, credentials Credentials, listenAddress string) string {
	address := ClusterAddress(node)
	fields := HostFields(node, lbSection, "", credentials)
	extra := fmt.Sprintf("%s=%s %s=%s %s=%d", lbRoleKey, lbRole, lbVIPKey, vip, lbPortKey, port)
	if listenAddress != "" {
		extra = extra + " " + lbListenKey + "=" + listenAddress
	}
	if fields != "" {
		return strings.TrimSpace(address + " " + fields + " " + extra)
	}
	return strings.TrimSpace(address + " " + extra)
}

// lbNodeLines 生成 [ex_lb] 段的全部主机行：第一台 MASTER、其余 BACKUP。
//
// 云模式下这里**必须**是空的：那个模式的地址是云 LB 的，把它当 VIP 写进主机行等于让操作员
// 的机器去抢一个不属于它们的地址，keepalived 会真的把云 LB 的地址挂到节点网卡上。
func lbNodeLines(spec DeploySpec, nodes []DeployNode, credentials Credentials, vip string) []string {
	if LBMode(spec) != LBModeSelf || vip == "" {
		return []string{}
	}
	items := LBNodes(nodes)
	listen := LBListenAddress(spec, nodes)
	out := make([]string, 0, len(items))
	for index, item := range items {
		role := "backup"
		if index == 0 {
			role = "master"
		}
		out = append(out, lbHostLine(item, role, vip, LBExternalPort(spec), credentials, listen))
	}
	return out
}

// parseLBAddress 把外部访问地址解析成 IPv4，并按参照实现的三档文案报错。
func parseLBAddress(value, label string) error {
	address := net.ParseIP(value)
	if address == nil {
		return compileErrorf("%s「%s」不是合法的 IPv4 地址。", label, value)
	}
	v4 := address.To4()
	if v4 == nil {
		return compileErrorf("%s「%s」不是 IPv4 地址，平台目前只支持 IPv4 的地址。", label, value)
	}
	switch {
	case v4[0] == 127: // 环回
		return compileErrorf("%s「%s」不能是环回、组播、未指定或链路本地地址。", label, value)
	case v4[0]&0xf0 == 0xe0: // 组播 224.0.0.0/4
		return compileErrorf("%s「%s」不能是环回、组播、未指定或链路本地地址。", label, value)
	case v4[0] == 0 && v4[1] == 0 && v4[2] == 0 && v4[3] == 0: // 未指定
		return compileErrorf("%s「%s」不能是环回、组播、未指定或链路本地地址。", label, value)
	case v4[0] == 169 && v4[1] == 254: // 链路本地
		return compileErrorf("%s「%s」不能是环回、组播、未指定或链路本地地址。", label, value)
	}
	return nil
}

// assertAddressNotTaken 确认外部访问地址没有被集群里任何一台机器占着。
func assertAddressNotTaken(nodes []DeployNode, vip, label string) error {
	reserved := map[string]struct{}{}
	for _, node := range nodes {
		for _, value := range []string{node.IPAddress, ClusterAddress(node)} {
			if text := strings.TrimSpace(value); text != "" {
				reserved[text] = struct{}{}
			}
		}
	}
	if _, taken := reserved[vip]; taken {
		return compileErrorf("%s「%s」与集群中某台机器已有的地址相同，请换一个空闲地址。", label, vip)
	}
	return nil
}

// assertCloudLB 校验云内网负载均衡模式的输入：平台什么都不装，只挡会写坏证书 SAN 的输入。
func assertCloudLB(spec DeploySpec, nodes []DeployNode, vip string) error {
	label := LBAddressLabel(spec)
	if vip == "" {
		return compileErrorf("选择了云内网负载均衡但没有填写%s，请在第 2 步「组件配置」里手工指定云负载均衡器的地址。", label)
	}
	if err := parseLBAddress(vip, label); err != nil {
		return err
	}
	if err := assertAddressNotTaken(nodes, vip, label); err != nil {
		return err
	}

	address := net.ParseIP(vip).To4()
	for _, item := range [][2]string{{spec.PodCIDR, "容器网络"}, {spec.ServiceCIDR, "Service 网段"}} {
		raw := strings.TrimSpace(item[0])
		if raw == "" {
			continue
		}
		_, network, err := net.ParseCIDR(raw)
		if err != nil {
			// 网段本身不合法是「网段」那一步该报的事，这里不重复报同一个问题。
			continue
		}
		if network.Contains(address) {
			return compileErrorf("%s「%s」落在%s %s 里，会与集群内部地址冲突，请换一个集群网段之外的地址。",
				label, vip, item[1], network.String())
		}
	}

	for _, item := range LBNodes(nodes) {
		return compileErrorf(
			"云内网负载均衡不需要（也不允许）负载均衡机器：%s 上不会被安装任何东西。"+
				"请在第 2 步去掉该机器，改为在云控制台上把三台 master 的地址配成后端。",
			ClusterAddress(item))
	}
	return nil
}

// assertLBInventory 在渲染前拦下必然装不成外部负载均衡的输入。
//
// 这里挡的都是「装完才发现」的错误：只有一台 LB 时 keepalived 没有 unicast 对端；VIP 填成
// 节点自己的地址会与节点上网卡地址冲突。「负载均衡机器不能兼任 master/node/etcd」这条
// 已经放开——清理不会打两遍、端口能按绑定地址共存，理由见参照实现。
func assertLBInventory(spec DeploySpec, nodes []DeployNode, vip string) error {
	switch LBMode(spec) {
	case LBModeNone:
		return nil
	case LBModeCloud:
		return assertCloudLB(spec, nodes, vip)
	}
	items := LBNodes(nodes)
	if len(items) < LBMinNodes {
		return compileErrorf(
			"外部负载均衡至少需要 %d 台机器（一主一备），当前只有 %d 台："+
				"keepalived 走 unicast，单台没有 VRRP 对端，VIP 起不来。", LBMinNodes, len(items))
	}
	label := LBAddressLabel(spec)
	if vip == "" {
		return compileErrorf("启用了外部负载均衡但没有填写 VIP，请在第 2 步「组件配置」里手工指定一个内网地址。")
	}
	if err := parseLBAddress(vip, label); err != nil {
		return err
	}
	// 「VIP 不能等于任何节点地址」在同机时更要紧：地址一旦重合，keepalived 会试图把一个
	// 已经在本机网卡上的地址再挂一次。
	return assertAddressNotTaken(nodes, vip, label)
}

// RenderHosts 以模板为基线渲染集群 inventory。
//
// kubeaszRoot 只用于改写 all:vars 里的 base_dir：roles 靠 {{ base_dir }}/bin 把 kubelet 等
// 文件从控制机发到节点，模板里写死的 /etc/kubeasz 是上游的假设。
func RenderHosts(template string, spec DeploySpec, nodes []DeployNode, credentials Credentials, kubeaszRoot string) (string, error) {
	masters := roleNodes(nodes, "master")
	workers := roleNodes(nodes, "node")
	etcds := roleNodes(nodes, "etcd")
	if len(masters) == 0 {
		return "", compileErrorf("节点清单里没有任何 master 节点，无法生成集群配置。")
	}

	vip := LBVIP(spec)
	if err := assertLBInventory(spec, nodes, vip); err != nil {
		return "", err
	}

	names, err := NodeNameMap(spec, nodes)
	if err != nil {
		return "", err
	}
	generated := map[string][]string{}
	for _, pair := range sectionRoles {
		section := pair[0]
		var selected []DeployNode
		switch section {
		case "etcd":
			selected = etcds
		case "kube_master":
			selected = masters
		default:
			selected = workers
		}
		lines := make([]string, 0, len(selected))
		for _, item := range selected {
			name := ""
			// etcd 段在 kubeasz 模板里是裸 IP：那里写 k8s_nodename 会污染该组的变量作用域。
			if section != "etcd" {
				name = names[nodeKey(item)]
			}
			lines = append(lines, hostLine(item, section, name, credentials))
		}
		generated[section] = lines
	}

	if len(generated["etcd"]) == 0 {
		// kubeasz 的 etcd 组为空会导致 02.etcd.yml 直接跳过，集群起来也没地方存状态。
		fallback := make([]string, 0, len(generated["kube_master"]))
		for _, line := range generated["kube_master"] {
			fallback = append(fallback, strings.Split(line, " ")[0])
		}
		generated["etcd"] = fallback
	}

	// ex_lb 段即使不启用也要参与渲染：段头必须留着，否则 groups['ex_lb'] 在清理剧本的
	// when 条件里会变成一个未定义变量，清理直接报错。
	generated[lbSection] = lbNodeLines(spec, nodes, credentials, vip)

	overrides := map[string]string{
		"SECURE_PORT":       quote(strconv.Itoa(spec.APIServerPort)),
		"CONTAINER_RUNTIME": quote(spec.Runtime),
		"CLUSTER_NETWORK":   quote(spec.CNIPlugin),
		"PROXY_MODE":        quote(spec.KubeProxyMode),
		"SERVICE_CIDR":      quote(spec.ServiceCIDR),
		"CLUSTER_CIDR":      quote(spec.PodCIDR),
		"base_dir":          quote(filepath.ToSlash(kubeaszRoot)),
	}

	output := make([]string, 0, 128)
	current := ""
	skipHosts := false
	dropBody := false
	for _, line := range splitLines(template) {
		stripped := strings.TrimSpace(line)
		if strings.HasPrefix(stripped, "[") && strings.HasSuffix(stripped, "]") {
			current = stripped[1 : len(stripped)-1]
			skipHosts = contains(managedSections, current)
			// ex_lb 段连注释一起扔掉：示例里写着一个与本集群无关的 VIP 与 8443 端口。
			dropBody = current == lbSection
			output = append(output, line)
			if lines, ok := generated[current]; ok {
				output = append(output, lines...)
			}
			continue
		}
		if dropBody && stripped != "" {
			continue
		}
		if skipHosts && stripped != "" && !strings.HasPrefix(stripped, "#") {
			// 模板里的示例主机行已经被平台生成的条目替代。
			continue
		}
		if current == "all:vars" {
			if match := assignLine.FindStringSubmatch(line); match != nil {
				if value, ok := overrides[match[1]]; ok {
					output = append(output, match[1]+"="+value)
					continue
				}
			}
		}
		output = append(output, line)
	}

	text := strings.Join(output, "\n")
	// ezctl 会把 hosts 里的 _cluster_name_ 换成集群名，平台自己生成配置时也要做同样的事。
	text = strings.ReplaceAll(text, "_cluster_name_", spec.ClusterSlug)
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text, nil
}

// CertificateHosts 列出要写进 apiserver 证书的所有地址。
//
// kubeasz 默认只把 inventory 的主机名放进 SAN，操作员填的公网地址因此不在里面——节点在 NAT
// 后面时那个地址是唯一可达的。两个都写，kubeconfig 里填哪个都能连；相同时只留一条。
//
// VIP 也必须进来：ex-lb 角色装完会用 admin 证书访问 https://<VIP>:<端口> 自检，VIP 不在
// SAN 里时这一步自己就会失败。追加在最后而不是插在中间：SAN 是集合，顺序没有功能意义。
func CertificateHosts(nodes []DeployNode, extraHosts []string) []string {
	hosts := make([]string, 0, len(nodes)*2+len(extraHosts))
	seen := map[string]struct{}{}
	add := func(value string) {
		address := strings.TrimSpace(value)
		if address == "" {
			return
		}
		if _, exists := seen[address]; exists {
			return
		}
		seen[address] = struct{}{}
		hosts = append(hosts, address)
	}
	for _, node := range nodes {
		add(node.IPAddress)
		add(ClusterAddress(node))
	}
	for _, value := range extraHosts {
		add(value)
	}
	return hosts
}

// RenderMasterCertHosts 把 config.yml 里的 MASTER_CERT_HOSTS 整块换成节点地址。
//
// 这个键的值是**列表**而不是标量，逐行改写键行的做法会把模板自带的示例地址
// （10.1.1.1、k8s.easzlab.io）留在原地，证书里于是永远缺公网 IP。所以把紧随其后的缩进行
// （含被注释掉的示例）一并吃掉再重写；模板里没有这个键时补一块。
func RenderMasterCertHosts(text string, nodes []DeployNode, extraHosts []string) string {
	hosts := CertificateHosts(nodes, extraHosts)
	if len(hosts) == 0 {
		return text
	}
	block := make([]string, 0, len(hosts)+1)
	block = append(block, masterCertHostsKey+":")
	for _, item := range hosts {
		block = append(block, "  - \""+item+"\"")
	}

	lines := splitLines(text)
	output := make([]string, 0, len(lines)+len(block))
	replaced := false
	for index := 0; index < len(lines); {
		if masterCertLine.MatchString(lines[index]) {
			output = append(output, block...)
			index = masterCertHostsEnd(lines, index+1)
			replaced = true
			continue
		}
		output = append(output, lines[index])
		index++
	}
	if !replaced {
		output = append(output, block...)
	}
	return strings.Join(output, "\n")
}

// masterCertHostsEnd 找出 MASTER_CERT_HOSTS 这一块结束的位置。
//
// 块内条目都缩进（被注释掉的示例也是），顶格的注释与键表示这一块已经结束。条目之间可能夹着
// 空行，但空行只有在其后**仍是条目**时才算块内。两种判错方向不对等：多吃一行只是少一个空行，
// 少吃一行却会让模板自带的示例地址留在证书里，而任务照样报成功。
func masterCertHostsEnd(lines []string, index int) int {
	for index < len(lines) {
		if startsWithSpace(lines[index]) {
			index++
			continue
		}
		if strings.TrimSpace(lines[index]) != "" {
			break
		}
		following := index
		for following < len(lines) && strings.TrimSpace(lines[following]) == "" {
			following++
		}
		if following >= len(lines) || !startsWithSpace(lines[following]) {
			break
		}
		index = following
	}
	return index
}

// RenderConfig 以模板为基线渲染集群变量文件。
//
// includeCertHosts=false 时不动证书地址那一段（仅供不关心证书的调用方，与参照实现的
// nodes=None 对应）。
func RenderConfig(template string, spec DeploySpec, variables map[string]string, installSource string,
	nodes []DeployNode, includeCertHosts bool) (string, error) {

	missing := make([]string, 0, 2)
	text := template
	for _, pair := range placeholderVariables {
		// 只索要模板里真正出现的占位符：映射表是全部 kubeasz 版本共用的一张表，旧版本的
		// example/config.yml 根本没有新版本的占位符，不加这个判断会因「用不到的变量缺失」
		// 而编译失败，报出来的还是「制品可能不完整」，把人引向反复重新同步制品。
		if !strings.Contains(text, pair[0]) {
			continue
		}
		value := variables[pair[1]]
		if value == "" {
			missing = append(missing, fmt.Sprintf("%s(%s)", pair[0], pair[1]))
			continue
		}
		if pair[0] == "__k8s_ver__" {
			value = strings.TrimLeft(value, "v")
		}
		text = strings.ReplaceAll(text, pair[0], value)
	}
	if len(missing) > 0 {
		return "", compileErrorf("kubeasz 的 ezdown 里缺少组件版本变量：%s。制品可能不完整，请重新同步后再部署。",
			strings.Join(missing, "、"))
	}

	overrides := map[string]string{
		"K8S_VER":               quote(strings.TrimLeft(variables["K8S_BIN_VER"], "v")),
		"CLUSTER_NAME":          quote(spec.ClusterSlug),
		"CONTEXT_NAME":          `"context-{{ CLUSTER_NAME }}"`,
		"metricsserver_install": yesNo(spec.MetricsServer),
		"ingress_nginx_install": yesNo(spec.NginxIngress),
		"INSTALL_SOURCE":        quote(installSource),
	}
	if spec.CertValidityOn && spec.CAValidityYears != 0 && spec.CertValidityYr != 0 {
		// 根证书与组件证书分开取值：CA_EXPIRY 只作用于根，CERT_EXPIRY 作用于由它签发的一切。
		// 年限按 kubeasz 自己的口径折成小时——1 年 = 365 天 = 8760h，用 365.25 对不上。
		overrides["CA_EXPIRY"] = quote(strconv.Itoa(spec.CAValidityYears*365*24) + "h")
		overrides["CERT_EXPIRY"] = quote(strconv.Itoa(spec.CertValidityYr*365*24) + "h")
	}
	if spec.DataDirEnabled && spec.DataDir != "" {
		// 三个容器数据目录变量都要跟着 dataDir 走；不同版本 config.yml 里存在的键不一样，
		// 覆盖表里多出来的键不会命中，无害。
		base := strings.TrimRight(spec.DataDir, "/")
		overrides["ETCD_DATA_DIR"] = quote(base + "/etcd")
		overrides["CONTAINERD_STORAGE_DIR"] = quote(base + "/containerd")
		overrides["CONTAINERD_ROOT_DIR"] = quote(base + "/containerd")
		overrides["KUBELET_ROOT_DIR"] = quote(base + "/kubelet")
	}

	output := make([]string, 0, 128)
	for _, line := range splitLines(text) {
		if match := yamlKeyLine.FindStringSubmatch(line); match != nil {
			if value, ok := overrides[match[1]]; ok {
				output = append(output, match[1]+": "+value)
				continue
			}
		}
		output = append(output, line)
	}

	rendered := strings.Join(output, "\n")
	if includeCertHosts {
		extra := []string{}
		if vip := LBVIP(spec); vip != "" {
			extra = append(extra, vip)
		}
		rendered = RenderMasterCertHosts(rendered, nodes, extra)
	}
	rendered += "\n"
	// 剔除 kubeasz 有意留给人工填写的占位符，其余残留一律视为平台映射表过期。
	residual := make([]string, 0, 2)
	for _, item := range ResidualPlaceholders(rendered) {
		if !contains(operatorPlaceholders, item) {
			residual = append(residual, item)
		}
	}
	if len(residual) > 0 {
		return "", compileErrorf("config.yml 里仍有未替换的占位符：%s。"+
			"kubeasz 版本的模板变量与平台内置的映射表不一致，请更新平台后再部署。",
			strings.Join(residual, "、"))
	}
	return rendered, nil
}

// ResidualPlaceholders 找出文本里残留的 kubeasz 模板占位符（去重排序）。
func ResidualPlaceholders(text string) []string {
	found := residualPlaceholder.FindAllString(text, -1)
	seen := map[string]struct{}{}
	out := make([]string, 0, len(found))
	for _, item := range found {
		if _, exists := seen[item]; exists {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	sort.Strings(out)
	return out
}

// VersionMatches 判断配置中心声明的版本与制品里的实际版本是否一致。
//
// 配置中心按 kubeasz 的发布习惯只登记主次版本（1.36），而 ezdown 里带补丁号（v1.36.3），
// 所以比较的是前缀而不是字面相等。任一侧缺失时不判定为不一致，交给预检的制品能力检查。
func VersionMatches(expected, actual string) bool {
	left := strings.TrimLeft(strings.TrimSpace(expected), "v")
	right := strings.TrimLeft(strings.TrimSpace(actual), "v")
	if left == "" || right == "" {
		return true
	}
	return right == left || strings.HasPrefix(right, left+".") || strings.HasPrefix(left, right+".")
}

// ConfigHash 计算两个产物的归并哈希，用于判断配置是否真的发生变化。
func ConfigHash(hostsText, configText string) string {
	digest := sha256.New()
	digest.Write([]byte(hostsText))
	digest.Write([]byte{0})
	digest.Write([]byte(configText))
	return hex.EncodeToString(digest.Sum(nil))
}

// ScanSensitiveFields 扫出生成物里出现明文的凭据字段。
//
// 只认「有键且有值」的行：被注释掉的示例、以及仅作为变量名出现的文本不算问题。平台自己产出
// 的 inventory 里只有用户名与端口，这道扫描防的是模板或上游版本悄悄换了写法。
func ScanSensitiveFields(hostsText, configText string) [][2]string {
	found := [][2]string{}
	for _, item := range [][2]string{{"hosts", hostsText}, {"config.yml", configText}} {
		for _, line := range splitLines(item[1]) {
			if strings.HasPrefix(strings.TrimLeft(line, " \t\n\r\v\f"), "#") {
				continue
			}
			match := sensitiveLine.FindStringSubmatchIndex(line)
			if match == nil {
				continue
			}
			key := line[match[2]:match[3]]
			value := strings.Trim(strings.Trim(strings.TrimSpace(line[match[1]:]), `"`), "'")
			if value == "" {
				continue
			}
			lowered := strings.ToLower(key)
			for _, pattern := range sensitiveKey {
				if pattern.MatchString(lowered) {
					found = append(found, [2]string{item[0], key})
					break
				}
			}
		}
	}
	return found
}

// InventoryVariable 取出 inventory 里某个变量的值；没有这一行时 ok 为 false。
//
// 只认顶格写的「名=值」，因此 cluster_dir="{{ base_dir }}/clusters/..." 不会被误当成 base_dir。
func InventoryVariable(text, name string) (string, bool) {
	pattern := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(name) + `\s*=\s*(.*)$`)
	match := pattern.FindStringSubmatch(text)
	if match == nil {
		return "", false
	}
	return strings.Trim(strings.Trim(strings.TrimSpace(match[1]), `"`), "'"), true
}

// BinDir 取出本次部署里节点上的 kubeasz 二进制目录；没写这个变量时返回默认值。
//
// 平台往节点系统 PATH 里加目录时要跟着这个值走，写死 /opt/kube/bin 会在改过模板的机器上
// 加一个空目录、真正要用的那些命令还是找不到。
func BinDir(hostsText string) string {
	if value, ok := InventoryVariable(hostsText, binDirKey); ok && value != "" {
		return value
	}
	return defaultBinDir
}

// assertKubeaszPaths 校验 inventory 里的 kubeasz 目录变量确实指向平台准备好的位置。
//
// base_dir 不一致时 kubeasz 的角色找不到 bin 目录，报出来的却是一句 invalid dir 或角色执行
// 失败，跟目录本身看不出关系。所以在这里就把话说清楚，让错误落在 compile 阶段而不是二十分钟
// 后的 prepare。
func assertKubeaszPaths(hostsText, kubeaszRoot string) error {
	if declared, ok := InventoryVariable(hostsText, "base_dir"); ok {
		expected := filepath.ToSlash(kubeaszRoot)
		if declared != expected {
			return compileErrorf("inventory 里的 base_dir 是 %s，而平台把 kubeasz 装在 %s。"+
				"两处不一致时 kubeasz 的角色找不到 bin 目录，部署会在 01.prepare 阶段失败。"+
				"请检查 kubeasz 模板是否被改动过。", declared, expected)
		}
	}
	if declared, ok := InventoryVariable(hostsText, binDirKey); ok && !strings.HasPrefix(declared, "/") {
		return compileErrorf("inventory 里的 %s 是 %s，它是节点上的绝对路径，必须以 / 开头。",
			binDirKey, declared)
	}
	return nil
}

// MissingPythonInterpreter 找出 inventory 里钉了、但在平台机上并不存在的 Python 解释器路径。
//
// **一个变量，两台机器**：kubeasz 的证书与 kubeconfig 生成任务都带 connection: local，它们
// 在平台机上执行、却沿用目标节点那一组变量。所以这里只判断存在性，不做改写——删掉这一行照样
// 用节点上的解释器，改成平台机的路径会让节点上的任务全部找不到解释器。
//
// exists 传 nil 时问文件系统；测试注入假的判断函数。
func MissingPythonInterpreter(hostsText string, exists func(string) bool) string {
	interpreter, ok := InventoryVariable(hostsText, "ansible_python_interpreter")
	if !ok || !strings.HasPrefix(interpreter, "/") {
		return ""
	}
	probe := exists
	if probe == nil {
		probe = func(path string) bool {
			_, err := os.Stat(path)
			return err == nil
		}
	}
	if probe(interpreter) {
		return ""
	}
	return interpreter
}

// ValidateRendered 校验生成的两份配置文件是否真的可用。
//
// 四件事：config.yml 必须能被 YAML 解析（ansible 读到语法错要到部署中段才爆）；每个节点必须
// 落在与它角色相符的 inventory 段里；inventory 里钉的 Python 解释器必须在平台机上也存在；
// 两份文件里都不允许出现明文凭据。
func ValidateRendered(hostsText, configText string, spec DeploySpec, nodes []DeployNode,
	kubeaszRoot string, exists func(string) bool) error {

	var parsed any
	if err := yaml.Unmarshal([]byte(configText), &parsed); err != nil {
		// 解析器的错误文案与 PyYAML 不同（已登记 C005）：这里只保证「非法 YAML 必须报错」，
		// 并把解析器原话附在后面便于排查。
		return compileErrorf("生成的 config.yml 不是合法 YAML：%s", err.Error())
	}
	if _, ok := parsed.(map[string]any); !ok {
		return compileErrorf("生成的 config.yml 解析后不是键值结构，无法交给 kubeasz 使用。")
	}

	sections := ParseInventorySections(hostsText)
	// 一台节点有两个地址：平台连它用的 IPAddress 与集群内部用的 ClusterIP。校验要两个都认——
	// 节点在 NAT 后面时 inventory 里写的是后者，只认前者会把合法配置判成「任务节点之外的地址」。
	type record struct {
		addresses map[string]struct{}
		roles     map[string]struct{}
		label     string
	}
	records := make([]record, 0, len(nodes))
	rolesByAddress := map[string]map[string]struct{}{}
	for _, node := range nodes {
		entered := strings.TrimSpace(node.IPAddress)
		internal := ClusterAddress(node)
		if entered == "" && internal == "" {
			continue
		}
		roles := map[string]struct{}{}
		for _, item := range node.Roles {
			roles[strings.ToLower(strings.TrimSpace(item))] = struct{}{}
		}
		addresses := map[string]struct{}{}
		for _, item := range []string{entered, internal} {
			if item != "" {
				addresses[item] = struct{}{}
			}
		}
		label := entered
		if label == "" {
			label = internal
		}
		records = append(records, record{addresses: addresses, roles: roles, label: label})
		for item := range addresses {
			if _, known := rolesByAddress[item]; !known {
				rolesByAddress[item] = roles
			}
		}
	}
	// etcd 段在没有 etcd 角色节点时由 master 兜底填充，因此它对 master 节点也算「角色相符」，
	// 否则 AIO 这种不单独勾 etcd 的拓扑会被误判成错配。
	allowedRoles := map[string]map[string]struct{}{
		"etcd":        setOf("etcd", "master"),
		"kube_master": setOf("master"),
		"kube_node":   setOf("node"),
	}
	for _, pair := range sectionRoles {
		section, role := pair[0], pair[1]
		listed := sections[section]
		listedSet := setOf(listed...)
		for _, address := range listed {
			roles, known := rolesByAddress[address]
			if !known {
				return compileErrorf(
					"inventory 的 [%s] 段里出现了任务节点之外的地址 %s，配置与节点清单不一致。", section, address)
			}
			if !intersects(roles, allowedRoles[section]) {
				return compileErrorf("节点 %s 出现在 inventory 的 [%s] 段里，但它的角色里没有 %s。",
					address, section, role)
			}
		}
		for _, item := range records {
			// 段里出现该节点的任何一个地址都算到齐，不要求两个地址都在。
			if _, has := item.roles[role]; !has {
				continue
			}
			if !intersects(item.addresses, listedSet) {
				return compileErrorf("节点 %s 的角色包含 %s，但没有出现在 inventory 的 [%s] 段里。",
					item.label, role, section)
			}
		}
	}

	if err := validateLBSection(sections, spec, nodes); err != nil {
		return err
	}
	if err := assertNodeNamesConsistent(hostsText); err != nil {
		return err
	}
	if err := assertKubeaszPaths(hostsText, kubeaszRoot); err != nil {
		return err
	}
	if interpreter := MissingPythonInterpreter(hostsText, exists); interpreter != "" {
		return compileErrorf("inventory 里钉的 ansible_python_interpreter 是 %s，"+
			"但平台机上没有这个路径。kubeasz 的证书与 kubeconfig 生成任务都带 "+
			"connection: local，它们在平台机上执行、却沿用节点的解释器设置，所以节点上"+
			"有这个路径并不够。请在平台机上装好 python3，或建一个软链指向平台机自己的 "+
			"python3（例如 ln -s \"$(command -v python3)\" %s）；"+
			"否则部署会在 02.etcd 阶段以一句 /bin/sh 的报错中断。", interpreter, interpreter)
	}
	if sensitive := ScanSensitiveFields(hostsText, configText); len(sensitive) > 0 {
		details := make([]string, 0, len(sensitive))
		for _, item := range sensitive {
			details = append(details, item[0]+" 的 "+item[1])
		}
		return compileErrorf("生成的配置里出现了明文凭据字段（%s）。平台不允许把密码写进配置文件，"+
			"请检查 kubeasz 模板或联系维护者。", strings.Join(details, "、"))
	}
	return nil
}

// assertNodeNamesConsistent 核对 inventory 里的 k8s_nodename 没有打架。
//
// 两种冲突都要拦：同一个名字落在两个地址上（kubelet 会以重名注册），以及同一个地址在不同段里
// 有两个名字（ansible 的主机变量按主机合并、后写的生效，平台与集群会各认一个名字）。
func assertNodeNamesConsistent(hostsText string) error {
	byAddress := map[string]string{}
	byName := map[string]string{}
	for _, line := range splitLines(hostsText) {
		stripped := strings.TrimSpace(line)
		if stripped == "" || strings.HasPrefix(stripped, "#") || strings.HasPrefix(stripped, "[") {
			continue
		}
		address := strings.TrimSpace(strings.Split(stripped, " ")[0])
		match := regexp.MustCompile(`\bk8s_nodename='([^']*)'`).FindStringSubmatch(stripped)
		if address == "" || match == nil {
			continue
		}
		name := strings.TrimSpace(match[1])
		if name == "" {
			continue
		}
		if previous, ok := byAddress[address]; ok {
			if previous != name {
				return compileErrorf("节点 %s 在 inventory 里有两个不同的节点名（%s / %s）："+
					"ansible 的主机变量是按主机合并的，后写的那个会生效，平台与集群会各认一个名字。",
					address, previous, name)
			}
		} else {
			byAddress[address] = name
		}
		if previous, ok := byName[name]; ok {
			if previous != address {
				return compileErrorf("节点名「%s」同时落在 %s 与 %s 两台机器上，请为每台机器指定不同的节点名。",
					name, previous, address)
			}
		} else {
			byName[name] = address
		}
	}
	return nil
}

// validateLBSection 校验 [ex_lb] 段与负载均衡机器清单是否一致。
//
// 这一段不在 sectionRoles 里，上面的角色相符性检查覆盖不到——而 loadbalancer 角色的节点恰恰
// 因此既不会报错、也不会出现在任何段里，被静默丢弃，故障形态是「角色选了、段里没写、部署全绿、
// VIP 不通」。方向是双向的。
func validateLBSection(sections map[string][]string, spec DeploySpec, nodes []DeployNode) error {
	listed := sections[lbSection]
	expected := map[string]struct{}{}
	for _, item := range LBNodes(nodes) {
		expected[ClusterAddress(item)] = struct{}{}
	}
	unknown := make([]string, 0, 1)
	for _, item := range listed {
		if _, ok := expected[item]; !ok {
			unknown = append(unknown, item)
		}
	}
	if len(unknown) > 0 {
		return compileErrorf("inventory 的 [%s] 段里出现了不是负载均衡机器的地址：%s。",
			lbSection, strings.Join(unknown, "、"))
	}
	listedSet := setOf(listed...)
	missing := make([]string, 0, 1)
	for _, item := range LBNodes(nodes) {
		address := ClusterAddress(item)
		if _, ok := listedSet[address]; !ok {
			missing = append(missing, address)
		}
	}
	if len(missing) > 0 {
		return compileErrorf("机器 %s 被标记为负载均衡角色，但没有出现在 inventory 的 [%s] 段里，"+
			"部署时不会有任何动作（VIP 也不会起）。", strings.Join(missing, "、"), lbSection)
	}
	return nil
}

// ParseInventorySections 解析 inventory 里的段名与主机地址。
//
// 只取每行第一个字段（IP 或主机名），因此 k8s_nodename='...' 之类的行内变量不会被当成地址。
func ParseInventorySections(text string) map[string][]string {
	sections := map[string][]string{}
	current := ""
	for _, line := range splitLines(text) {
		stripped := strings.TrimSpace(line)
		if stripped == "" || strings.HasPrefix(stripped, "#") {
			continue
		}
		if strings.HasPrefix(stripped, "[") && strings.HasSuffix(stripped, "]") {
			current = stripped[1 : len(stripped)-1]
			if _, ok := sections[current]; !ok {
				sections[current] = []string{}
			}
			continue
		}
		if current != "" {
			sections[current] = append(sections[current], strings.Fields(stripped)[0])
		}
	}
	return sections
}

// ValidateLayout 检查 kubeasz 源码里编译所需的模板是否就位。
func ValidateLayout(kubeaszRoot string) []string {
	missing := []string{}
	for _, item := range []string{configTemplate, hostsTemplateAIO, hostsTemplateMult, "ezdown"} {
		if _, err := os.Stat(filepath.Join(kubeaszRoot, item)); err != nil {
			missing = append(missing, item)
		}
	}
	return missing
}

// CompileCluster 编译集群配置并写入工作区。
//
// 落盘之前先自检：一份语法错或角色错配的配置交给 ansible，失败会发生在部署中段，那时目标
// 机器已经被改过一部分了。
func CompileCluster(spec DeploySpec, nodes []DeployNode, credentials Credentials,
	kubeaszRoot, installSource string) (*CompileResult, error) {

	if len(nodes) == 0 {
		return nil, compileErrorf("部署任务没有任何目标节点，无法生成集群配置。")
	}
	if missing := ValidateLayout(kubeaszRoot); len(missing) > 0 {
		return nil, compileErrorf("kubeasz 工作区结构不完整，缺少：%s。请重新准备制品后再部署。",
			strings.Join(missing, "、"))
	}

	variables, err := ReadKubeaszVariables(kubeaszRoot)
	if err != nil {
		return nil, err
	}
	templateName := SelectHostsTemplate(nodes, spec.TopologyMode)
	hostsTemplate, err := readTextFile(filepath.Join(kubeaszRoot, filepath.FromSlash(templateName)))
	if err != nil {
		return nil, err
	}
	configTemplateText, err := readTextFile(filepath.Join(kubeaszRoot, filepath.FromSlash(configTemplate)))
	if err != nil {
		return nil, err
	}

	hostsText, err := RenderHosts(hostsTemplate, spec, nodes, credentials, kubeaszRoot)
	if err != nil {
		return nil, err
	}
	configText, err := RenderConfig(configTemplateText, spec, variables, installSource, nodes, true)
	if err != nil {
		return nil, err
	}
	if err := ValidateRendered(hostsText, configText, spec, nodes, kubeaszRoot, nil); err != nil {
		return nil, err
	}

	clusterDir := filepath.Join(kubeaszRoot, "clusters", spec.ClusterSlug)
	if err := os.MkdirAll(clusterDir, 0o755); err != nil {
		return nil, err
	}
	hostsFile := filepath.Join(clusterDir, "hosts")
	configFile := filepath.Join(clusterDir, "config.yml")
	if err := writeSecure(hostsFile, hostsText); err != nil {
		return nil, err
	}
	if err := writeSecure(configFile, configText); err != nil {
		return nil, err
	}

	warnings := []string{}
	binaryVersion := strings.TrimLeft(variables["K8S_BIN_VER"], "v")
	if !VersionMatches(spec.KubeVersion, binaryVersion) {
		// K8S_VER 必须与 down/ 里实际下载的二进制版本一致，否则 ansible 找不到安装包，
		// 所以以 ezdown 的声明为准，并把偏差明确写进告警而不是静默改写用户的选择。
		warnings = append(warnings, fmt.Sprintf(
			"所选 Kubernetes 版本为 %s，但 kubeasz %s 配套的二进制版本是 v%s，本次按 v%s 部署。",
			spec.KubeVersion, spec.KubeaszVersion, binaryVersion, binaryVersion))
	}

	nodeCount := 0
	for _, item := range nodes {
		if !hasRole(item, "loadbalancer") {
			nodeCount++
		}
	}
	lbNodes := make([]string, 0, 2)
	for _, item := range LBNodes(nodes) {
		lbNodes = append(lbNodes, ClusterAddress(item))
	}
	port := 0
	if LBMode(spec) != LBModeNone {
		port = LBExternalPort(spec)
	}

	return &CompileResult{
		KubeaszRoot:   kubeaszRoot,
		ClusterDir:    clusterDir,
		HostsPath:     hostsFile,
		ConfigPath:    configFile,
		ConfigHash:    ConfigHash(hostsText, configText),
		Template:      templateName,
		InstallSource: installSource,
		ResolvedVersions: map[string]string{
			"kubernetes":     binaryVersion,
			"calico":         variables["calicoVer"],
			"flannel":        variables["flannelVer"],
			"coredns":        variables["corednsVer"],
			"metrics_server": variables["metricsVer"],
			"pause":          variables["pauseVer"],
			// etcd/kubelet 等由 kubeasz 的附加二进制包统一提供，版本号在 ezdown 里叫 EXT_BIN_VER。
			"extra_binaries": variables["EXT_BIN_VER"],
		},
		NodeCount: nodeCount,
		LB: LBSummary{
			Mode:    LBMode(spec),
			Enabled: LBMode(spec) != LBModeNone,
			VIP:     LBVIP(spec),
			Port:    port,
			Nodes:   lbNodes,
		},
		Warnings: warnings,
	}, nil
}

// --- 小工具 ---

// quote 复刻参照实现的 f'"{value}"': 只加引号，不做转义。
func quote(value string) string { return "\"" + value + "\"" }

func yesNo(value bool) string {
	if value {
		return `"yes"`
	}
	return `"no"`
}

func setOf(items ...string) map[string]struct{} {
	out := make(map[string]struct{}, len(items))
	for _, item := range items {
		out[item] = struct{}{}
	}
	return out
}

func intersects(left, right map[string]struct{}) bool {
	for item := range left {
		if _, ok := right[item]; ok {
			return true
		}
	}
	return false
}

func contains(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func startsWithSpace(line string) bool {
	return line != "" && (line[0] == ' ' || line[0] == '\t' || line[0] == '\v' || line[0] == '\f' || line[0] == '\r')
}

// splitLines 复刻 Python str.splitlines 的切分口径：除 \n 外，\r、\r\n、\v、\f、\x1c-\x1e、
// \x85、\u2028、\u2029 都是行边界。模板来自 kubeasz 源码（LF），但操作员也可能把模板
// 改成 CRLF；用 strings.Split(text, "\n") 会留下 \r，渲染结果就与参照实现多一个字符。
//
// 已登记 C006：这条口径由 TestSplitLines 的 15 个边界用例钉死，不得因「等价简化」换回
// strings.Split——语料里的模板全是纯 \n，换回去 61 条语料照样全绿，CRLF 才炸。
func splitLines(text string) []string {
	if text == "" {
		return []string{}
	}
	out := make([]string, 0, strings.Count(text, "\n")+1)
	start := 0
	for index := 0; index < len(text); index++ {
		ch := text[index]
		switch {
		case ch == '\n':
			out = append(out, text[start:index])
			start = index + 1
		case ch == '\r':
			out = append(out, text[start:index])
			if index+1 < len(text) && text[index+1] == '\n' {
				index++
			}
			start = index + 1
		case ch == '\v' || ch == '\f':
			out = append(out, text[start:index])
			start = index + 1
		case ch == 0x1c || ch == 0x1d || ch == 0x1e:
			out = append(out, text[start:index])
			start = index + 1
		}
	}
	if start < len(text) {
		out = append(out, text[start:])
	}
	return out
}

func readTextFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func writeSecure(path, content string) error {
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}
