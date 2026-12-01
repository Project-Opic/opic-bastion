// 编译内核的行为测试：对照 k8smanager test_compiler.py 的 95 个用例逐类移植。
//
// 断言的是**可观察行为**（渲染出的文本、报错文案、映射结果），不是源码相似度。凡是
// 「Python 运行时特性」造成的差异，在 02-differences.md 有编号，不在这里假装等价。
package k8s

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureRoot 把入仓的 kubeasz 合成模板树拷到临时目录，返回根目录。
//
// 用例不能依赖真实 kubeasz 制品（几百 MB、要联网、随版本变化）；这棵树与参照实现
// test_compiler.py 用的 kubeasz_fixtures 同源，语料录制也用同一份。
func fixtureRoot(t *testing.T) string {
	t.Helper()
	source := filepath.Join("..", "..", "..", "corpus", "fixtures", "kubeasz")
	root := t.TempDir()
	err := filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(root, relative)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o644)
	})
	if err != nil {
		t.Fatalf("准备 kubeasz 夹具失败: %v", err)
	}
	return root
}

func readTemplate(t *testing.T, root, relative string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relative)))
	if err != nil {
		t.Fatalf("读取模板 %s 失败: %v", relative, err)
	}
	return string(raw)
}

func specFor(slug string) DeploySpec {
	return DeploySpec{
		ClusterSlug: slug, TopologyMode: "ha", NodeNaming: "auto",
		APIServerPort: 6443, Runtime: "docker", CNIPlugin: "calico",
		KubeProxyMode: "iptables", ServiceCIDR: "10.68.0.0/16", PodCIDR: "172.20.0.0/16",
		LBMode: LBModeNone, KubeVersion: "1.29", KubeaszVersion: "3.6.7",
	}
}

func nodeAt(ip string, roles ...string) DeployNode {
	return DeployNode{ID: 1, IPAddress: ip, SSHPort: 22, SSHUser: "root", Roles: roles}
}

func mustNotFail(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("不应失败: %v", err)
	}
}

func wantCompileError(t *testing.T, err error, contains ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("应当报错，却成功了")
	}
	compileErr, ok := AsCompileError(err)
	if !ok {
		t.Fatalf("应当是 CompileError（可展示给用户），实际是 %T: %v", err, err)
	}
	for _, fragment := range contains {
		if !strings.Contains(compileErr.Msg, fragment) {
			t.Fatalf("错误文案缺少「%s」: %s", fragment, compileErr.Msg)
		}
	}
}

func renderHosts(t *testing.T, spec DeploySpec, nodes []DeployNode, credentials Credentials) string {
	t.Helper()
	root := fixtureRoot(t)
	template := readTemplate(t, root, "example/hosts.multi-node")
	text, err := RenderHosts(template, spec, nodes, credentials, root)
	mustNotFail(t, err)
	return text
}

// --- scan_sensitive_fields ---

func TestSensitiveFieldScan(t *testing.T) {
	t.Run("已知密码键三种写法全部拦下", func(t *testing.T) {
		text := "ansible_password: \"secret\"\nansible_ssh_pass=secret\n" +
			"ansible_become_pass: secret\nvault_pass: secret\n"
		found := ScanSensitiveFields("", text)
		if len(found) != 4 {
			t.Fatalf("应扫出 4 处，实际 %d: %v", len(found), found)
		}
	})

	t.Run("报出问题所在的文件", func(t *testing.T) {
		found := ScanSensitiveFields("ansible_password=x\n", "")
		if len(found) != 1 || found[0] != [2]string{"hosts", "ansible_password"} {
			t.Fatalf("应报 hosts 的 ansible_password，实际 %v", found)
		}
	})

	t.Run("注释掉的示例与空值不算问题", func(t *testing.T) {
		text := "# ansible_password: secret\nansible_password:\nansible_ssh_pass=\"\"\n"
		if found := ScanSensitiveFields("", text); len(found) != 0 {
			t.Fatalf("不应扫出任何项，实际 %v", found)
		}
	})

	t.Run("无关键不误判", func(t *testing.T) {
		text := "ansible_user: root\npassword_policy: strict\nssh_port: 22\n"
		if found := ScanSensitiveFields(text, text); len(found) != 0 {
			t.Fatalf("不应扫出任何项，实际 %v", found)
		}
	})
}

// --- 两个地址的渲染 ---

func TestClusterAddressRendering(t *testing.T) {
	t.Run("NAT 节点行首是网卡地址并带 ansible_host", func(t *testing.T) {
		node := nodeAt("203.0.113.11", "master")
		node.ClusterIP = "10.0.0.11"
		text := renderHosts(t, specFor("demo"), []DeployNode{node}, Credentials{})
		line := findLine(text, "ansible_host=")
		if !strings.HasPrefix(line, "10.0.0.11 ") || !strings.Contains(line, "ansible_host=203.0.113.11") {
			t.Fatalf("主机行不对: %s", line)
		}
	})

	t.Run("普通节点行不带 ansible_host", func(t *testing.T) {
		text := renderHosts(t, specFor("demo"), []DeployNode{nodeAt("10.0.0.11", "master")}, Credentials{})
		if strings.Contains(text, "ansible_host=") {
			t.Fatalf("地址相同时不应写 ansible_host:\n%s", text)
		}
	})

	t.Run("etcd 段同样带连接地址", func(t *testing.T) {
		node := nodeAt("203.0.113.11", "master", "etcd")
		node.ClusterIP = "10.0.0.11"
		text := renderHosts(t, specFor("demo"), []DeployNode{node}, Credentials{})
		sections := ParseInventorySections(text)
		if len(sections["etcd"]) != 1 || sections["etcd"][0] != "10.0.0.11" {
			t.Fatalf("etcd 段应取网卡地址，实际 %v", sections["etcd"])
		}
		if !strings.Contains(findLine(text, "10.0.0.11 "), "ansible_host=203.0.113.11") {
			t.Fatalf("etcd 行缺少 ansible_host:\n%s", text)
		}
	})

	t.Run("cluster_ip 为空时退回填写的地址", func(t *testing.T) {
		if got := ClusterAddress(nodeAt("10.0.0.11", "master")); got != "10.0.0.11" {
			t.Fatalf("应退回 IPAddress，实际 %s", got)
		}
	})

	t.Run("渲染在每一段都用网卡地址", func(t *testing.T) {
		node := nodeAt("203.0.113.11", "master", "etcd", "node")
		node.ClusterIP = "10.0.0.11"
		text := renderHosts(t, specFor("demo"), []DeployNode{node}, Credentials{})
		sections := ParseInventorySections(text)
		for _, name := range []string{"etcd", "kube_master", "kube_node"} {
			if len(sections[name]) != 1 || sections[name][0] != "10.0.0.11" {
				t.Fatalf("[%s] 段应取网卡地址，实际 %v", name, sections[name])
			}
		}
	})

	t.Run("自检接受网卡地址", func(t *testing.T) {
		root := fixtureRoot(t)
		node := nodeAt("203.0.113.11", "master", "etcd")
		node.ClusterIP = "10.0.0.11"
		spec := specFor("demo")
		hosts, err := RenderHosts(readTemplate(t, root, "example/hosts.multi-node"), spec, []DeployNode{node}, Credentials{}, root)
		mustNotFail(t, err)
		config := "K8S_VER: \"1.29.4\"\n"
		if err := ValidateRendered(hosts, config, spec, []DeployNode{node}, root, nil); err != nil {
			t.Fatalf("不应失败: %v", err)
		}
	})

	t.Run("自检拒绝同一机器的两个名字", func(t *testing.T) {
		root := fixtureRoot(t)
		nodes := []DeployNode{nodeAt("10.0.0.11", "master", "node")}
		hosts := "[etcd]\n10.0.0.11\n\n[kube_master]\n10.0.0.11 k8s_nodename='master-01'\n\n" +
			"[kube_node]\n10.0.0.11 k8s_nodename='worker-01'\n\n[ex_lb]\n\n[all:vars]\nbase_dir=\"" + root + "\"\n"
		err := ValidateRendered(hosts, "K8S_VER: \"1.29.4\"\n", specFor("demo"), nodes, root, nil)
		wantCompileError(t, err, "10.0.0.11", "两个不同的节点名")
	})

	t.Run("自检拒绝两台机器共用一个名字", func(t *testing.T) {
		root := fixtureRoot(t)
		nodes := []DeployNode{nodeAt("10.0.0.11", "master"), nodeAt("10.0.0.12", "master")}
		hosts := "[etcd]\n10.0.0.11\n\n[kube_master]\n" +
			"10.0.0.11 k8s_nodename='master-01'\n10.0.0.12 k8s_nodename='master-01'\n\n" +
			"[kube_node]\n\n[ex_lb]\n\n[all:vars]\nbase_dir=\"" + root + "\"\n"
		err := ValidateRendered(hosts, "K8S_VER: \"1.29.4\"\n", specFor("demo"), nodes, root, nil)
		wantCompileError(t, err, "master-01", "两台机器")
	})

	t.Run("自检仍接受操作员填写的地址", func(t *testing.T) {
		root := fixtureRoot(t)
		node := nodeAt("203.0.113.11", "master", "etcd")
		node.ClusterIP = "10.0.0.11"
		spec := specFor("demo")
		hosts, err := RenderHosts(readTemplate(t, root, "example/hosts.multi-node"), spec, []DeployNode{node}, Credentials{}, root)
		mustNotFail(t, err)
		patched := strings.Replace(hosts, "10.0.0.11 ansible_host=203.0.113.11", "203.0.113.11", 1)
		if err := ValidateRendered(patched, "K8S_VER: \"1.29.4\"\n", spec, []DeployNode{node}, root, nil); err != nil {
			t.Fatalf("填写的地址也应被认作这台机器: %v", err)
		}
	})
}

