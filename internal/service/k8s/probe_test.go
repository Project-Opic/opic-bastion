package k8s

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbeClusterHTTPUsesKubeconfigAndTimesOut(t *testing.T) {
	t.Setenv("K8S_SECRET_KEY", "probe-test-secret")
	t.Setenv("K8S_LEGACY_SECRET_KEY", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer probe-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/version":
			fmt.Fprint(w, `{"gitVersion":"v1.30.0"}`)
		case "/api/v1/nodes":
			fmt.Fprint(w, `{"items":[{"metadata":{"name":"n1"},"status":{"nodeInfo":{"containerRuntimeVersion":"containerd://1.7.0","kubeletVersion":"v1.30.0"},"conditions":[{"type":"Ready","status":"True"}]}}]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	raw := fmt.Sprintf(`apiVersion: v1
clusters:
- cluster:
    server: %s
  name: test
contexts:
- context:
    cluster: test
    user: admin
  name: admin@test
current-context: admin@test
kind: Config
users:
- name: admin
  user:
    token: probe-token
`, server.URL)
	cred := &Credential{EncryptedKubeconfig: encrypted(t, raw)}
	got, err := probeClusterHTTP(Cluster{Name: "test"}, cred)
	if err != nil {
		t.Fatal(err)
	}
	if got.KubeVersion != "v1.30.0" || got.NodeCount != 1 || got.RuntimeVersion != "containerd://1.7.0" {
		t.Fatalf("探测结果不对: %+v", got)
	}
	if got.Message != "连接成功，Kubernetes v1.30.0，节点 1 个" {
		t.Fatalf("成功文案不对: %q", got.Message)
	}
	summary := got.NodeSummary
	if summary["ready"] != 1 || len(summary["not_ready"].([]string)) != 0 {
		t.Fatalf("节点汇总不对: %+v", summary)
	}
	if got := TranslateK8sError(&K8sAPIError{Status: 401, Reason: "Unauthorized"}); got != "Kubernetes 凭据已过期或无效，请重新导入集群凭据" {
		t.Fatalf("401 分类不对: %q", got)
	}
	if got := TranslateK8sError(errors.New("dial tcp: connection refused")); got != "无法连接 Kubernetes API Server，请检查地址、网络和防火墙" {
		t.Fatalf("连接拒绝分类不对: %q", got)
	}
}
