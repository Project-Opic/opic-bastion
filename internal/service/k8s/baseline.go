// Package k8s —— K8s 域业务服务：版本基线（k8smanager B 层 k8s_config 的行为等价实现）。
//
// 纪律：
//   - 错误是数据：返回 *errcode.BizErr，不 panic、不跨层抛异常。
//   - 中文错误文案逐字沿用参照实现，不重新措辞（B 层等价判据）。
//   - 唯一写入口在本包的 Create/Update/Delete；API 层不得直接写表。
package k8s

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
	"gitcode.com/opic-ontology/opic-techbase/internal/store"
	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

// storeOps 是数据访问接缝：测试可整体替换为内存实现，无需真实 PostgreSQL。
// 底座形态是包级函数 + 全局 store.DB，这里用函数变量而非 DI 框架（见 02-architecture.md C002）。
type storeOps interface {
	List(sql string, args ...any) ([]map[string]any, error)
	One(sql string, args ...any) (map[string]any, error)
	Exec(sql string, args ...any) (int64, error)
	Count(sql string, args ...any) (int64, error)
}

type dbStoreOps struct{}

func (dbStoreOps) List(sql string, args ...any) ([]map[string]any, error) {
	return store.List(nil, sql, args...)
}
func (dbStoreOps) One(sql string, args ...any) (map[string]any, error) {
	return store.One(nil, sql, args...)
}
func (dbStoreOps) Exec(sql string, args ...any) (int64, error) { return store.Exec(nil, sql, args...) }
func (dbStoreOps) Count(sql string, args ...any) (int64, error) {
	return store.Count(nil, sql, args...)
}

var ops storeOps = dbStoreOps{}

// SetStoreOps 仅供测试注入；生产路径不要调用。
func SetStoreOps(o storeOps) { ops = o }

// ---------- 值对象与纯规则（无 DB，直接可测） ----------

func strOf(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(x)
	case []byte:
		return strings.TrimSpace(string(x))
	default:
		return strings.TrimSpace(fmt.Sprint(x))
	}
}

func boolOf(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case int64:
		return x != 0
	case float64:
		return x != 0
	case string:
		b, _ := strconv.ParseBool(x)
		return b
	default:
		return false
	}
}

func intOf(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int32: // pgx 对 PG INTEGER 返回 int32（如 biz_k8s_machine.ssh_port）
		return int64(x)
	case int16:
		return int64(x)
	case int:
		return int64(x)
	case float64:
		return int64(x)
	case string:
		n, _ := strconv.ParseInt(x, 10, 64)
		return n
	default:
		return 0
	}
}

// int64SliceOf 把 bigint[] 归一化为 []int64。
// pgx 对未注册的数组类型返回 PG 文本形式（{1,2}），字符串分支必须兼容，否则前端拿到的是字符串。
func int64SliceOf(v any) []int64 {
	out := make([]int64, 0)
	switch x := v.(type) {
	case []int64:
		return x
	case []any:
		for _, item := range x {
			if id := intOf(item); id != 0 {
				out = append(out, id)
			}
		}
	case []byte:
		return int64SliceOf(string(x))
	case string:
		trimmed := strings.Trim(strings.TrimSpace(x), "{}")
		if trimmed == "" {
			return out
		}
		for _, part := range strings.Split(trimmed, ",") {
			if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil {
				out = append(out, id)
			}
		}
	}
	return out
}

// jsonArrayOf 把 jsonb 文本解析为结构化数组，避免 API 返回 JSON 字符串。
func jsonArrayOf(v any) any {
	switch x := v.(type) {
	case []any:
		return x
	case []byte:
		return jsonArrayOf(string(x))
	case string:
		var arr []any
		if err := json.Unmarshal([]byte(x), &arr); err == nil {
			return arr
		}
	}
	return []any{}
}

// normalizeVersionRow 统一版本行的派生字段类型，供 API 直接序列化。
func normalizeVersionRow(row map[string]any) map[string]any {
	if row == nil {
		return row
	}
	if v, ok := row["supported_system_ids"]; ok {
		row["supported_system_ids"] = int64SliceOf(v)
	}
	if v, ok := row["supported_systems"]; ok {
		row["supported_systems"] = jsonArrayOf(v)
	}
	return row
}