// --- node_name_map ---

func TestNodeNameMap(t *testing.T) {
	t.Run("控制面在两段里是同一个名字", func(t *testing.T) {
		names, err := NodeNameMap(specFor("t"), []DeployNode{nodeAt("192.168.1.10", "master", "node")})
		mustNotFail(t, err)
		if names["192.168.1.10"] != "master-01" {
			t.Fatalf("应为 master-01，实际 %v", names)
		}
	})

	t.Run("渲染结果与映射逐台一致", func(t *testing.T) {
		nodes := []DeployNode{
			nodeAt("192.168.1.10", "etcd", "master", "node"),
			nodeAt("192.168.1.11", "etcd", "master", "node"),
			nodeAt("192.168.1.12", "node"),
			nodeAt("192.168.1.13", "node"),
		}
		names, err := NodeNameMap(specFor("t"), nodes)
		mustNotFail(t, err)
		want := map[string]string{
			"192.168.1.10": "master-01", "192.168.1.11": "master-02",
			"192.168.1.12": "worker-03", "192.168.1.13": "worker-04",
		}
		for key, value := range want {
			if names[key] != value {
				t.Fatalf("%s 应为 %s，实际 %v", key, value, names)
			}
		}
		text := renderHosts(t, specFor("t"), nodes, Credentials{})
		for _, line := range strings.Split(text, "\n") {
			if name, ok := nodeNameOf(line); ok {
				address := strings.Fields(line)[0]
				if names[address] != name {
					t.Fatalf("渲染出的名字与映射不一致：%s -> %s，映射是 %s", address, name, names[address])
				}
			}
		}
	})

	t.Run("工作节点编号按段内序号（与添加节点接得上）", func(t *testing.T) {
		nodes := []DeployNode{nodeAt("192.168.1.11", "master", "node"), nodeAt("192.168.1.12", "master", "node")}
		names, err := NodeNameMap(specFor("t"), append(nodes, nodeAt("192.168.1.99", "node")))
		mustNotFail(t, err)
		if names["192.168.1.99"] != "worker-03" {
			t.Fatalf("新工作节点应为 worker-03，实际 %v", names)
		}
	})

	t.Run("只有 etcd 角色的机器没有节点名", func(t *testing.T) {
		names, err := NodeNameMap(specFor("t"), []DeployNode{
			nodeAt("192.168.1.10", "etcd"), nodeAt("192.168.1.11", "node"),
		})
		mustNotFail(t, err)
		if len(names) != 1 || names["192.168.1.11"] != "worker-01" {
			t.Fatalf("应只有工作节点 worker-01，实际 %v", names)
		}
	})

	t.Run("手工模式用填写的名字", func(t *testing.T) {
		spec := specFor("t")
		spec.NodeNaming = "manual"
		node := nodeAt("192.168.1.10", "master", "node")
		node.NodeName = "prod-cp-01"
		names, err := NodeNameMap(spec, []DeployNode{node})
		mustNotFail(t, err)
		if names["192.168.1.10"] != "prod-cp-01" {
			t.Fatalf("应使用手工名，实际 %v", names)
		}
	})

	t.Run("手工模式把大写归一为小写", func(t *testing.T) {
		spec := specFor("t")
		spec.NodeNaming = "manual"
		node := nodeAt("192.168.1.10", "node")
		node.NodeName = "Worker-A"
		names, err := NodeNameMap(spec, []DeployNode{node})
		mustNotFail(t, err)
		if names["192.168.1.10"] != "worker-a" {
			t.Fatalf("应归一为小写，实际 %v", names)
		}
	})

	t.Run("手工模式拒绝非法名字并带上机器地址", func(t *testing.T) {
		spec := specFor("t")
		spec.NodeNaming = "manual"
		node := nodeAt("192.168.1.10", "node")
		node.NodeName = "Worker_X"
		_, err := NodeNameMap(spec, []DeployNode{node})
		wantCompileError(t, err, "192.168.1.10", "不合法")
	})
}

// --- parse_inventory_sections ---

func TestParseInventorySections(t *testing.T) {
	t.Run("段名与主机地址", func(t *testing.T) {
		text := "[etcd]\n10.0.0.1\n10.0.0.2 k8s_nodename='etcd-01'\n\n[kube_master]\n10.0.0.1\n"
		sections := ParseInventorySections(text)
		if len(sections["etcd"]) != 2 || sections["etcd"][0] != "10.0.0.1" {
			t.Fatalf("etcd 段解析不对: %v", sections["etcd"])
		}
		if len(sections["kube_master"]) != 1 || sections["kube_master"][0] != "10.0.0.1" {
			t.Fatalf("kube_master 段解析不对: %v", sections["kube_master"])
		}
	})

	t.Run("空文本", func(t *testing.T) {
		if sections := ParseInventorySections(""); len(sections) != 0 {
			t.Fatalf("应为空映射，实际 %v", sections)
		}
	})
}

// --- validate_rendered ---

