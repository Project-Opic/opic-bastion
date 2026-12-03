// 差分语料的编译内核侧 harness：与 corpus/reference_compile.py 同契约。
//
// 只做三件不属于产品的事：把 payload 映射成服务层入参、按需把 corpus/fixtures/kubeasz
// 拷成临时工作区、把临时根目录归一成 <kubeasz_root> 以便语料跨机器复现。
// 断言逻辑一律不写在这里——harness 自己写断言就等于自己给自己判卷。
package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	svc "gitcode.com/opic-ontology/opic-techbase/internal/service/k8s"
)

const rootSentinel = "<kubeasz_root>"

type compileSpec struct {
	ClusterSlug         string `json:"cluster_slug"`
	TopologyMode        string `json:"topology_mode"`
	NodeNaming          string `json:"node_naming"`
	APIServerPort       int    `json:"api_server_port"`
	Runtime             string `json:"runtime"`
	CNIPlugin           string `json:"cni_plugin"`
	KubeProxyMode       string `json:"kube_proxy_mode"`
	ServiceCIDR         string `json:"service_cidr"`
	PodCIDR             string `json:"pod_cidr"`
	LBMode              string `json:"lb_mode"`
	LBVIP               string `json:"lb_vip"`
	MetricsServer       bool   `json:"metrics_server"`
	NginxIngress        bool   `json:"nginx_ingress"`
	CertValidityEnabled bool   `json:"cert_validity_enabled"`
	CAValidityYears     int    `json:"ca_validity_years"`
	CertValidityYears   int    `json:"cert_validity_years"`
	DataDirEnabled      bool   `json:"data_dir_enabled"`
	DataDir             string `json:"data_dir"`
	KubernetesVersion   string `json:"kubernetes_version"`
	KubeaszVersion      string `json:"kubeasz_version"`
}

type compileNode struct {
	ID        int64    `json:"id"`
	IPAddress string   `json:"ip_address"`
	ClusterIP string   `json:"cluster_ip"`
	SSHPort   int      `json:"ssh_port"`
	SSHUser   string   `json:"ssh_user"`
	Roles     []string `json:"roles"`
	NodeName  string   `json:"node_name"`
}

type compilePayload struct {
	Op                   string                        `json:"op"`
	Spec                 compileSpec                   `json:"spec"`
	Nodes                []compileNode                 `json:"nodes"`
	Credentials          map[string]svc.NodeCredential `json:"credentials"`
	InstallSource        string                        `json:"install_source"`
	Variables            map[string]string             `json:"variables"`
	Hosts                *string                       `json:"hosts"`
	Config               *string                       `json:"config"`
	ExtraHosts           []string                      `json:"extra_hosts"`
	ConfigTemplateSuffix string                        `json:"config_template_suffix"`
	RemoveFiles          []string                      `json:"remove_files"`

	// 本次用例的临时工作区（不入 payload）。
	workRoot string
	root     string
}

func isCompileOp(op string) bool {
	switch op {
	case "render_hosts", "render_config", "validate", "compile", "node_names", "cert_hosts", "hash":
		return true
	default:
		return false
	}
}

func toSpec(in compileSpec) svc.DeploySpec {
	return svc.DeploySpec{
		ClusterSlug: in.ClusterSlug, TopologyMode: in.TopologyMode, NodeNaming: in.NodeNaming,
		APIServerPort: in.APIServerPort, Runtime: in.Runtime, CNIPlugin: in.CNIPlugin,
		KubeProxyMode: in.KubeProxyMode, ServiceCIDR: in.ServiceCIDR, PodCIDR: in.PodCIDR,
		LBMode: in.LBMode, LBVIP: in.LBVIP, MetricsServer: in.MetricsServer,
		NginxIngress: in.NginxIngress, CertValidityOn: in.CertValidityEnabled,
		CAValidityYears: in.CAValidityYears, CertValidityYr: in.CertValidityYears,
		DataDirEnabled: in.DataDirEnabled, DataDir: in.DataDir,
		KubeVersion: in.KubernetesVersion, KubeaszVersion: in.KubeaszVersion,
	}
}

func toNodes(in []compileNode) []svc.DeployNode {
	out := make([]svc.DeployNode, 0, len(in))
	for _, item := range in {
		out = append(out, svc.DeployNode{
			ID: item.ID, IPAddress: item.IPAddress, ClusterIP: item.ClusterIP,
			SSHPort: item.SSHPort, SSHUser: item.SSHUser, Roles: item.Roles, NodeName: item.NodeName,
		})
	}
	return out
}

// runCompile 处理编译内核的语料用例，输出与参照侧 harness 相同形状的 {"value": ...}。
func runCompile(raw []byte) {
	var payload compilePayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	cleanup, err := prepareRoot(&payload)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	defer cleanup()

	value, err := compileValue(payload)
	envelope := map[string]any{"value": value}
	if err != nil {
		envelope = map[string]any{"value": map[string]any{"error": err.Error()}}
	}
	encoded, _ := json.Marshal(envelope)
	// 临时工作区路径归一成哨兵：与参照侧 harness 用同一个替换规则。
	normalized := strings.ReplaceAll(string(encoded), payload.root, rootSentinel)
	fmt.Println(normalized)
}