// VersionKey 复刻参照实现的 major*1000+minor 数值序（字符串排序会把 1.9 排在 1.36 后面，故不可用）。
func VersionKey(s string) (int, bool) {
	t := strings.TrimPrefix(strings.TrimSpace(s), "v")
	parts := strings.Split(t, ".")
	if len(parts) < 2 {
		return 0, false
	}
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || major < 0 || minor < 0 {
		return 0, false
	}
	return major*1000 + minor, true
}

// ValidateVersion / ValidateOS 的文案逐字取自 k8s_config/serializers.py。
func ValidateVersion(k8sVer, kubeaszVer string) *errcode.BizErr {
	if k8sVer == "" {
		return errcode.Fail(errcode.ErrK8sParam, "请填写 Kubernetes 版本。")
	}
	if kubeaszVer == "" {
		return errcode.Fail(errcode.ErrK8sParam, "请填写 kubeasz 版本。")
	}
	return nil
}

func ValidateOS(osType, ver string) *errcode.BizErr {
	if osType == "" {
		return errcode.Fail(errcode.ErrK8sParam, "请填写操作系统类型。")
	}
	if ver == "" {
		return errcode.Fail(errcode.ErrK8sParam, "请填写版本号。")
	}
	return nil
}

// BuildDeployOptions 复刻 k8s/deploy-options/ 的口径：
//   - 只返回 is_active 的版本与操作系统；
//   - supported_system_ids 只含仍然启用的系统；
//   - name 是 os_type + " " + version 的派生值，不落库（派生视图不做第二份真相）。
func BuildDeployOptions(versions, systems []map[string]any) map[string]any {
	activeSystems := map[int64]bool{}
	sysOut := make([]map[string]any, 0, len(systems))
	for _, row := range systems {
		if !boolOf(row["is_active"]) {
			continue
		}
		id := intOf(row["id"])
		activeSystems[id] = true
		sysOut = append(sysOut, map[string]any{
			"id": id, "name": strOf(row["os_type"]) + " " + strOf(row["version"]),
			"os_type": strOf(row["os_type"]), "version": strOf(row["version"]),
			"notes_url": strOf(row["notes_url"]),
		})
	}

	verOut := make([]map[string]any, 0, len(versions))
	for _, row := range versions {
		if !boolOf(row["is_active"]) {
			continue
		}
		ids := make([]int64, 0)
		for _, id := range int64SliceOf(row["supported_system_ids"]) {
			if activeSystems[id] {
				ids = append(ids, id)
			}
		}
		verOut = append(verOut, map[string]any{
			"id": intOf(row["id"]), "kubernetes_version": strOf(row["kubernetes_version"]),
			"kubeasz_version": strOf(row["kubeasz_version"]), "supported_system_ids": ids,
		})
	}
	return map[string]any{"versions": verOut, "systems": sysOut}
}

// ---------- 版本映射 CRUD ----------

const versionSelect = `SELECT v.id, v.kubernetes_version, v.kubeasz_version, v.is_active,
 v.sort_order, v.remark, v.created_at, v.updated_at, COALESCE(json_agg(json_build_object(
 'id', o.id, 'name', o.os_type || ' ' || o.version, 'os_type', o.os_type,
 'version', o.version, 'notes_url', o.notes_url, 'is_active', o.is_active,
 'os_refs', NULL) ) FILTER (WHERE o.id IS NOT NULL), '[]') AS supported_systems,
 COALESCE(array_agg(vo.os_id) FILTER (WHERE vo.os_id IS NOT NULL), '{}') AS supported_system_ids
 FROM biz_k8s_version_mapping v
 LEFT JOIN biz_k8s_version_supported_os vo ON vo.version_id = v.id
 LEFT JOIN biz_k8s_supported_os o ON o.id = vo.os_id`

// VersionList 分页查询版本对应关系；keyword 同时匹配 Kubernetes 版本、kubeasz 版本与备注。
func VersionList(page, size int, keyword string) (*service.Page, error) {
	return versionListWith(ops, page, size, keyword)
}

func versionListWith(o storeOps, page, size int, keyword string) (*service.Page, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 10
	}
	where := ""
	args := []any{}
	if kw := strings.TrimSpace(keyword); kw != "" {
		where = ` WHERE (v.kubernetes_version ILIKE $1 OR v.kubeasz_version ILIKE $1 OR COALESCE(v.remark, '') ILIKE $1)`
		args = append(args, "%"+kw+"%")
	}
	total, err := o.Count("SELECT COUNT(*) FROM biz_k8s_version_mapping v"+where, args...)
	if err != nil {
		return nil, err
	}
	sql := versionSelect + where + fmt.Sprintf(" GROUP BY v.id ORDER BY v.sort_order, v.id LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	rows, err := o.List(sql, append(append([]any{}, args...), size, (page-1)*size)...)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		normalizeVersionRow(row)
	}
	return &service.Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