func TestValidateRendered(t *testing.T) {
	validHosts := func(root string) string {
		return "[etcd]\n10.0.0.11\n10.0.0.12\n10.0.0.13\n\n[kube_master]\n" +
			"10.0.0.11 k8s_nodename='master-01'\n10.0.0.12 k8s_nodename='master-02'\n" +
			"10.0.0.13 k8s_nodename='master-03'\n\n[kube_node]\n\n[ex_lb]\n\n[all:vars]\nbase_dir=\"" + root + "\"\n"
	}
	ha3 := []DeployNode{
		{ID: 1, IPAddress: "10.0.0.11", SSHPort: 22, SSHUser: "root", Roles: []string{"master", "etcd"}},
		{ID: 2, IPAddress: "10.0.0.12", SSHPort: 22, SSHUser: "root", Roles: []string{"master", "etcd"}},
		{ID: 3, IPAddress: "10.0.0.13", SSHPort: 22, SSHUser: "root", Roles: []string{"master", "etcd"}},
	}
	config := "K8S_VER: \"1.29.4\"\nSEcURE_PORT: \"6443\"\n"

	t.Run("正常配置通过", func(t *testing.T) {
		root := fixtureRoot(t)
		if err := ValidateRendered(validHosts(root), config, specFor("demo"), ha3, root, nil); err != nil {
			t.Fatalf("不应失败: %v", err)
		}
	})

	t.Run("非法 YAML 被拒", func(t *testing.T) {
		root := fixtureRoot(t)
		err := ValidateRendered(validHosts(root), "K8S_VER: \"1.29.4\"\n  bad: [unclosed\n", specFor("demo"), ha3, root, nil)
		wantCompileError(t, err, "不是合法 YAML")
	})

	t.Run("解析后不是键值结构被拒", func(t *testing.T) {
		root := fixtureRoot(t)
		err := ValidateRendered(validHosts(root), "- a\n- b\n", specFor("demo"), ha3, root, nil)
		wantCompileError(t, err, "不是键值结构")
	})

	t.Run("节点漏出角色段被拒", func(t *testing.T) {
		root := fixtureRoot(t)
		hosts := validHosts(root)
		hosts = strings.Replace(hosts, "10.0.0.13 k8s_nodename='master-03'\n", "", 1)
		err := ValidateRendered(hosts, config, specFor("demo"), ha3, root, nil)
		wantCompileError(t, err, "10.0.0.13", "kube_master")
	})

	t.Run("地址落错段被拒", func(t *testing.T) {
		root := fixtureRoot(t)
		nodes := append(append([]DeployNode{}, ha3...), DeployNode{ID: 4, IPAddress: "10.0.0.21", Roles: []string{"node"}})
		hosts := validHosts(root)
		hosts = strings.Replace(hosts, "[kube_master]\n", "[kube_master]\n10.0.0.21\n", 1)
		hosts = strings.Replace(hosts, "[kube_node]\n", "[kube_node]\n10.0.0.21\n", 1)
		err := ValidateRendered(hosts, config, specFor("demo"), nodes, root, nil)
		wantCompileError(t, err, "10.0.0.21", "没有 master")
	})

	t.Run("任务节点之外的地址被拒", func(t *testing.T) {
		root := fixtureRoot(t)
		hosts := validHosts(root)
		hosts = strings.Replace(hosts, "[kube_master]\n", "[kube_master]\n10.9.9.9\n", 1)
		err := ValidateRendered(hosts, config, specFor("demo"), ha3, root, nil)
		wantCompileError(t, err, "10.9.9.9", "任务节点之外")
	})

	t.Run("etcd 段由 master 兜底时通过", func(t *testing.T) {
		root := fixtureRoot(t)
		nodes := []DeployNode{{ID: 1, IPAddress: "10.0.0.11", Roles: []string{"master"}}}
		hosts := "[etcd]\n10.0.0.11\n\n[kube_master]\n10.0.0.11 k8s_nodename='master-01'\n\n" +
			"[kube_node]\n\n[ex_lb]\n\n[all:vars]\nbase_dir=\"" + root + "\"\n"
		if err := ValidateRendered(hosts, config, specFor("demo"), nodes, root, nil); err != nil {
			t.Fatalf("AIO 拓扑应通过: %v", err)
		}
	})

	t.Run("明文凭据被拒", func(t *testing.T) {
		root := fixtureRoot(t)
		err := ValidateRendered(validHosts(root), "ansible_password: \"hunter2\"\n", specFor("demo"), ha3, root, nil)
		wantCompileError(t, err, "明文凭据", "config.yml 的 ansible_password")
	})

	t.Run("平台机缺解释器被拒", func(t *testing.T) {
		root := fixtureRoot(t)
		hosts := strings.Replace(validHosts(root), "[all:vars]\n",
			"[all:vars]\nansible_python_interpreter=\"/opt/not-there/python3\"\n", 1)
		err := ValidateRendered(hosts, config, specFor("demo"), ha3, root, func(string) bool { return false })
		wantCompileError(t, err, "/opt/not-there/python3", "connection: local")
	})
}

// --- missing_python_interpreter ---

func TestPythonInterpreterCheck(t *testing.T) {
	hosts := func(value string) string { return "[all:vars]\nansible_python_interpreter=" + value + "\n" }

	t.Run("不存在的路径被报出", func(t *testing.T) {
		if got := MissingPythonInterpreter(hosts("/opt/missing/python3"), func(string) bool { return false }); got != "/opt/missing/python3" {
			t.Fatalf("应返回缺失路径，实际 %q", got)
		}
	})

	t.Run("存在的路径通过", func(t *testing.T) {
		if got := MissingPythonInterpreter(hosts("/usr/bin/python3"), func(string) bool { return true }); got != "" {
			t.Fatalf("应返回空串，实际 %q", got)
		}
	})

	t.Run("非绝对路径不检查", func(t *testing.T) {
		if got := MissingPythonInterpreter(hosts("python3"), func(string) bool { return false }); got != "" {
			t.Fatalf("相对路径应由 ansible 自己探测，实际 %q", got)
		}
	})

	t.Run("没有这个变量不检查", func(t *testing.T) {
		if got := MissingPythonInterpreter("[all:vars]\nbin_dir=\"/opt/kube/bin\"\n", func(string) bool { return false }); got != "" {
			t.Fatalf("应返回空串，实际 %q", got)
		}
	})

	t.Run("带引号的值同样识别", func(t *testing.T) {
		if got := MissingPythonInterpreter(hosts("\"/opt/missing/python3\""), func(string) bool { return false }); got != "/opt/missing/python3" {
			t.Fatalf("应去掉引号后返回，实际 %q", got)
		}
	})
}

// --- render_config 覆盖 ---

