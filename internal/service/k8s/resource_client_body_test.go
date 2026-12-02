package k8s

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestK8sRESTListLargeSecretResponse  guarding 配置与密钥/Helm/统计共用路径：
// 集群 cic3fs 的 Secret 列表约 8.5 MiB，旧 8 MiB 上限会截断 JSON 并报
// "unexpected end of JSON input"。这里用 9 MiB 响应做回归。
func TestK8sRESTListLargeSecretResponse(t *testing.T) {
	payload := `{"kind":"SecretList","apiVersion":"v1","items":[` +
		`{"metadata":{"name":"big","namespace":"default"},"data":{"blob":"` +
		strings.Repeat("x", 9<<20) + `"}}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, payload)
	}))
	defer srv.Close()

	r := &k8sREST{server: srv.URL, client: srv.Client()}
	items, err := r.list("/api/v1/secrets")
	if err != nil {
		t.Fatalf("9 MiB Secret 列表应完整解析，got err=%v", err)
	}
	if len(items) != 1 || jstr(jmap(items[0]["metadata"]), "name") != "big" {
		t.Fatalf("列表项解析异常，got=%v", items)
	}
}