func VersionGet(id int64) (map[string]any, error) {
	rows, err := ops.List(versionSelect+" WHERE v.id = $1 GROUP BY v.id", id)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errcode.Fail(errcode.ErrK8sNotFound, "该版本映射不存在。")
	}
	return normalizeVersionRow(rows[0]), nil
}

func saveVersionSystems(versionID int64, ids []any) error {
	if _, err := ops.Exec("DELETE FROM biz_k8s_version_supported_os WHERE version_id = $1", versionID); err != nil {
		return err
	}
	for _, raw := range ids {
		id := intOf(raw)
		if id == 0 {
			continue
		}
		if _, err := ops.Exec(`INSERT INTO biz_k8s_version_supported_os (version_id, os_id)
			SELECT $1, id FROM biz_k8s_supported_os WHERE id = $2 ON CONFLICT DO NOTHING`, versionID, id); err != nil {
			return err
		}
	}
	return nil
}

func VersionCreate(data map[string]any, _ service.UserInfo) (int64, error) {
	ver := strOf(data["kubernetes_version"])
	kubeasz := strOf(data["kubeasz_version"])
	if be := ValidateVersion(ver, kubeasz); be != nil {
		return 0, be
	}
	dup, err := ops.One("SELECT id FROM biz_k8s_version_mapping WHERE kubernetes_version = $1", ver)
	if err != nil {
		return 0, err
	}
	if dup != nil {
		return 0, errcode.Fail(errcode.ErrK8sDuplicate, "该 Kubernetes 版本已存在，请勿重复添加。")
	}
	row, err := ops.One(`INSERT INTO biz_k8s_version_mapping
		(kubernetes_version, kubeasz_version, is_active, sort_order, remark)
		VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		ver, kubeasz, boolOf(data["is_active"]), intOf(data["sort_order"]), strOf(data["remark"]))
	if err != nil {
		return 0, err
	}
	id := intOf(row["id"])
	if ids, ok := data["supported_system_ids"].([]any); ok {
		if err := saveVersionSystems(id, ids); err != nil {
			return 0, err
		}
	}
	return id, nil
}

func VersionUpdate(id int64, data map[string]any, _ service.UserInfo) error {
	old, err := VersionGet(id)
	if err != nil {
		return err
	}
	ver := strOf(data["kubernetes_version"])
	if ver == "" {
		ver = strOf(old["kubernetes_version"])
	}
	kubeasz := strOf(data["kubeasz_version"])
	if kubeasz == "" {
		kubeasz = strOf(old["kubeasz_version"])
	}
	if be := ValidateVersion(ver, kubeasz); be != nil {
		return be
	}
	dup, err := ops.One("SELECT id FROM biz_k8s_version_mapping WHERE kubernetes_version = $1 AND id <> $2", ver, id)
	if err != nil {
		return err
	}
	if dup != nil {
		return errcode.Fail(errcode.ErrK8sDuplicate, "该 Kubernetes 版本已存在，请勿重复添加。")
	}
	if _, err := ops.Exec(`UPDATE biz_k8s_version_mapping SET kubernetes_version=$1, kubeasz_version=$2,
		is_active=$3, sort_order=$4, remark=$5, updated_at=to_char(now(),'YYYY-MM-DD HH24:MI:SS') WHERE id=$6`,
		ver, kubeasz, boolOf(data["is_active"]), intOf(data["sort_order"]), strOf(data["remark"]), id); err != nil {
		return err
	}
	if ids, ok := data["supported_system_ids"].([]any); ok {
		return saveVersionSystems(id, ids)
	}
	return nil
}

func VersionDelete(id int64, _ service.UserInfo) error {
	n, err := ops.Exec("DELETE FROM biz_k8s_version_mapping WHERE id = $1", id)
	if err != nil {
		return err
	}
	if n == 0 {
		return errcode.Fail(errcode.ErrK8sNotFound, "该版本映射不存在。")
	}
	return nil
}

// ---------- 操作系统 CRUD ----------

const osSelect = `SELECT id, os_type, version, notes_url, is_active, sort_order, remark,
 created_at, updated_at, os_type || ' ' || version AS name FROM biz_k8s_supported_os`

// OSList 分页查询支持的操作系统；keyword 同时匹配类型、版本与备注。
func OSList(page, size int, keyword string) (*service.Page, error) {
	return osListWith(ops, page, size, keyword)
}

func osListWith(o storeOps, page, size int, keyword string) (*service.Page, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 10
	}
	where := ""
	args := []any{}
	if kw := strings.TrimSpace(keyword); kw != "" {
		where = ` WHERE (os_type ILIKE $1 OR version ILIKE $1 OR COALESCE(remark, '') ILIKE $1)`
		args = append(args, "%"+kw+"%")
	}
	total, err := o.Count("SELECT COUNT(*) FROM biz_k8s_supported_os"+where, args...)
	if err != nil {
		return nil, err
	}
	sql := osSelect + where + fmt.Sprintf(" ORDER BY sort_order, id LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	rows, err := o.List(sql, append(append([]any{}, args...), size, (page-1)*size)...)
	if err != nil {
		return nil, err
	}
	return &service.Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

func OSGet(id int64) (map[string]any, error) {
	row, err := ops.One(osSelect+" WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errcode.Fail(errcode.ErrK8sNotFound, "该操作系统不存在。")
	}
	return row, nil
}

func OSCreate(data map[string]any, _ service.UserInfo) (int64, error) {
	osType, ver := strOf(data["os_type"]), strOf(data["version"])
	if be := ValidateOS(osType, ver); be != nil {
		return 0, be
	}
	dup, err := ops.One("SELECT id FROM biz_k8s_supported_os WHERE os_type = $1 AND version = $2", osType, ver)
	if err != nil {
		return 0, err
	}
	if dup != nil {
		return 0, errcode.Fail(errcode.ErrK8sDuplicate, "该操作系统类型下的版本已存在，请勿重复添加。")
	}
	row, err := ops.One(`INSERT INTO biz_k8s_supported_os
		(os_type, version, notes_url, is_active, sort_order, remark)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		osType, ver, strOf(data["notes_url"]), boolOf(data["is_active"]), intOf(data["sort_order"]), strOf(data["remark"]))
	if err != nil {
		return 0, err
	}
	return intOf(row["id"]), nil
}