func TestRenderConfigOverrides(t *testing.T) {
	render := func(t *testing.T, spec DeploySpec) string {
		t.Helper()
		root := fixtureRoot(t)
		variables, err := ReadKubeaszVariables(root)
		mustNotFail(t, err)
		text, err := RenderConfig(readTemplate(t, root, "example/config.yml"), spec, variables, "online",
			[]DeployNode{nodeAt("10.0.0.11", "master")}, false)
		mustNotFail(t, err)
		return text
	}

	t.Run("根证书与组件证书分开写", func(t *testing.T) {
		spec := specFor("demo")
		spec.CertValidityOn, spec.CAValidityYears, spec.CertValidityYr = true, 10, 5
		text := render(t, spec)
		if !strings.Contains(text, `CA_EXPIRY: "87600h"`) {
			t.Fatalf("CA_EXPIRY 应为 87600h:\n%s", text)
		}
		if !strings.Contains(text, `CERT_EXPIRY: "43800h"`) {
			t.Fatalf("CERT_EXPIRY 应为 43800h")
		}
	})

	t.Run("100 年与 kubeasz 默认值一致", func(t *testing.T) {
		spec := specFor("demo")
		spec.CertValidityOn, spec.CAValidityYears, spec.CertValidityYr = true, 100, 100
		text := render(t, spec)
		if !strings.Contains(text, `CA_EXPIRY: "876000h"`) {
			t.Fatalf("100 年应为 876000h（kubeasz 默认值），不能按 365.25 算")
		}
	})

	t.Run("关闭时保留模板默认值", func(t *testing.T) {
		text := render(t, specFor("demo"))
		if !strings.Contains(text, `CA_EXPIRY: "876000h"`) || !strings.Contains(text, `CERT_EXPIRY: "438000h"`) {
			t.Fatalf("模板默认值应原样保留")
		}
	})

	t.Run("data_dir 同时改四个存储变量", func(t *testing.T) {
		spec := specFor("demo")
		spec.DataDirEnabled, spec.DataDir = true, "/data/k8s/"
		text := render(t, spec)
		for _, want := range []string{
			`ETCD_DATA_DIR: "/data/k8s/etcd"`,
			`CONTAINERD_STORAGE_DIR: "/data/k8s/containerd"`,
			`CONTAINERD_ROOT_DIR: "/data/k8s/containerd"`,
			`KUBELET_ROOT_DIR: "/data/k8s/kubelet"`,
		} {
			if !strings.Contains(text, want) {
				t.Fatalf("缺少 %s:\n%s", want, text)
			}
		}
	})

	t.Run("关闭 data_dir 保留模板路径", func(t *testing.T) {
		text := render(t, specFor("demo"))
		if !strings.Contains(text, `ETCD_DATA_DIR: "/var/lib/etcd"`) {
			t.Fatalf("模板路径应原样保留")
		}
	})
}

// --- bin_dir ---

func TestBinDir(t *testing.T) {
	t.Run("带引号与不带引号都能读", func(t *testing.T) {
		if got := BinDir("[all:vars]\nbin_dir=\"/opt/custom/bin\"\n"); got != "/opt/custom/bin" {
			t.Fatalf("带引号读取失败: %q", got)
		}
		if got := BinDir("[all:vars]\nbin_dir=/opt/plain/bin\n"); got != "/opt/plain/bin" {
			t.Fatalf("不带引号读取失败: %q", got)
		}
	})

	t.Run("缺失时退回上游默认值", func(t *testing.T) {
		if got := BinDir("[all:vars]\n"); got != "/opt/kube/bin" {
			t.Fatalf("应退回默认值，实际 %q", got)
		}
	})

	t.Run("不误认嵌套出现", func(t *testing.T) {
		text := "cluster_dir=\"{{ base_dir }}/clusters/demo\"\n"
		if got := BinDir(text); got != "/opt/kube/bin" {
			t.Fatalf("嵌套出现不应被当成顶格变量，实际 %q", got)
		}
	})
}

// --- certificate_hosts ---

func TestCertificateHosts(t *testing.T) {
	t.Run("填写地址在前网卡地址在后", func(t *testing.T) {
		node := nodeAt("203.0.113.11", "master")
		node.ClusterIP = "10.0.0.11"
		got := CertificateHosts([]DeployNode{node}, nil)
		if len(got) != 2 || got[0] != "203.0.113.11" || got[1] != "10.0.0.11" {
			t.Fatalf("顺序不对: %v", got)
		}
	})

	t.Run("两个地址相同只留一条", func(t *testing.T) {
		got := CertificateHosts([]DeployNode{nodeAt("10.0.0.11", "master")}, nil)
		if len(got) != 1 || got[0] != "10.0.0.11" {
			t.Fatalf("应只留一条: %v", got)
		}
	})

	t.Run("每台机器贡献两个地址", func(t *testing.T) {
		first := nodeAt("203.0.113.11", "master")
		first.ClusterIP = "10.0.0.11"
		second := nodeAt("203.0.113.12", "master")
		second.ClusterIP = "10.0.0.12"
		got := CertificateHosts([]DeployNode{first, second}, nil)
		want := []string{"203.0.113.11", "10.0.0.11", "203.0.113.12", "10.0.0.12"}
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("应为 %v，实际 %v", want, got)
		}
	})

	t.Run("空地址被跳过", func(t *testing.T) {
		if got := CertificateHosts([]DeployNode{{ID: 1}, {ID: 2, IPAddress: "10.0.0.11"}}, []string{""}); len(got) != 1 {
			t.Fatalf("空地址应跳过: %v", got)
		}
	})
}

// --- master_cert_hosts 整块渲染 ---

