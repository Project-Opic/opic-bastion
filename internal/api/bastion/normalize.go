package bastion

import (
	"encoding/json"
	"time"
)

// 官方 v3.10.3 后端的线路形状基准：create/get/paging 一律返回「按真实表列补齐的
// 完整对象」——缺 protocol 时是 ""，不是 JSON 里消失该键。此前自研后端把 DB 的
// NULL 列直接丢掉，AssetPage.tsx:387 的 record.protocol.toUpperCase() 因此白屏。
// 本文件把读写两侧统一到同一张默认值表（defaults_gen.go，由真实 schema 生成）。

func cloneDefault(v any) any {
	switch x := v.(type) {
	case []any:
		out := make([]any, len(x))
		copy(out, x)
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, v := range x {
			out[k] = cloneDefault(v)
		}
		return out
	default:
		return v
	}
}

// entityDefaults 返回该资源组的完整字段骨架（列级零值 + 产品语义默认值）。
func entityDefaults(group string) map[string]any {
	out := map[string]any{}
	for k, v := range columnDefaults[group] {
		out[k] = cloneDefault(v)
	}
	for k, v := range semanticDefaults[group] {
		out[k] = cloneDefault(v)
	}
	return out
}

// columnDefault 给 INSERT 补列值用：camelName -> snake 列默认值。
func columnDefault(group string, col realColumn) any {
	// 产品语义默认值（官方语料观测）优先于类型零值：status='active'、
	// connectionMode='direct' 必须与官方实例一致，不能写成空串。
	if d, found := semanticDefaults[group][snakeToCamel(col.Name)]; found {
		return cloneDefault(d)
	}
	if d, found := columnDefaults[group][snakeToCamel(col.Name)]; found {
		return cloneDefault(d)
	}
	return zeroValue(col.Kind)
}

// normalizeEntity 把任意来源（请求体、DB 行、JSONB 兜底）统一成官方形状的实体。
// 真实表组按列裁剪：未知字段不回显（与官方 create 响应一致）；无真实表的组保留
// 原字段，仅补齐通用审计字段，避免通用 CRUD 页面因缺字段崩溃。
func normalizeEntity(group string, data map[string]any) map[string]any {
	if data == nil {
		data = map[string]any{}
	}
	out := entityDefaults(group)
	if len(out) == 0 {
		for k, v := range data {
			out[k] = cloneDefault(v)
		}
		for k, v := range map[string]any{"id": "", "name": "", "createdAt": int64(0), "updatedAt": int64(0)} {
			if _, exists := out[k]; !exists {
				out[k] = v
			}
		}
		return out
	}
	for k, v := range data {
		if v == nil {
			continue // nil 不覆盖 schema 零值
		}
		if _, known := out[k]; known {
			out[k] = cloneDefault(v)
		}
	}
	if id, _ := out["id"].(string); id == "" {
		if v, ok := data["id"].(string); ok && v != "" {
			out["id"] = v
		}
	}
	for _, k := range []string{"createdAt", "updatedAt"} {
		v, exists := out[k]
		zero := !exists || v == nil
		if !zero {
			switch n := v.(type) {
			case int64:
				zero = n == 0
			case float64:
				zero = n == 0
			}
		}
		if zero {
			if d, ok := data[k]; ok && d != nil {
				out[k] = cloneDefault(d)
			} else if _, ok := columnDefaults[group][k]; ok {
				out[k] = time.Now().UnixMilli()
			}
		}
	}
	return out
}

// sanitizeWire 只在 HTTP 响应层脱敏；DB 内保留真实凭据，供 SSH 网关使用。
// 与官方实例 /admin/assets 的 password:"******" 行为对齐。
var sensitiveKeys = map[string]bool{
	"password": true, "privateKey": true, "passphrase": true,
	"secretKey": true, "accessKeySecret": true, "newPassword": true,
	"newPassword2": true, "oldPassword": true,
}

func sanitizeWire(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			if sensitiveKeys[k] {
				if s, ok := val.(string); ok && s != "" {
					out[k] = "******"
					continue
				}
			}
			out[k] = sanitizeWire(val)
		}
		return out
	case []map[string]any:
		out := make([]map[string]any, len(x))
		for i, m := range x {
			out[i] = sanitizeWire(m).(map[string]any)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = sanitizeWire(item)
		}
		return out
	default:
		return v
	}
}

// maskPlaceholder 防止编辑表单把 "******" 回写成真实密码。
func isMaskPlaceholder(v any) bool {
	s, ok := v.(string)
	return ok && s == "******"
}

// jsonRoundTrip 用于把 map 值深拷贝，避免响应脱敏污染内存/DB 里的实体。
func jsonRoundTrip(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	if json.Unmarshal(b, &out) != nil {
		return v
	}
	return out
}
