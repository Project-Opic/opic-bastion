package bastion

import (
	"sort"
	"testing"
)

// 2026-12-06 线上缺陷回归：官方后端按真实表列补齐所有字段，
// 自研后端漏掉 NULL 列导致 AssetPage.tsx:387 record.protocol.toUpperCase() 白屏。
func TestNormalizeEntityFillsAllSchemaColumns(t *testing.T) {
	got := normalizeEntity("admin/assets", map[string]any{
		"id": "a-1", "name": "no-protocol-asset",
	})
	defaults := entityDefaults("admin/assets")
	if len(got) != len(defaults) {
		t.Fatalf("normalized entity has %d keys, schema defaults have %d", len(got), len(defaults))
	}
	for k := range defaults {
		if _, exists := got[k]; !exists {
			t.Errorf("missing schema column %q in response shape", k)
		}
	}
	if protocol, _ := got["protocol"].(string); protocol != "" {
		t.Errorf("protocol should be empty string, got %q", protocol)
	}
	if got["id"] != "a-1" {
		t.Errorf("id lost: %v", got["id"])
	}
	if status, _ := got["status"].(string); status != "active" {
		t.Errorf("status should default to active (official corpus), got %q", status)
	}
	if got["enabled"] != true {
		t.Errorf("enabled should default to true (DB default), got %v", got["enabled"])
	}
	if mode, _ := got["connectionMode"].(string); mode != "direct" {
		t.Errorf("connectionMode should default to direct, got %q", mode)
	}
	if _, ok := got["tags"].([]any); !ok {
		t.Errorf("tags should be an array, got %T", got["tags"])
	}
	if _, ok := got["attrs"].(map[string]any); !ok {
		t.Errorf("attrs should be an object, got %T", got["attrs"])
	}
	if _, leaked := got["unknownField"]; leaked {
		t.Errorf("unknown frontend field should be dropped like official create response")
	}
}

func TestRowToEntityFillsNullColumns(t *testing.T) {
	rt := realTables["admin/assets"]
	row := map[string]any{"id": "a-1", "name": "probe", "protocol": nil}
	got := rowToEntity(row, rt)
	for k := range entityDefaults("admin/assets") {
		if _, exists := got[k]; !exists {
			t.Errorf("rowToEntity missing column %q", k)
		}
	}
	if got["protocol"] != "" {
		t.Errorf("NULL protocol should become empty string, got %v", got["protocol"])
	}
}

func TestSanitizeWireKeepsInternalSecret(t *testing.T) {
	entity := map[string]any{"id": "a-1", "password": "real-secret", "privateKey": "REAL-KEY"}
	wire := sanitizeWire(jsonRoundTrip(entity)).(map[string]any)
	if wire["password"] != "******" || wire["privateKey"] != "******" {
		t.Errorf("wire response not masked: %v", wire)
	}
	if entity["password"] != "real-secret" || entity["privateKey"] != "REAL-KEY" {
		t.Errorf("internal entity mutated by wire sanitizing: %v", entity)
	}
	if normalizeEntity("admin/assets", entity)["password"] != "real-secret" {
		t.Errorf("normalizeEntity must keep real credential for the SSH gateway")
	}
}

func TestBuildUpsertUsesSemanticDefaults(t *testing.T) {
	rt := realTables["admin/assets"]
	_, args := buildUpsert(rt, "a-1", map[string]any{"name": "probe"})
	// INSERT 列按名字排序，占位符顺序与 args 一致
	names := []string{}
	for _, c := range rt.Columns {
		names = append(names, c.Name)
	}
	sort.Strings(names)
	byName := map[string]any{}
	for i, n := range names {
		byName[n] = args[i]
	}
	if byName["status"] != "active" {
		t.Errorf("status should be written as active, got %v", byName["status"])
	}
	if byName["connection_mode"] != "direct" {
		t.Errorf("connection_mode should be written as direct, got %v", byName["connection_mode"])
	}
	if byName["enabled"] != true {
		t.Errorf("enabled should be written as true, got %v", byName["enabled"])
	}
}

func TestAllRealTableGroupsHaveDefaults(t *testing.T) {
	for group, rt := range realTables {
		d := entityDefaults(group)
		if len(d) == 0 {
			t.Errorf("group %q has no schema-derived defaults", group)
		}
		if _, ok := d["id"]; !ok {
			t.Errorf("group %q defaults missing id", group)
		}
		if len(d) < len(rt.Columns) {
			t.Errorf("group %q: %d defaults < %d columns", group, len(d), len(rt.Columns))
		}
	}
}