func TestMasterCertHostsRendering(t *testing.T) {
	render := func(t *testing.T, nodes []DeployNode, template string) string {
		t.Helper()
		root := fixtureRoot(t)
		variables, err := ReadKubeaszVariables(root)
		mustNotFail(t, err)
		if template == "" {
			template = readTemplate(t, root, "example/config.yml")
		}
		text, err := RenderConfig(template, specFor("demo"), variables, "online", nodes, true)
		mustNotFail(t, err)
		return text
	}
	certHosts := func(text string) []string {
		lines := strings.Split(text, "\n")
		out := []string{}
		start := -1
		for index, line := range lines {
			if line == masterCertHostsKey+":" {
				start = index
				break
			}
		}
		if start < 0 {
			return out
		}
		for _, line := range lines[start+1:] {
			if !strings.HasPrefix(line, "  - ") {
				break
			}
			out = append(out, strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "  - ")), `"`))
		}
		return out
	}

	t.Run("公网与网卡地址都进证书", func(t *testing.T) {
		node := nodeAt("114.67.89.90", "master", "node")
		node.ClusterIP = "172.30.0.16"
		got := certHosts(render(t, []DeployNode{node}, ""))
		if strings.Join(got, ",") != "114.67.89.90,172.30.0.16" {
			t.Fatalf("应为两个地址，实际 %v", got)
		}
	})

	t.Run("模板示例地址全部消失", func(t *testing.T) {
		text := render(t, []DeployNode{nodeAt("192.168.1.10", "master")}, "")
		for _, gone := range []string{"10.1.1.1", "k8s.easzlab.io", "www.test.com"} {
			if strings.Contains(text, gone) {
				t.Fatalf("示例地址 %s 不应残留", gone)
			}
		}
	})

	t.Run("替换只吃掉本块，邻居变量保留", func(t *testing.T) {
		text := render(t, []DeployNode{nodeAt("192.168.1.10", "master")}, "")
		for _, keep := range []string{`CA_EXPIRY: "876000h"`, `CERT_EXPIRY: "438000h"`, `ETCD_DATA_DIR: "/var/lib/etcd"`} {
			if !strings.Contains(text, keep) {
				t.Fatalf("邻居变量 %s 被误删", keep)
			}
		}
	})

	t.Run("产物仍是合法 YAML 且为列表", func(t *testing.T) {
		node := nodeAt("114.67.89.90", "master")
		node.ClusterIP = "172.30.0.16"
		text := render(t, []DeployNode{node}, "")
		if err := ValidateRendered("[kube_master]\n114.67.89.90\n\n[all:vars]\n", text, specFor("demo"),
			[]DeployNode{node}, fixtureRoot(t), nil); err != nil {
			t.Fatalf("渲染结果应是合法 YAML: %v", err)
		}
	})

	t.Run("模板没有这个键时补一块", func(t *testing.T) {
		root := fixtureRoot(t)
		template := readTemplate(t, root, "example/config.yml")
		template = strings.Replace(template,
			"MASTER_CERT_HOSTS:\n  - \"10.1.1.1\"\n  - \"k8s.easzlab.io\"\n  #- \"www.test.com\"\n", "", 1)
		if strings.Contains(template, masterCertHostsKey) {
			t.Fatal("夹具应当已删掉该键")
		}
		node := nodeAt("114.67.89.90", "master")
		node.ClusterIP = "172.30.0.16"
		got := certHosts(render(t, []DeployNode{node}, template))
		if strings.Join(got, ",") != "114.67.89.90,172.30.0.16" {
			t.Fatalf("应补出整块，实际 %v", got)
		}
	})

	t.Run("块内空行被一起吃掉", func(t *testing.T) {
		root := fixtureRoot(t)
		template := readTemplate(t, root, "example/config.yml")
		template = strings.Replace(template,
			"MASTER_CERT_HOSTS:\n  - \"10.1.1.1\"\n  - \"k8s.easzlab.io\"\n  #- \"www.test.com\"\n",
			"MASTER_CERT_HOSTS:\n\n  - \"10.1.1.1\"\n\n  - \"k8s.easzlab.io\"\n\n  #- \"www.test.com\"\n\n", 1)
		node := nodeAt("114.67.89.90", "master")
		node.ClusterIP = "172.30.0.16"
		text := render(t, []DeployNode{node}, template)
		if strings.Contains(text, "10.1.1.1") || strings.Contains(text, "k8s.easzlab.io") {
			t.Fatalf("块内空行后的示例地址也应消失:\n%s", text)
		}
		if !strings.Contains(text, `CA_EXPIRY: "876000h"`) {
			t.Fatal("邻居变量被误删")
		}
	})

	t.Run("块后分隔空行保留", func(t *testing.T) {
		root := fixtureRoot(t)
		template := strings.Replace(readTemplate(t, root, "example/config.yml"),
			"  #- \"www.test.com\"\n", "  #- \"www.test.com\"\n\n", 1)
		text := render(t, []DeployNode{nodeAt("192.168.1.10", "master")}, template)
		if !strings.Contains(text, masterCertHostsKey+":\n  - \"192.168.1.10\"\n\nCA_EXPIRY:") {
			t.Fatalf("块后的空行属于下一段，必须保留:\n%s", text)
		}
	})

	t.Run("不传节点时原样保留", func(t *testing.T) {
		root := fixtureRoot(t)
		variables, err := ReadKubeaszVariables(root)
		mustNotFail(t, err)
		text, err := RenderConfig(readTemplate(t, root, "example/config.yml"), specFor("demo"), variables, "online", nil, false)
		mustNotFail(t, err)
		got := certHosts(text)
		if strings.Join(got, ",") != "10.1.1.1,k8s.easzlab.io" {
			t.Fatalf("模板示例应原样保留，实际 %v", got)
		}
	})

	t.Run("落盘的 config.yml 带着两个地址", func(t *testing.T) {
		root := fixtureRoot(t)
		node := nodeAt("114.67.89.90", "master", "node")
		node.ClusterIP = "172.30.0.16"
		spec := specFor("cert-demo")
		result, err := CompileCluster(spec, []DeployNode{node}, Credentials{}, root, "online")
		mustNotFail(t, err)
		raw, err := os.ReadFile(result.ConfigPath)
		mustNotFail(t, err)
		got := certHosts(string(raw))
		if strings.Join(got, ",") != "114.67.89.90,172.30.0.16" {
			t.Fatalf("落盘产物地址不对: %v", got)
		}
	})
}

// --- 占位符索取范围 ---

func TestPlaceholderScope(t *testing.T) {
	root := fixtureRoot(t)
	variables, err := ReadKubeaszVariables(root)
	mustNotFail(t, err)
	template := readTemplate(t, root, "example/config.yml")

	t.Run("模板里没有的变量不索要", func(t *testing.T) {
		partial := strings.ReplaceAll(template, "__headlamp__", "")
		trimmed := map[string]string{}
		for key, value := range variables {
			if key != "headlampVer" {
				trimmed[key] = value
			}
		}
		if _, err := RenderConfig(partial, specFor("demo"), trimmed, "online", nil, false); err != nil {
			t.Fatalf("不该因为用不到的变量缺失而失败: %v", err)
		}
	})

	t.Run("用到却没有变量仍然失败", func(t *testing.T) {
		_, err := RenderConfig(template, specFor("demo"), map[string]string{"K8S_BIN_VER": "v1.29.4"}, "online", nil, false)
		wantCompileError(t, err, "缺少组件版本变量", "__flannel__(flannelVer)")
	})

	t.Run("人工填写的占位符不算残留", func(t *testing.T) {
		withOperator := template + "nacos_user: \"__dbuser__\"\nnacos_pass: \"__yourpassword__\"\n"
		if _, err := RenderConfig(withOperator, specFor("demo"), variables, "online", nil, false); err != nil {
			t.Fatalf("人工占位符应放过: %v", err)
		}
	})

	t.Run("未知占位符仍然报错", func(t *testing.T) {
		withUnknown := template + "weird: \"__weird_ver__\"\n"
		_, err := RenderConfig(withUnknown, specFor("demo"), variables, "online", nil, false)
		wantCompileError(t, err, "__weird_ver__", "映射表不一致")
	})
}

// --- 自建外部负载均衡的 inventory ---

