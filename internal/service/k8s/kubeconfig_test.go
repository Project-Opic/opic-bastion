package k8s

import (
	"strings"
	"testing"
)

const minimalKubeconfig = `apiVersion: v1
clusters:
- cluster:
    server: https://127.0.0.1:6443
  name: kubernetes
contexts:
- context:
    cluster: kubernetes
    user: admin
  name: admin@kubernetes
current-context: admin@kubernetes
kind: Config
users:
- name: admin
  user:
    token: token
`

func TestParseKubeconfigText(t *testing.T) {
	got, err := ParseKubeconfigText(minimalKubeconfig)
	if err != nil {
		t.Fatal(err)
	}
	if got.APIServer != "https://127.0.0.1:6443" || got.ContextName != "admin@kubernetes" || got.UserName != "admin" {
		t.Fatalf("解析结果不对: %+v", got)
	}
	if _, err := ParseKubeconfigText("apiVersion: v1\nclusters:\n- name: bad\n"); err == nil ||
		err.Error() != "kubeconfig 中缺少 clusters[].cluster.server" {
		t.Fatalf("缺 server 的错误文案不对: %v", err)
	}
	if _, err := ParseKubeconfigText("这不是 YAML: ["); err == nil ||
		err.Error() != "KubeConfig 格式不是合法 YAML，请确认粘贴完整 kubeconfig，并保持原始缩进" {
		t.Fatalf("YAML 错误文案不对: %v", err)
	}
}

func TestNormalizeHardWrappedBase64(t *testing.T) {
	raw := `apiVersion: v1
clusters:
- cluster:
    certificate-authority-data: AAAA
BBBB
CCCC
    server: https://127.0.0.1:6443
  name: docker-desktop
`
	out := NormalizeKubeconfigText(raw)
	if !strings.Contains(out, "certificate-authority-data: AAAABBBBCCCC") {
		t.Fatalf("折行未拼回: %q", out)
	}
	if got := KubeconfigFingerprint("abc"); len(got) != 64 {
		t.Fatalf("指纹不是 sha256 hex: %q", got)
	}
}
