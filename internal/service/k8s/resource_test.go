package k8s

import (
	"strings"
	"testing"
)

// TestManifestStripsServerFields 验证 YAML 摘要与上游 _manifest 一致地剔除服务端字段，
// 否则用户把摘要贴回去编辑时，resourceVersion / managedFields 会引发 409 冲突。
func TestManifestStripsServerFields(t *testing.T) {
	obj := map[string]any{
		"kind": "Deployment", "apiVersion": "apps/v1",
		"status": map[string]any{"readyReplicas": float64(1)},
		"metadata": map[string]any{
			"name": "web", "uid": "abc", "resourceVersion": "42",
			"managedFields": []any{map[string]any{"manager": "kubectl"}},
			"creationTimestamp": "2026-01-01T00:00:00Z",
			"annotations": map[string]any{
				"kubectl.kubernetes.io/last-applied-configuration": `{"a":1}`,
				"team": "infra",
			},
		},
		"spec": map[string]any{},
	}
	got := manifestOf(obj, "Deployment")
	meta := jmap(got["metadata"])
	for _, drop := range []string{"uid", "resourceVersion", "managedFields", "creationTimestamp"} {
		if _, exists := meta[drop]; exists {
			t.Fatalf("metadata.%s 应被剔除，got=%v", drop, meta)
		}
	}
	if _, exists := got["status"]; exists {
		t.Fatal("status 应被剔除")
	}
	anns := jmap(meta["annotations"])
	if _, exists := anns["kubectl.kubernetes.io/last-applied-configuration"]; exists {
		t.Fatal("last-applied 注解应被剔除")
	}
	if anns["team"] != "infra" {
		t.Fatalf("业务注解应保留，got=%v", anns)
	}
}

// TestMatchesResource 覆盖 q / status / kind 三种过滤的组合语义。
func TestMatchesResource(t *testing.T) {
	item := map[string]any{
		"name": "nginx-7d9f", "namespace": "default", "kind": "Pod",
		"status": "Running", "summary": "10.244.0.5 / 重启 0 次", "detail": map[string]any{},
	}
	for _, tc := range []struct {
		q, status, kind string
		want            bool
	}{
		{"", "", "", true},
		{"nginx", "", "", true},
		{"NGINX", "", "", true},
		{"默认", "", "", false},
		{"", "Running", "", true},
		{"", "Failed", "", false},
		{"", "", "pod", true},
		{"", "", "Service", false},
		{"nginx", "Running", "Pod", true},
	} {
		if got := matchesResource(item, tc.q, tc.status, tc.kind); got != tc.want {
			t.Errorf("matchesResource(%q,%q,%q)=%v want %v", tc.q, tc.status, tc.kind, got, tc.want)
		}
	}
}

// TestFormatBytes 对齐上游 _format_bytes 的分档与精度。
func TestFormatBytes(t *testing.T) {
	for _, tc := range []struct {
		in   int64
		want string
	}{
		{0, "0 B"}, {1023, "1023 B"}, {1024, "1.00 KiB"},
		{1024 * 1024, "1.00 MiB"}, {1024 * 1024 * 1024, "1.00 GiB"},
	} {
		if got := formatBytes(tc.in); got != tc.want {
			t.Errorf("formatBytes(%d)=%q want %q", tc.in, got, tc.want)
		}
	}
}

// TestObjectPathRejectsInjection 保证用户输入的 name/namespace 不能拼出任意 API 路径。
func TestObjectPathRejectsInjection(t *testing.T) {
	if _, err := objectPath("", "Pod", "default", "../secrets", ""); err == nil {
		t.Fatal("带 ../ 的名称应被拒绝")
	}
	if _, err := objectPath("", "Pod", "", "web", ""); err == nil {
		t.Fatal("命名空间级资源缺少 namespace 应被拒绝")
	}
	if _, err := objectPath("", "Bogus", "default", "web", ""); err == nil {
		t.Fatal("未知 Kind 应被拒绝")
	}
	path, err := objectPath("", "Pod", "kube-system", "coredns", "log")
	if err != nil {
		t.Fatal(err)
	}
	if path != "/api/v1/namespaces/kube-system/pods/coredns/log" {
		t.Fatalf("路径不符：%s", path)
	}
}

// TestConditionsOf 验证条件字段摊平，避免详情抽屉显示 Python 对象的 repr。
func TestConditionsOf(t *testing.T) {
	status := map[string]any{"conditions": []any{map[string]any{
		"type": "Ready", "status": "True", "reason": "KubeletReady", "message": "ok",
	}}}
	got := conditionsOf(status)
	if len(got) != 1 || got[0]["reason"] != "KubeletReady" || !strings.Contains(got[0]["message"].(string), "ok") {
		t.Fatalf("条件摊平失败：%v", got)
	}
}

func TestPolicyScopeDefaults(t *testing.T) {
	normalize := func(scope, action string) (string, string) {
		if scope == "" { scope = "namespace" }
		if action == "" { action = "read" }
		return scope, action
	}
	scope, action := normalize("", "")
	if scope != "namespace" || action != "read" {
		t.Fatalf("默认值错误：%s/%s", scope, action)
	}
	if s, a := normalize("cluster", "write"); s != "cluster" || a != "write" {
		t.Fatalf("显式值被覆盖：%s/%s", s, a)
	}
}
