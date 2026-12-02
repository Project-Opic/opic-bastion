package k8s

import (
	"strings"
	"testing"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
)

// fakeOps 是内存数据访问接缝，零凭据、零 PostgreSQL 即可跑完整条服务层链路。
type fakeOps struct {
	versions []map[string]any
	systems  []map[string]any
	nextID   int64
}

func (f *fakeOps) List(sql string, args ...any) ([]map[string]any, error) {
	if strings.Contains(sql, "COUNT(*)") {
		return nil, nil
	}
	if strings.Contains(sql, "biz_k8s_supported_os") {
		return f.systems, nil
	}
	return f.versions, nil
}

func (f *fakeOps) One(sql string, args ...any) (map[string]any, error) {
	switch {
	case strings.Contains(sql, "FROM biz_k8s_version_mapping WHERE kubernetes_version"):
		want := strOf(args[0])
		for _, row := range f.versions {
			if strOf(row["kubernetes_version"]) == want {
				return row, nil
			}
		}
		return nil, nil
	case strings.Contains(sql, "FROM biz_k8s_version_mapping WHERE kubernetes_version = $1 AND id <> $2"):
		want, id := strOf(args[0]), intOf(args[1])
		for _, row := range f.versions {
			if strOf(row["kubernetes_version"]) == want && intOf(row["id"]) != id {
				return row, nil
			}
		}
		return nil, nil
	case strings.Contains(sql, "FROM biz_k8s_supported_os WHERE os_type = $1 AND version = $2 AND id <> $3"):
		t, v, id := strOf(args[0]), strOf(args[1]), intOf(args[2])
		for _, row := range f.systems {
			if strOf(row["os_type"]) == t && strOf(row["version"]) == v && intOf(row["id"]) != id {
				return row, nil
			}
		}
		return nil, nil
	case strings.Contains(sql, "FROM biz_k8s_supported_os WHERE os_type"):
		t, v := strOf(args[0]), strOf(args[1])
		for _, row := range f.systems {
			if strOf(row["os_type"]) == t && strOf(row["version"]) == v {
				return row, nil
			}
		}
		return nil, nil
	case strings.Contains(sql, "RETURNING id"):
		f.nextID++
		return map[string]any{"id": f.nextID}, nil
	case strings.Contains(sql, "COUNT(*)"):
		return map[string]any{"count": int64(len(f.versions) + len(f.systems))}, nil
	}
	return nil, nil
}

func (f *fakeOps) Exec(sql string, args ...any) (int64, error) {
	if strings.Contains(sql, "DELETE FROM biz_k8s_version_supported_os") {
		return 0, nil
	}
	if strings.Contains(sql, "INSERT INTO biz_k8s_version_supported_os") {
		return 1, nil
	}
	return 1, nil
}

func (f *fakeOps) Count(sql string, args ...any) (int64, error) {
	return int64(len(f.versions)), nil
}

func useFake(f *fakeOps) func() {
	SetStoreOps(f)
	return func() { SetStoreOps(dbStoreOps{}) }
}

// B 层：version_key 必须是 major*1000+minor 的数值序，字符串排序会把 1.9 排在 1.36 后面。
func TestVersionKeyNumericOrder(t *testing.T) {
	v136, ok1 := VersionKey("v1.36.3")
	v19, ok2 := VersionKey("1.9.10")
	if !ok1 || !ok2 {
		t.Fatalf("解析失败: v1.36.3=%d/%v, 1.9.10=%d/%v", v136, ok1, v19, ok2)
	}
	if v136 <= v19 {
		t.Fatalf("数值序错误: 1.36 的 key=%d 应大于 1.9 的 key=%d", v136, v19)
	}
	if _, ok := VersionKey("nope"); ok {
		t.Fatal("非法版本字符串应返回 ok=false")
	}
}

// B 层：k8s_config/serializers.py 的四条空值文案逐字对齐。
func TestValidateMessages(t *testing.T) {
	if be := ValidateVersion("", "3.6.7"); be == nil || be.Msg != "请填写 Kubernetes 版本。" {
		t.Fatalf("版本空值文案不符: %+v", be)
	}
	if be := ValidateVersion("1.33", ""); be == nil || be.Msg != "请填写 kubeasz 版本。" {
		t.Fatalf("kubeasz 空值文案不符: %+v", be)
	}
	if be := ValidateOS("", "22.04"); be == nil || be.Msg != "请填写操作系统类型。" {
		t.Fatalf("OS 类型空值文案不符: %+v", be)
	}
	if be := ValidateOS("Ubuntu", ""); be == nil || be.Msg != "请填写版本号。" {
		t.Fatalf("OS 版本空值文案不符: %+v", be)
	}
}