func TestExternalLBInventory(t *testing.T) {
	ha3 := []DeployNode{
		nodeAt("10.0.0.11", "master", "etcd"), nodeAt("10.0.0.12", "master", "etcd"), nodeAt("10.0.0.13", "master", "etcd"),
	}
	lbs := []DeployNode{
		{ID: 4, IPAddress: "10.0.0.101", SSHPort: 22, SSHUser: "root", Roles: []string{"loadbalancer"}},
		{ID: 5, IPAddress: "10.0.0.102", SSHPort: 22, SSHUser: "root", Roles: []string{"loadbalancer"}},
	}
	selfSpec := func(vip string) DeploySpec {
		spec := specFor("demo")
		spec.LBMode, spec.LBVIP = LBModeSelf, vip
		return spec
	}
	// lbLines 取 [ex_lb] 段的**整行**（不是 ParseInventorySections 那种只取首字段的视图），
	// 因为 host vars 就在地址之后。
	lbLines := func(text string) []string {
		out := []string{}
		for _, line := range strings.Split(sectionText(text, lbSection), "\n") {
			if strings.TrimSpace(line) != "" {
				out = append(out, strings.TrimSpace(line))
			}
		}
		return out
	}

	t.Run("未启用时段内为空", func(t *testing.T) {
		text := renderHosts(t, specFor("demo"), append(append([]DeployNode{}, ha3...), lbs...), Credentials{})
		if lines := lbLines(text); len(lines) != 0 {
			t.Fatalf("不应渲染主机行，实际 %v", lines)
		}
		if !strings.Contains(text, "[ex_lb]") {
			t.Fatal("段头必须保留，否则清理剧本的 when 条件会引用未定义变量")
		}
	})

	t.Run("启用后一主一备", func(t *testing.T) {
		text := renderHosts(t, selfSpec("10.0.0.100"), append(append([]DeployNode{}, ha3...), lbs...), Credentials{})
		lines := lbLines(text)
		if len(lines) != 2 {
			t.Fatalf("应有两条主机行，实际 %v", lines)
		}
		if !strings.Contains(text, "LB_ROLE=master") || !strings.Contains(text, "LB_ROLE=backup") {
			t.Fatalf("应有一主一备:\n%s", text)
		}
	})

	t.Run("host vars 写在主机行而不是 all:vars", func(t *testing.T) {
		text := renderHosts(t, selfSpec("10.0.0.100"), append(append([]DeployNode{}, ha3...), lbs...), Credentials{})
		for _, line := range lbLines(text) {
			if !strings.Contains(line, "EX_APISERVER_VIP=10.0.0.100") {
				t.Fatalf("VIP 应在主机行上: %s", line)
			}
		}
		if strings.Contains(sectionText(text, "all:vars"), "EX_APISERVER_VIP") {
			t.Fatal("VIP 不能写进 all:vars，否则两台都变成同一个 keepalived 角色")
		}
	})

	t.Run("LB 行不写 k8s_nodename", func(t *testing.T) {
		text := renderHosts(t, selfSpec("10.0.0.100"), append(append([]DeployNode{}, ha3...), lbs...), Credentials{})
		for _, line := range lbLines(text) {
			if strings.Contains(line, "k8s_nodename") {
				t.Fatalf("ex_lb 行不应写 k8s_nodename: %s", line)
			}
		}
	})

	t.Run("master 角色跟着快照顺序", func(t *testing.T) {
		reversed := []DeployNode{
			{ID: 9, IPAddress: "10.0.0.109", Roles: []string{"loadbalancer"}},
			{ID: 2, IPAddress: "10.0.0.102", Roles: []string{"loadbalancer"}},
		}
		text := renderHosts(t, selfSpec("10.0.0.100"), append(append([]DeployNode{}, ha3...), reversed...), Credentials{})
		lines := lbLines(text)
		if !strings.HasPrefix(lines[0], "10.0.0.102 ") || !strings.Contains(lines[0], "LB_ROLE=master") {
			t.Fatalf("id 小的应排第一并当 master，实际 %v", lines)
		}
	})

	t.Run("LB 机器不串进集群段", func(t *testing.T) {
		text := renderHosts(t, selfSpec("10.0.0.100"), append(append([]DeployNode{}, ha3...), lbs...), Credentials{})
		sections := ParseInventorySections(text)
		for _, name := range []string{"etcd", "kube_master", "kube_node"} {
			for _, address := range sections[name] {
				if strings.HasPrefix(address, "10.0.0.10") && address != "10.0.0.11" && address != "10.0.0.12" && address != "10.0.0.13" {
					t.Fatalf("[%s] 段混进了 LB 机器 %s", name, address)
				}
			}
		}
	})

	t.Run("端口跟着 apiserver 端口", func(t *testing.T) {
		spec := selfSpec("10.0.0.100")
		spec.APIServerPort = 8443
		text := renderHosts(t, spec, append(append([]DeployNode{}, ha3...), lbs...), Credentials{})
		if !strings.Contains(text, "EX_APISERVER_PORT=8443") {
			t.Fatalf("应跟随 apiserver 端口 8443:\n%s", text)
		}
	})

	t.Run("单台 LB 机器被拒", func(t *testing.T) {
		spec := selfSpec("10.0.0.100")
		template := readTemplate(t, fixtureRoot(t), "example/hosts.multi-node")
		_, err := RenderHosts(template, spec, append(append([]DeployNode{}, ha3...), lbs[0]), Credentials{}, t.TempDir())
		wantCompileError(t, err, "至少需要 2 台机器", "VRRP 对端")
	})

	t.Run("缺 VIP 被拒", func(t *testing.T) {
		spec := selfSpec("")
		template := readTemplate(t, fixtureRoot(t), "example/hosts.multi-node")
		_, err := RenderHosts(template, spec, append(append([]DeployNode{}, ha3...), lbs...), Credentials{}, t.TempDir())
		wantCompileError(t, err, "没有填写 VIP")
	})

	t.Run("非法 VIP 被拒", func(t *testing.T) {
		spec := selfSpec("10.0.0")
		template := readTemplate(t, fixtureRoot(t), "example/hosts.multi-node")
		_, err := RenderHosts(template, spec, append(append([]DeployNode{}, ha3...), lbs...), Credentials{}, t.TempDir())
		wantCompileError(t, err, "不是合法的 IPv4 地址")
	})

	t.Run("VIP 与节点地址重合被拒", func(t *testing.T) {
		spec := selfSpec("10.0.0.13")
		template := readTemplate(t, fixtureRoot(t), "example/hosts.multi-node")
		_, err := RenderHosts(template, spec, append(append([]DeployNode{}, ha3...), lbs...), Credentials{}, t.TempDir())
		wantCompileError(t, err, "与集群中某台机器已有的地址相同")
	})

	t.Run("LB 机器兼任集群角色被允许", func(t *testing.T) {
		shared := []DeployNode{
			{ID: 1, IPAddress: "10.0.0.11", SSHPort: 22, SSHUser: "root", Roles: []string{"master", "etcd", "loadbalancer"}},
			{ID: 2, IPAddress: "10.0.0.12", SSHPort: 22, SSHUser: "root", Roles: []string{"master", "etcd", "loadbalancer"}},
			{ID: 3, IPAddress: "10.0.0.13", SSHPort: 22, SSHUser: "root", Roles: []string{"master", "etcd"}},
		}
		text := renderHosts(t, selfSpec("10.0.0.100"), shared, Credentials{})
		if len(lbLines(text)) != 2 {
			t.Fatalf("同机方案应渲染两条 LB 行，实际 %v", lbLines(text))
		}
	})

	t.Run("同机时所有监听地址收窄到 VIP", func(t *testing.T) {
		shared := []DeployNode{
			{ID: 1, IPAddress: "10.0.0.11", Roles: []string{"master", "loadbalancer"}},
			{ID: 2, IPAddress: "10.0.0.12", Roles: []string{"master", "loadbalancer"}},
			{ID: 3, IPAddress: "10.0.0.13", Roles: []string{"master"}},
		}
		text := renderHosts(t, selfSpec("10.0.0.100"), shared, Credentials{})
		for _, line := range lbLines(text) {
			if !strings.Contains(line, "LB_LISTEN_ADDRESS=10.0.0.100") {
				t.Fatalf("同机时每台都要收窄: %s", line)
			}
		}
	})

	t.Run("专用机器不写监听地址", func(t *testing.T) {
		text := renderHosts(t, selfSpec("10.0.0.100"), append(append([]DeployNode{}, ha3...), lbs...), Credentials{})
		if strings.Contains(text, "LB_LISTEN_ADDRESS") {
			t.Fatal("没有端口冲突时不应引入 ip_nonlocal_bind 依赖")
		}
	})
}

// --- ex_lb 段的自检 ---

