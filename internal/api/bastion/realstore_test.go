package bastion

import (
	"strings"
	"testing"
)

func TestRealTableRoutes(t *testing.T) {
	if len(realTables) != 39 {
		t.Fatalf("real table routes = %d, want 39 (52 resource groups - 13 config/action groups)", len(realTables))
	}
	for group, rt := range realTables {
		if rt.Table == "" || rt.PK == "" || rt.OrderBy == "" {
			t.Errorf("group %q: incomplete route %+v", group, rt)
		}
		if len(rt.Columns) == 0 {
			t.Errorf("group %q: no columns", group)
		}
		seen := map[string]bool{}
		for _, c := range rt.Columns {
			if seen[c.Name] {
				t.Errorf("group %q: duplicate column %q", group, c.Name)
			}
			seen[c.Name] = true
			if c.Kind == "" {
				t.Errorf("group %q column %q: empty kind", group, c.Name)
			}
		}
		if !seen[rt.PK] {
			t.Errorf("group %q: PK %q not in columns", group, rt.PK)
		}
		if !seen[rt.OrderBy] {
			t.Errorf("group %q: OrderBy %q not in columns", group, rt.OrderBy)
		}
	}
}

func TestCamelSnakeConversion(t *testing.T) {
	cases := map[string]string{
		"credentialId":        "credential_id",
		"connectionMode":      "connection_mode",
		"createdAt":           "created_at",
		"updatedAt":           "updated_at",
		"targetUrl":           "target_url",
		"id":                  "id",
		"gatewayChain":        "gateway_chain",
		"recordingUploadKind": "recording_upload_kind",
	}
	for in, want := range cases {
		got := camelToSnake(in)
		if got != want {
			t.Errorf("camelToSnake(%q) = %q, want %q", in, got, want)
		}
		if back := snakeToCamel(got); back != in {
			t.Errorf("snakeToCamel(%q) = %q, want %q", got, back, in)
		}
	}
}

func insertColumns(sql string, table string) map[string]bool {
	prefix := "INSERT INTO " + realSchema + table + " ("
	start := strings.Index(sql, ") VALUES")
	if start < 0 {
		return nil
	}
	body := strings.TrimPrefix(sql[:start], prefix)
	out := map[string]bool{}
	for _, c := range strings.Split(body, ",") {
		out[strings.TrimSpace(c)] = true
	}
	return out
}

func TestBuildUpsertCoversNotNull(t *testing.T) {
	for group, rt := range realTables {
		sql, args := buildUpsert(rt, "probe-id", map[string]any{})
		cols := insertColumns(sql, rt.Table)
		if cols == nil {
			t.Fatalf("group %q: malformed INSERT: %s", group, sql)
		}
		for _, c := range rt.Columns {
			if !c.Nullable && !c.HasDefault && !cols[c.Name] {
				t.Errorf("group %q: NOT NULL column %q missing from INSERT columns", group, c.Name)
			}
		}
		if !cols[rt.PK] {
			t.Errorf("group %q: PK %q missing from INSERT columns", group, rt.PK)
		}
		if !strings.Contains(sql, "ON CONFLICT ("+rt.PK+")") {
			t.Errorf("group %q: missing ON CONFLICT on %q", group, rt.PK)
		}
		if len(cols) != len(args) {
			t.Errorf("group %q: %d columns but %d args", group, len(cols), len(args))
		}
	}
}

func TestBuildUpsertMapsCamelCase(t *testing.T) {
	rt := realTables["admin/assets"]
	sql, args := buildUpsert(rt, "a-1", map[string]any{
		"credentialId":   "cred-1",
		"connectionMode": "direct",
		"port":           int64(22),
		"tags":           []string{"prod"},
		"createdAt":      int64(1700000000000),
		"unknownField":   "must-be-dropped",
	})
	cols := insertColumns(sql, rt.Table)
	for _, want := range []string{"credential_id", "connection_mode", "created_at", "id", "port", "tags"} {
		if !cols[want] {
			t.Errorf("assets INSERT missing column %q: %s", want, sql)
		}
	}
	// 2026-12-06 官方语料校正：官方后端为所有列写值，DB 默认值（enabled=true /
	// connection_mode='direct'）由 defaults_gen.go 显式回填；因此读回永不缺字段，
	// AssetPage 的 record.protocol.toUpperCase() 不会再因 NULL 白屏。
	for _, want := range []string{"enabled", "protocol", "status", "attrs", "gateway_chain"} {
		if !cols[want] {
			t.Errorf("schema column %q must be force-filled with its default: %s", want, sql)
		}
	}
	if cols["unknown_field"] || strings.Contains(sql, "must-be-dropped") {
		t.Errorf("unknown frontend field leaked into SQL: %s", sql)
	}
	if !strings.Contains(sql, "::jsonb") {
		t.Errorf("jsonb column missing ::jsonb cast: %s", sql)
	}
	if len(cols) != len(args) {
		t.Errorf("%d columns but %d args", len(cols), len(args))
	}
}