// B 层 test_same_os_type_accepts_multiple_versions：同 os_type 不同 version 允许，完全重复拒绝。
func TestOSDuplicateSameTypeDifferentVersion(t *testing.T) {
	f := &fakeOps{
		systems: []map[string]any{{"id": int64(1), "os_type": "Ubuntu", "version": "20.04"}},
		nextID:  1,
	}
	defer useFake(f)()
	u := service.UserInfo{ID: 1, Username: "admin"}

	if _, err := OSCreate(map[string]any{"os_type": "Ubuntu", "version": "22.04"}, u); err != nil {
		t.Fatalf("同类型不同版本应允许，得到: %v", err)
	}
	_, err := OSCreate(map[string]any{"os_type": "Ubuntu", "version": "20.04"}, u)
	if err == nil || err.Error() != "该操作系统类型下的版本已存在，请勿重复添加。" {
		t.Fatalf("重复版本文案不符: %v", err)
	}
}

// B 层 test_deploy_options_skips_inactive_entries。
func TestDeployOptionsSkipsInactive(t *testing.T) {
	versions := []map[string]any{
		{"id": int64(1), "kubernetes_version": "v1.33", "kubeasz_version": "3.6.7", "is_active": true, "supported_system_ids": []int64{10, 20}},
		{"id": int64(2), "kubernetes_version": "v1.32", "kubeasz_version": "3.6.6", "is_active": false, "supported_system_ids": []int64{10}},
	}
	systems := []map[string]any{
		{"id": int64(10), "os_type": "Ubuntu", "version": "22.04", "is_active": true, "notes_url": "https://example.com"},
		{"id": int64(20), "os_type": "CentOS", "version": "7.9", "is_active": false},
	}
	got := BuildDeployOptions(versions, systems)

	vs := got["versions"].([]map[string]any)
	if len(vs) != 1 || strOf(vs[0]["kubernetes_version"]) != "v1.33" {
		t.Fatalf("停用版本应被过滤，得到: %+v", vs)
	}
	ids := vs[0]["supported_system_ids"].([]int64)
	if len(ids) != 1 || ids[0] != 10 {
		t.Fatalf("停用系统的 id 应被剔除，得到: %+v", ids)
	}
	ss := got["systems"].([]map[string]any)
	if len(ss) != 1 || strOf(ss[0]["name"]) != "Ubuntu 22.04" {
		t.Fatalf("系统派生 name 或过滤不符: %+v", ss)
	}
}

// B 层：版本重复的中文错误文案原样保留。
func TestVersionDuplicateMessage(t *testing.T) {
	f := &fakeOps{
		versions: []map[string]any{{"id": int64(1), "kubernetes_version": "1.33", "kubeasz_version": "3.6.7"}},
	}
	defer useFake(f)()
	_, err := VersionCreate(map[string]any{"kubernetes_version": "1.33", "kubeasz_version": "3.6.7"}, service.UserInfo{})
	if err == nil || err.Error() != "该 Kubernetes 版本已存在，请勿重复添加。" {
		t.Fatalf("版本重复文案不符: %v", err)
	}
}

// pgx 对 bigint[] 返回 PG 文本形式；归一化后必须是 []int64，否则前端拿到的是字符串。
func TestInt64SliceOfPGTextForm(t *testing.T) {
	cases := []struct {
		in   any
		want []int64
	}{
		{"{2,3,4}", []int64{2, 3, 4}},
		{"{}", []int64{}},
		{" {10} ", []int64{10}},
		{[]int64{5, 6}, []int64{5, 6}},
		{[]any{float64(7), int32(8)}, []int64{7, 8}},
		{[]byte("{9,11}"), []int64{9, 11}},
	}
	for _, tc := range cases {
		got := int64SliceOf(tc.in)
		if len(got) != len(tc.want) {
			t.Fatalf("int64SliceOf(%#v) = %+v，期望 %+v", tc.in, got, tc.want)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("int64SliceOf(%#v) = %+v，期望 %+v", tc.in, got, tc.want)
			}
		}
	}
}

// jsonb 文本必须还原成结构化数组，串行化后前端可直接读取 supported_systems。
func TestNormalizeVersionRowDecodesJSONText(t *testing.T) {
	row := map[string]any{
		"id":                   int64(1),
		"supported_system_ids": "{2,3}",
		"supported_systems":    `[{"id":2,"name":"Ubuntu 20.04"},{"id":3,"name":"Ubuntu 22.04"}]`,
	}
	normalizeVersionRow(row)

	ids, ok := row["supported_system_ids"].([]int64)
	if !ok || len(ids) != 2 || ids[0] != 2 || ids[1] != 3 {
		t.Fatalf("supported_system_ids 未归一化为 []int64: %#v", row["supported_system_ids"])
	}
	systems, ok := row["supported_systems"].([]any)
	if !ok || len(systems) != 2 {
		t.Fatalf("supported_systems 未解析为数组: %#v", row["supported_systems"])
	}
	if name := strOf(systems[0].(map[string]any)["name"]); name != "Ubuntu 20.04" {
		t.Fatalf("supported_systems 内容不符: %s", name)
	}
}