func TestExternalLBSectionValidation(t *testing.T) {
	spec := specFor("demo")
	spec.LBMode, spec.LBVIP = LBModeSelf, "10.0.0.100"
	nodes := []DeployNode{
		nodeAt("10.0.0.11", "master", "etcd"), nodeAt("10.0.0.12", "master", "etcd"), nodeAt("10.0.0.13", "master", "etcd"),
		{ID: 4, IPAddress: "10.0.0.101", Roles: []string{"loadbalancer"}},
		{ID: 5, IPAddress: "10.0.0.102", Roles: []string{"loadbalancer"}},
	}
	base := func(root, lb string) string {
		return "[etcd]\n10.0.0.11\n10.0.0.12\n10.0.0.13\n\n[kube_master]\n" +
			"10.0.0.11\n10.0.0.12\n10.0.0.13\n\n[kube_node]\n\n[ex_lb]\n" + lb +
			"\n[all:vars]\nbase_dir=\"" + root + "\"\n"
	}

	t.Run("没有 LB 机器时空段通过", func(t *testing.T) {
		root := fixtureRoot(t)
		plain := specFor("demo")
		if err := ValidateRendered(base(root, ""), "K8S_VER: \"1.29.4\"\n", plain, nodes[:3], root, nil); err != nil {
			t.Fatalf("空段应通过: %v", err)
		}
	})

	t.Run("机器漏出段被拒", func(t *testing.T) {
		root := fixtureRoot(t)
		err := ValidateRendered(base(root, ""), "K8S_VER: \"1.29.4\"\n", spec, nodes, root, nil)
		wantCompileError(t, err, "10.0.0.101", "没有出现在 inventory 的 [ex_lb] 段里")
	})

	t.Run("段里出现非 LB 地址被拒", func(t *testing.T) {
		root := fixtureRoot(t)
		hosts := base(root, "10.0.0.11\n")
		err := ValidateRendered(hosts, "K8S_VER: \"1.29.4\"\n", spec, nodes, root, nil)
		wantCompileError(t, err, "不是负载均衡机器")
	})

	t.Run("段与清单一致时通过", func(t *testing.T) {
		root := fixtureRoot(t)
		hosts := base(root, "10.0.0.101\n10.0.0.102\n")
		if err := ValidateRendered(hosts, "K8S_VER: \"1.29.4\"\n", spec, nodes, root, nil); err != nil {
			t.Fatalf("应通过: %v", err)
		}
	})
}

// --- 自建模式下的证书 SAN ---

func TestExternalLBCertHosts(t *testing.T) {
	render := func(t *testing.T, spec DeploySpec, nodes []DeployNode) []string {
		t.Helper()
		root := fixtureRoot(t)
		variables, err := ReadKubeaszVariables(root)
		mustNotFail(t, err)
		text, err := RenderConfig(readTemplate(t, root, "example/config.yml"), spec, variables, "online", nodes, true)
		mustNotFail(t, err)
		return certHostsOf(text)
	}
	nodes := []DeployNode{nodeAt("10.0.0.11", "master"), nodeAt("10.0.0.12", "master")}
	selfSpec := func(vip string) DeploySpec {
		spec := specFor("demo")
		spec.LBMode, spec.LBVIP = LBModeSelf, vip
		return spec
	}

	t.Run("VIP 追加在节点地址之后", func(t *testing.T) {
		got := render(t, selfSpec("10.0.0.100"), nodes)
		if got[len(got)-1] != "10.0.0.100" {
			t.Fatalf("VIP 应在最后，实际 %v", got)
		}
	})

	t.Run("未启用时没有额外条目", func(t *testing.T) {
		for _, address := range render(t, specFor("demo"), nodes) {
			if address == "10.0.0.100" {
				t.Fatal("未启用不应出现 VIP")
			}
		}
	})

	t.Run("VIP 与节点重合不重复", func(t *testing.T) {
		got := render(t, selfSpec("10.0.0.11"), nodes)
		count := 0
		for _, address := range got {
			if address == "10.0.0.11" {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("地址应只出现一次，实际 %d 次: %v", count, got)
		}
	})

	t.Run("额外地址追加在最后", func(t *testing.T) {
		got := CertificateHosts(nodes, []string{"10.0.0.100"})
		if got[len(got)-1] != "10.0.0.100" {
			t.Fatalf("额外地址应在最后，实际 %v", got)
		}
	})
}

// --- 云内网负载均衡 ---

func TestCloudLBInventory(t *testing.T) {
	ha3 := []DeployNode{
		nodeAt("10.0.0.11", "master", "etcd"), nodeAt("10.0.0.12", "master", "etcd"), nodeAt("10.0.0.13", "master", "etcd"),
	}
	cloudSpec := func(vip string) DeploySpec {
		spec := specFor("demo")
		spec.LBMode, spec.LBVIP = LBModeCloud, vip
		return spec
	}

	t.Run("云模式不渲染 ex_lb 主机行", func(t *testing.T) {
		text := renderHosts(t, cloudSpec("198.51.100.10"), ha3, Credentials{})
		if lines := ParseInventorySections(text)[lbSection]; len(lines) != 0 {
			t.Fatalf("云模式不应有主机行: %v", lines)
		}
	})

	t.Run("云模式不需要负载均衡机器", func(t *testing.T) {
		if _, err := RenderHosts(readTemplate(t, fixtureRoot(t), "example/hosts.multi-node"),
			cloudSpec("198.51.100.10"), ha3, Credentials{}, t.TempDir()); err != nil {
			t.Fatalf("不应失败: %v", err)
		}
	})

	t.Run("云模式拒绝负载均衡机器", func(t *testing.T) {
		nodes := append(append([]DeployNode{}, ha3...), DeployNode{ID: 4, IPAddress: "10.0.0.101", Roles: []string{"loadbalancer"}})
		_, err := RenderHosts(readTemplate(t, fixtureRoot(t), "example/hosts.multi-node"),
			cloudSpec("198.51.100.10"), nodes, Credentials{}, t.TempDir())
		wantCompileError(t, err, "云内网负载均衡不需要（也不允许）负载均衡机器", "10.0.0.101")
	})

	t.Run("云模式必须填地址", func(t *testing.T) {
		_, err := RenderHosts(readTemplate(t, fixtureRoot(t), "example/hosts.multi-node"),
			cloudSpec(""), ha3, Credentials{}, t.TempDir())
		wantCompileError(t, err, "云内网负载均衡地址", "手工指定")
	})

	t.Run("云模式拒绝非法地址", func(t *testing.T) {
		_, err := RenderHosts(readTemplate(t, fixtureRoot(t), "example/hosts.multi-node"),
			cloudSpec("not-an-ip"), ha3, Credentials{}, t.TempDir())
		wantCompileError(t, err, "不是合法的 IPv4 地址")
	})

	t.Run("云模式拒绝与节点重合的地址", func(t *testing.T) {
		_, err := RenderHosts(readTemplate(t, fixtureRoot(t), "example/hosts.multi-node"),
			cloudSpec("10.0.0.11"), ha3, Credentials{}, t.TempDir())
		wantCompileError(t, err, "与集群中某台机器已有的地址相同")
	})

	t.Run("云模式拒绝落在集群网段里的地址", func(t *testing.T) {
		_, err := RenderHosts(readTemplate(t, fixtureRoot(t), "example/hosts.multi-node"),
			cloudSpec("172.20.5.9"), ha3, Credentials{}, t.TempDir())
		wantCompileError(t, err, "落在容器网络", "172.20.0.0/16")
	})

	t.Run("自建模式仍然需要机器", func(t *testing.T) {
		spec := specFor("demo")
		spec.LBMode, spec.LBVIP = LBModeSelf, "10.0.0.100"
		_, err := RenderHosts(readTemplate(t, fixtureRoot(t), "example/hosts.multi-node"), spec, ha3, Credentials{}, t.TempDir())
		wantCompileError(t, err, "至少需要 2 台机器")
	})

	t.Run("未知模式一律当 none", func(t *testing.T) {
		spec := specFor("demo")
		spec.LBMode, spec.LBVIP = "keepalived", "10.0.0.100"
		if LBMode(spec) != LBModeNone {
			t.Fatalf("应为 none，实际 %s", LBMode(spec))
		}
		if LBVIP(spec) != "" {
			t.Fatalf("未启用时 VIP 必须为空，实际 %q", LBVIP(spec))
		}
	})
}

// --- 云模式下的证书 SAN ---

func TestCloudLBCertHosts(t *testing.T) {
	render := func(t *testing.T, spec DeploySpec) []string {
		t.Helper()
		root := fixtureRoot(t)
		variables, err := ReadKubeaszVariables(root)
		mustNotFail(t, err)
		text, err := RenderConfig(readTemplate(t, root, "example/config.yml"), spec, variables, "online",
			[]DeployNode{nodeAt("10.0.0.11", "master"), nodeAt("10.0.0.12", "master")}, true)
		mustNotFail(t, err)
		return certHostsOf(text)
	}

	t.Run("云地址追加在节点地址之后", func(t *testing.T) {
		spec := specFor("demo")
		spec.LBMode, spec.LBVIP = LBModeCloud, "198.51.100.10"
		got := render(t, spec)
		if got[len(got)-1] != "198.51.100.10" {
			t.Fatalf("云地址应在最后，实际 %v", got)
		}
	})

	t.Run("未启用时没有条目", func(t *testing.T) {
		for _, address := range render(t, specFor("demo")) {
			if address == "198.51.100.10" {
				t.Fatal("未启用不应出现云地址")
			}
		}
	})
}

// --- 整条编译 ---

func TestCompileCluster(t *testing.T) {
	nodes := []DeployNode{
		nodeAt("10.0.0.11", "master", "etcd"), nodeAt("10.0.0.12", "master", "etcd"), nodeAt("10.0.0.13", "master", "etcd"),
	}

	t.Run("产物落盘且权限收紧", func(t *testing.T) {
		root := fixtureRoot(t)
		result, err := CompileCluster(specFor("demo"), nodes, Credentials{}, root, "online")
		mustNotFail(t, err)
		for _, path := range []string{result.HostsPath, result.ConfigPath} {
			info, err := os.Stat(path)
			mustNotFail(t, err)
			if info.Mode().Perm() != 0o600 {
				t.Fatalf("%s 权限应为 0600，实际 %v", path, info.Mode().Perm())
			}
		}
		if result.NodeCount != 3 {
			t.Fatalf("节点数应为 3，实际 %d", result.NodeCount)
		}
		if result.ConfigHash == "" || result.Template != "example/hosts.multi-node" {
			t.Fatalf("编译结果元信息不对: %+v", result)
		}
	})

	t.Run("负载均衡机器不算集群节点", func(t *testing.T) {
		root := fixtureRoot(t)
		spec := specFor("demo")
		spec.LBMode, spec.LBVIP = LBModeSelf, "10.0.0.100"
		withLB := append(append([]DeployNode{}, nodes...),
			DeployNode{ID: 4, IPAddress: "10.0.0.101", Roles: []string{"loadbalancer"}},
			DeployNode{ID: 5, IPAddress: "10.0.0.102", Roles: []string{"loadbalancer"}})
		result, err := CompileCluster(spec, withLB, Credentials{}, root, "online")
		mustNotFail(t, err)
		if result.NodeCount != 3 {
			t.Fatalf("LB 机器不应计入节点数，实际 %d", result.NodeCount)
		}
		if len(result.LB.Nodes) != 2 || result.LB.Mode != LBModeSelf || !result.LB.Enabled {
			t.Fatalf("LB 摘要不对: %+v", result.LB)
		}
	})

	t.Run("没有节点直接拒绝", func(t *testing.T) {
		_, err := CompileCluster(specFor("demo"), nil, Credentials{}, fixtureRoot(t), "online")
		wantCompileError(t, err, "没有任何目标节点")
	})

	t.Run("工作区缺模板时报缺失清单", func(t *testing.T) {
		root := fixtureRoot(t)
		mustNotFail(t, os.Remove(filepath.Join(root, "example", "hosts.allinone")))
		_, err := CompileCluster(specFor("demo"), nodes, Credentials{}, root, "online")
		wantCompileError(t, err, "工作区结构不完整", "example/hosts.allinone")
	})
}

// --- 测试内小工具 ---

func findLine(text, fragment string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, fragment) && !strings.HasPrefix(strings.TrimSpace(line), "#") {
			return line
		}
	}
	return ""
}

