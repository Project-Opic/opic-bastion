package bastion

import (
	"encoding/json"
	"strings"
	"sync"
	"time"

	"gitcode.com/opic-ontology/opic-techbase/internal/store"
)

// 通用资源存储：v3 的 Api<T> 基类对所有实体共用同一套 CRUD 语义
// （getAll / getPaging / getById / create / updateById / deleteById）。
// 用一张 JSONB 表承载全部实体，让「管理面」行为（增删改查、分页、字段保持）真实可验。
// DB 不可用（本地单元测试、迁移未就绪）时降级为进程内存储，保证行为链可测（E-01）。

const entityTable = "bastion_entities"

var (
	memMu      sync.RWMutex
	mem        = map[string]map[string]map[string]any{}
	dbDown     bool
	dbDownOnce sync.Once
)

func markDBDown() { dbDownOnce.Do(func() { dbDown = true }) }

func useDB() bool { return !dbDown && store.DB != nil }

func decodeRow(row map[string]any) map[string]any {
	var raw []byte
	switch v := row["data"].(type) {
	case string:
		raw = []byte(v)
	case []byte:
		raw = v
	default:
		raw, _ = json.Marshal(v)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		m = map[string]any{}
	}
	return m
}

func memBucket(group string) map[string]map[string]any {
	if mem[group] == nil {
		mem[group] = map[string]map[string]any{}
	}
	return mem[group]
}

func listEntities(group string) []map[string]any {
	if v, handled := realList(group); handled {
		return v
	}
	if useDB() {
		rows, err := store.List(nil,
			"SELECT data::text AS data FROM "+entityTable+" WHERE group_name = $1 ORDER BY created_at ASC", group)
		if err == nil {
			out := make([]map[string]any, 0, len(rows))
			for _, r := range rows {
				out = append(out, normalizeEntity(group, decodeRow(r)))
			}
			return out
		}
		markDBDown()
	}
	memMu.RLock()
	defer memMu.RUnlock()
	out := make([]map[string]any, 0)
	for _, v := range memBucket(group) {
		out = append(out, normalizeEntity(group, v))
	}
	return out
}

func getEntity(group, id string) (map[string]any, bool) {
	if v, found, handled := realGet(group, id); handled {
		return v, found
	}
	if useDB() {
		row, err := store.One(nil,
			"SELECT data::text AS data FROM "+entityTable+" WHERE group_name = $1 AND id = $2", group, id)
		if err == nil {
			if row == nil {
				return nil, false
			}
			return normalizeEntity(group, decodeRow(row)), true
		}
		markDBDown()
	}
	memMu.RLock()
	defer memMu.RUnlock()
	v, ok := memBucket(group)[id]
	return normalizeEntity(group, v), ok
}

func upsertEntity(group, id string, data map[string]any) map[string]any {
	if data == nil {
		data = map[string]any{}
	}
	data["id"] = id
	now := time.Now().UnixMilli()
	if _, exists := data["createdAt"]; !exists {
		data["createdAt"] = now
	}
	data["updatedAt"] = now
	raw, _ := json.Marshal(data)
	if v, handled := realUpsert(group, id, data); handled {
		return v
	}
	if useDB() {
		if _, err := store.Exec(nil,
			"INSERT INTO "+entityTable+" (group_name,id,data) VALUES ($1,$2,$3::jsonb) "+
				"ON CONFLICT (group_name,id) DO UPDATE SET data=EXCLUDED.data, updated_at=now()",
			group, id, string(raw)); err != nil {
			markDBDown()
		} else {
			return normalizeEntity(group, data)
		}
	}
	memMu.Lock()
	defer memMu.Unlock()
	copied := map[string]any{}
	_ = json.Unmarshal(raw, &copied)
	memBucket(group)[id] = copied
	return normalizeEntity(group, copied)
}

func deleteEntity(group, id string) bool {
	if n, handled := realDelete(group, id); handled {
		return n
	}
	if useDB() {
		if n, err := store.Exec(nil,
			"DELETE FROM "+entityTable+" WHERE group_name = $1 AND id = $2", group, id); err == nil {
			return n > 0
		} else {
			markDBDown()
		}
	}
	memMu.Lock()
	defer memMu.Unlock()
	b := memBucket(group)
	if _, ok := b[id]; !ok {
		return false
	}
	delete(b, id)
	return true
}

// pagingEntities 对齐 v3 getPaging：qs.stringify 参数、PageData{items,total}。
// keyword/name 等模糊过滤在结果集上执行，保持「源顺序」（参照 getAll 按 created_at）。
func pagingEntities(group string, page, size int, query map[string]string) ([]map[string]any, int64) {
	all := listEntities(group)
	kw := strings.ToLower(strings.TrimSpace(query["keyword"]))
	if kw == "" {
		kw = strings.ToLower(strings.TrimSpace(query["name"]))
	}
	filtered := make([]map[string]any, 0, len(all))
	for _, item := range all {
		if kw != "" && !strings.Contains(strings.ToLower(jsonFlat(item)), kw) {
			continue
		}
		filtered = append(filtered, item)
	}
	total := int64(len(filtered))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 10
	}
	start := (page - 1) * size
	if start >= len(filtered) {
		return []map[string]any{}, total
	}
	end := start + size
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[start:end], total
}

func jsonFlat(m map[string]any) string {
	b, _ := json.Marshal(m)
	return string(b)
}