func OSUpdate(id int64, data map[string]any, _ service.UserInfo) error {
	old, err := OSGet(id)
	if err != nil {
		return err
	}
	osType, ver := strOf(data["os_type"]), strOf(data["version"])
	if osType == "" {
		osType = strOf(old["os_type"])
	}
	if ver == "" {
		ver = strOf(old["version"])
	}
	if be := ValidateOS(osType, ver); be != nil {
		return be
	}
	dup, err := ops.One("SELECT id FROM biz_k8s_supported_os WHERE os_type = $1 AND version = $2 AND id <> $3", osType, ver, id)
	if err != nil {
		return err
	}
	if dup != nil {
		return errcode.Fail(errcode.ErrK8sDuplicate, "该操作系统类型下的版本已存在，请勿重复添加。")
	}
	n, err := ops.Exec(`UPDATE biz_k8s_supported_os SET os_type=$1, version=$2, notes_url=$3,
		is_active=$4, sort_order=$5, remark=$6, updated_at=to_char(now(),'YYYY-MM-DD HH24:MI:SS') WHERE id=$7`,
		osType, ver, strOf(data["notes_url"]), boolOf(data["is_active"]), intOf(data["sort_order"]), strOf(data["remark"]), id)
	if err != nil {
		return err
	}
	if n == 0 {
		return errcode.Fail(errcode.ErrK8sNotFound, "该操作系统不存在。")
	}
	return nil
}

func OSDelete(id int64, _ service.UserInfo) error {
	n, err := ops.Exec("DELETE FROM biz_k8s_supported_os WHERE id = $1", id)
	if err != nil {
		return err
	}
	if n == 0 {
		return errcode.Fail(errcode.ErrK8sNotFound, "该操作系统不存在。")
	}
	return nil
}

// DeployOptions 对应手写 APIView k8s/deploy-options/，只读且仅需部署页权限（在路由层挂）。
func DeployOptions() (map[string]any, error) {
	versions, err := ops.List(versionSelect + " GROUP BY v.id ORDER BY v.sort_order, v.id")
	if err != nil {
		return nil, err
	}
	systems, err := ops.List(osSelect + " ORDER BY sort_order, id")
	if err != nil {
		return nil, err
	}
	return BuildDeployOptions(versions, systems), nil
}