func nodeNameOf(line string) (string, bool) {
	marker := "k8s_nodename='"
	index := strings.Index(line, marker)
	if index < 0 {
		return "", false
	}
	rest := line[index+len(marker):]
	end := strings.Index(rest, "'")
	if end < 0 {
		return "", false
	}
	return rest[:end], true
}

func sectionText(text, section string) string {
	lines := strings.Split(text, "\n")
	out := []string{}
	inside := false
	for _, line := range lines {
		if strings.TrimSpace(line) == "["+section+"]" {
			inside = true
			continue
		}
		if inside && strings.HasPrefix(strings.TrimSpace(line), "[") {
			break
		}
		if inside {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

func certHostsOf(text string) []string {
	lines := strings.Split(text, "\n")
	out := []string{}
	start := -1
	for index, line := range lines {
		if line == masterCertHostsKey+":" {
			start = index
			break
		}
	}
	if start < 0 {
		return out
	}
	for _, line := range lines[start+1:] {
		if !strings.HasPrefix(line, "  - ") {
			break
		}
		out = append(out, strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "  - ")), `"`))
	}
	return out
}

// TestSplitLines 锁定 Python str.splitlines 的切分口径（见 C006）。
//
// 这一条不需要 fixture，但必须有：语料里的模板全是纯 \n 换行，若把 splitLines 换成
// strings.Split(text, "\n")，44 条语料和 80 个行为点都会照样通过，而真实运维人员从
// Windows 剪切板贴进来的 CRLF 模板会静默多出一个 \r。所以这里单独钉死边界字符集。
func TestSplitLines(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{
		{"纯 LF", "a\nb\nc", []string{"a", "b", "c"}},
		{"尾部 LF", "a\nb\n", []string{"a", "b"}},
		{"CRLF 不留 CR", "a\r\nb\r\n", []string{"a", "b"}},
		{"单个 CR 也是边界", "a\rb", []string{"a", "b"}},
		{"CR 与 LF 相邻不产生空行", "a\r\r\nb", []string{"a", "", "b"}},
		{"垂直制表", "a\vb", []string{"a", "b"}},
		{"换页", "a\fb", []string{"a", "b"}},
		{"文件分隔符", "a\x1cb", []string{"a", "b"}},
		{"组分隔符", "a\x1db", []string{"a", "b"}},
		{"记录分隔符", "a\x1eb", []string{"a", "b"}},
		{"NEL 不是边界", "a\u0085b", []string{"a\u0085b"}},
		{"连续 LF 保留空行", "a\n\nb", []string{"a", "", "b"}},
		{"空串无行", "", []string{}},
		{"只有一个换行", "\n", []string{""}},
		{"行尾 CRLF 后接内容", "a\r\n\r\nb", []string{"a", "", "b"}},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			got := splitLines(item.text)
			if len(got) != len(item.want) {
				t.Fatalf("行数 = %d %q，期望 %d %q", len(got), got, len(item.want), item.want)
			}
			for index := range got {
				if got[index] != item.want[index] {
					t.Fatalf("第 %d 行 = %q，期望 %q（整体 %q）", index, got[index], item.want[index], got)
				}
			}
		})
	}
}