func compileValue(payload compilePayload) (any, error) {
	spec := toSpec(payload.Spec)
	nodes := toNodes(payload.Nodes)
	credentials := svc.Credentials{}
	for key, value := range payload.Credentials {
		credentials[key] = value
	}
	installSource := payload.InstallSource
	if installSource == "" {
		installSource = "online"
	}
	root := payload.root

	switch payload.Op {
	case "render_hosts":
		template, err := readFile(filepath.Join(root, filepath.FromSlash(svc.SelectHostsTemplate(nodes, spec.TopologyMode))))
		if err != nil {
			return nil, err
		}
		return svc.RenderHosts(template, spec, nodes, credentials, root)
	case "render_config":
		template, err := readFile(filepath.Join(root, "example", "config.yml"))
		if err != nil {
			return nil, err
		}
		variables := payload.Variables
		if variables == nil {
			variables, err = svc.ReadKubeaszVariables(root)
			if err != nil {
				return nil, err
			}
		}
		return svc.RenderConfig(template+payload.ConfigTemplateSuffix, spec, variables, installSource, nodes, true)
	case "node_names":
		return svc.NodeNameMap(spec, nodes)
	case "cert_hosts":
		return svc.CertificateHosts(nodes, payload.ExtraHosts), nil
	case "hash":
		return svc.ConfigHash(deref(payload.Hosts), deref(payload.Config)), nil
	case "validate":
		hostsText, err := validateHostsInput(payload, spec, nodes, credentials, root, installSource)
		if err != nil {
			return nil, err
		}
		configText, err := validateConfigInput(payload, spec, nodes, root, installSource)
		if err != nil {
			return nil, err
		}
		if err := svc.ValidateRendered(hostsText, configText, spec, nodes, root, nil); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, nil
	case "compile":
		result, err := svc.CompileCluster(spec, nodes, credentials, root, installSource)
		if err != nil {
			return nil, err
		}
		hostsText, err := readFile(result.HostsPath)
		if err != nil {
			return nil, err
		}
		configText, err := readFile(result.ConfigPath)
		if err != nil {
			return nil, err
		}
		// config_hash 必须与输出文本同口径：runCompile 最后会把工作区路径整体替换成
		// 哨兵 <kubeasz_root>，若 hash 仍按真实路径文本计算，语料就带着机器相关摘要，
		// 换台机器/换个根就比不中（compile-full-ha、compile-version-warning 曾因此失败）。
		// 这里先哨兵化再算 hash，与参照侧 harness 的归一化顺序保持一致。
		configHash := svc.ConfigHash(
			strings.ReplaceAll(hostsText, root, rootSentinel),
			strings.ReplaceAll(configText, root, rootSentinel),
		)
		return map[string]any{
			"hosts": hostsText, "config": configText,
			"config_hash": configHash, "template": result.Template,
			"install_source": result.InstallSource, "resolved_versions": result.ResolvedVersions,
			"node_count": result.NodeCount, "lb": result.LB, "warnings": result.Warnings,
		}, nil
	}
	return nil, fmt.Errorf("unknown op: %s", payload.Op)
}

func validateHostsInput(payload compilePayload, spec svc.DeploySpec, nodes []svc.DeployNode,
	credentials svc.Credentials, root, installSource string) (string, error) {
	if payload.Hosts != nil {
		return strings.ReplaceAll(*payload.Hosts, rootSentinel, root), nil
	}
	template, err := readFile(filepath.Join(root, filepath.FromSlash(svc.SelectHostsTemplate(nodes, spec.TopologyMode))))
	if err != nil {
		return "", err
	}
	return svc.RenderHosts(template, spec, nodes, credentials, root)
}

func validateConfigInput(payload compilePayload, spec svc.DeploySpec, nodes []svc.DeployNode,
	root, installSource string) (string, error) {
	if payload.Config != nil {
		return strings.ReplaceAll(*payload.Config, rootSentinel, root), nil
	}
	template, err := readFile(filepath.Join(root, "example", "config.yml"))
	if err != nil {
		return "", err
	}
	variables := payload.Variables
	if variables == nil {
		variables, err = svc.ReadKubeaszVariables(root)
		if err != nil {
			return "", err
		}
	}
	return svc.RenderConfig(template, spec, variables, installSource, nodes, true)
}

func prepareRoot(payload *compilePayload) (func(), error) {
	// 固定工作区根：config_hash 把 base_dir（含工作区路径）算进摘要，根目录一随机语料就比不中。
	work := "/tmp/kubeasz-corpus-root"
	cleanup := func() { _ = os.RemoveAll(work) }
	if err := os.RemoveAll(work); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(work, 0o755); err != nil {
		return nil, err
	}
	fixtures := filepath.Join(os.Getenv("CORPUS_DIR"), "fixtures", "kubeasz")
	root := filepath.Join(work, "kubeasz")
	if err := copyTree(fixtures, root); err != nil {
		cleanup()
		return nil, err
	}
	for _, relative := range payload.RemoveFiles {
		_ = os.Remove(filepath.Join(root, filepath.FromSlash(relative)))
	}
	payload.workRoot = work
	payload.root = root
	return cleanup, nil
}

func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o644)
	})
}

func readFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
