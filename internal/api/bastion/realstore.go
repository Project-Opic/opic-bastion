package bastion

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"gitcode.com/opic-ontology/opic-techbase/internal/store"
)

// 真实表路由：C003 的后续收口。
// 参照实例（官方 v3.10.3）的真实 PG schema 已导出，39 个资源组可直接落到真实表；
// 未命中的 13 个组（配置/动作类）继续走 bastion_entities JSONB，行为不回归。
// 迁移未就绪或表不可用时静默回退到 JSONB，不把整个 DB 标记为 down。

const realSchema = "bastion."

func tableFor(group string) (realTable, bool) {
	t, ok := realTables[group]
	if !ok || !useDB() {
		return realTable{}, false
	}
	return t, true
}

func camelToSnake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r + ('a' - 'A'))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func snakeToCamel(s string) string {
	parts := strings.Split(s, "_")
	for i := 1; i < len(parts); i++ {
		if parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

// normalizeValue 把 pgx/GORM 返回的原始值转成前端契约里的 JSON 形状。
func normalizeValue(v any, kind string) any {
	if v == nil {
		return nil
	}
	var raw []byte
	switch x := v.(type) {
	case []byte:
		raw = x
	case string:
		raw = []byte(x)
	default:
		return v
	}
	if kind == "jsonb" {
		var decoded any
		if json.Unmarshal(raw, &decoded) == nil {
			return decoded
		}
	}
	return string(raw)
}

func rowToEntity(row map[string]any, t realTable) map[string]any {
	kinds := make(map[string]string, len(t.Columns))
	for _, c := range t.Columns {
		kinds[c.Name] = c.Kind
	}
	// 以真实 schema 的全列骨架为底：DB 里的 NULL 列必须按类型补成 "" / 0 / [] / {}，
	// 否则前端表格渲染 record.protocol.toUpperCase() 会直接白屏（2026-12-06 线上缺陷）。
	out := entityDefaults(t.Group)
	for k, v := range row {
		if v == nil {
			continue
		}
		out[snakeToCamel(k)] = normalizeValue(v, kinds[k])
	}
	return normalizeEntity(t.Group, out)
}

func realList(group string) ([]map[string]any, bool) {
	t, ok := tableFor(group)
	if !ok {
		return nil, false
	}
	rows, err := store.List(nil, "SELECT * FROM "+realSchema+t.Table+
		" ORDER BY "+t.OrderBy+" ASC NULLS LAST, "+t.PK+" ASC")
	if err != nil {
		return nil, false
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, rowToEntity(r, t))
	}
	return out, true
}

func realGet(group, id string) (map[string]any, bool, bool) {
	t, ok := tableFor(group)
	if !ok {
		return nil, false, false
	}
	row, err := store.One(nil, "SELECT * FROM "+realSchema+t.Table+" WHERE "+t.PK+" = $1", id)
	if err != nil {
		return nil, false, false
	}
	if row == nil {
		return nil, false, true
	}
	return rowToEntity(row, t), true, true
}

func zeroValue(kind string) any {
	switch kind {
	case "bigint", "numeric":
		return int64(0)
	case "boolean":
		return false
	case "jsonb":
		return "{}"
	default:
		return ""
	}
}

func normalizeArg(v any, kind string) any {
	if v == nil {
		return nil
	}
	switch kind {
	case "jsonb":
		b, err := json.Marshal(v)
		if err != nil {
			return "{}"
		}
		return string(b)
	case "bigint":
		switch x := v.(type) {
		case int64:
			return x
		case int:
			return int64(x)
		case float64:
			return int64(x)
		case string:
			if n, err := strconv.ParseInt(x, 10, 64); err == nil {
				return n
			}
			return int64(0)
		default:
			return int64(0)
		}
	case "numeric":
		switch x := v.(type) {
		case float64:
			return x
		default:
			return float64(0)
		}
	case "boolean":
		b, ok := v.(bool)
		return ok && b
	default:
		if s, ok := v.(string); ok {
			return s
		}
		return fmt.Sprint(v)
	}
}

// buildUpsert 纯函数，便于无 DB 的单元测试校验 SQL 构造与 NOT NULL 补齐。
func buildUpsert(t realTable, id string, data map[string]any) (string, []any) {
	cols := make(map[string]realColumn, len(t.Columns))
	for _, c := range t.Columns {
		cols[c.Name] = c
	}
	values := map[string]any{}
	for k, v := range data {
		sn := camelToSnake(k)
		if _, exists := cols[sn]; exists && sn != t.PK && v != nil {
			values[sn] = v
		}
	}
	values[t.PK] = id
	// 官方后端为所有列写值（缺省取 DB 默认/类型零值），因此读回永远不缺字段。
	// 自研后端此前只写请求里出现的列，遗漏列在 PG 里是 NULL，读回即被丢掉。
	for _, c := range t.Columns {
		if c.Name == t.PK {
			continue
		}
		if _, exists := values[c.Name]; !exists {
			values[c.Name] = columnDefault(t.Group, c)
		}
	}

	names := make([]string, 0, len(values))
	for n := range values {
		names = append(names, n)
	}
	sort.Strings(names)

	placeholders := make([]string, 0, len(names))
	updates := make([]string, 0, len(names))
	args := make([]any, 0, len(names))
	for i, n := range names {
		ph := "$" + strconv.Itoa(i+1)
		c := cols[n]
		if c.Kind == "jsonb" {
			ph += "::jsonb"
		}
		placeholders = append(placeholders, ph)
		args = append(args, normalizeArg(values[n], c.Kind))
		if n != t.PK {
			updates = append(updates, n+"=EXCLUDED."+n)
		}
	}
	action := "DO UPDATE SET " + strings.Join(updates, ",")
	if len(updates) == 0 {
		action = "DO NOTHING"
	}
	sql := "INSERT INTO " + realSchema + t.Table + " (" + strings.Join(names, ",") +
		") VALUES (" + strings.Join(placeholders, ",") + ") ON CONFLICT (" + t.PK + ") " + action
	return sql, args
}

func realUpsert(group, id string, data map[string]any) (map[string]any, bool) {
	t, ok := tableFor(group)
	if !ok {
		return nil, false
	}
	sql, args := buildUpsert(t, id, data)
	if _, err := store.Exec(nil, sql, args...); err != nil {
		return nil, false
	}
	// 官方 create 返回按真实表补齐后的完整对象，不是请求体回显。
	return normalizeEntity(group, data), true
}

func realDelete(group, id string) (bool, bool) {
	t, ok := tableFor(group)
	if !ok {
		return false, false
	}
	n, err := store.Exec(nil, "DELETE FROM "+realSchema+t.Table+" WHERE "+t.PK+" = $1", id)
	if err != nil {
		return false, false
	}
	return n > 0, true
}
