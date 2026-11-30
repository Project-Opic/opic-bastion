// Package service —— 租户与租户套餐(gopherforge 系统管理:租户/租户套餐)。
//
// 口径:
//   - 套餐 = 权限范围(permission_codes)+ 用户上限 + 存储配额;空权限码表示不限;
//   - 租户绑定套餐后,有效用户上限 = min(租户 max_users, 套餐 user_limit)(0 视为不限);
//   - 用户归属租户(sys_user.tenant_id),删除租户前必须无用户;默认租户不可删除。
package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

// ---------- 租户套餐 ----------

// TenantPackageList 套餐列表(含在用租户数)。
func TenantPackageList() ([]map[string]any, error) {
	return qList(`SELECT p.id, p.code, p.name, p.plan, p.user_limit, p.storage_quota_mb, p.price_monthly,
		p.permission_codes, p.status, p.remark, p.created_at,
		(SELECT COUNT(*) FROM sys_tenant t WHERE t.package_id = p.id) AS tenant_count
		FROM sys_tenant_package p ORDER BY p.price_monthly, p.id`)
}

// TenantPackageGet 单个套餐(不存在返回 nil)。
func TenantPackageGet(id int64) (map[string]any, error) {
	return qOne(`SELECT id, code, name, plan, user_limit, storage_quota_mb, price_monthly, permission_codes, status
		FROM sys_tenant_package WHERE id = ?`, id)
}

// TenantPackageSave 新建/更新套餐。
func TenantPackageSave(id int64, code, name, plan string, userLimit, storageMB int, price float64,
	permissionCodes, remark string, status int) (int64, error) {
	code = strings.TrimSpace(code)
	name = strings.TrimSpace(name)
	if code == "" || name == "" {
		return 0, Fail(errcode.ErrParam, "套餐编码与名称必填")
	}
	switch plan {
	case "free", "pro", "enterprise":
	default:
		return 0, Fail(errcode.ErrParam, "计费方案仅支持 free/pro/enterprise")
	}
	if userLimit < 0 || storageMB < 0 {
		return 0, Fail(errcode.ErrParam, "用户上限与存储配额不能为负")
	}
	if price < 0 {
		return 0, Fail(errcode.ErrParam, "价格不能为负")
	}
	dup, err := qOne(`SELECT id FROM sys_tenant_package WHERE code = ? AND id <> ?`, code, id)
	if err != nil {
		return 0, err
	}
	if dup != nil {
		return 0, Fail(errcode.ErrParam, "套餐编码已存在")
	}
	if id == 0 {
		return qExec(`INSERT INTO sys_tenant_package (code, name, plan, user_limit, storage_quota_mb, price_monthly,
			permission_codes, remark, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			code, name, plan, userLimit, storageMB, price, permissionCodes, remark, status)
	}
	return qExec(`UPDATE sys_tenant_package SET code = ?, name = ?, plan = ?, user_limit = ?, storage_quota_mb = ?,
		price_monthly = ?, permission_codes = ?, remark = ?, status = ?,
		updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`,
		code, name, plan, userLimit, storageMB, price, permissionCodes, remark, status, id)
}

// TenantPackageDelete 删除套餐(有租户在用时拒绝)。
func TenantPackageDelete(id int64) (int64, error) {
	n, err := qCount(`SELECT COUNT(*) FROM sys_tenant WHERE package_id = ?`, id)
	if err != nil {
		return 0, err
	}
	if n > 0 {
		return 0, Fail(errcode.ErrParam, "仍有 %d 个租户在用该套餐,无法删除", n)
	}
	return qExec(`DELETE FROM sys_tenant_package WHERE id = ?`, id)
}

// ---------- 租户 ----------

// TenantList 租户分页(keyword 匹配编码/名称/联系人;含套餐名与用户数)。
func TenantList(page, size int, keyword string) (*Page, error) {
	page, size = adminPage(page, size)
	cond, args := "1=1", []any{}
	if k := strings.TrimSpace(keyword); k != "" {
		cond += " AND (t.code ILIKE ? OR t.name ILIKE ? OR t.contact ILIKE ?)"
		args = append(args, "%"+k+"%", "%"+k+"%", "%"+k+"%")
	}
	total, err := qCount(`SELECT COUNT(*) FROM sys_tenant t WHERE `+cond, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT t.id, t.code, t.name, t.plan, t.max_users, t.package_id,
		t.contact, t.phone, t.email, t.expire_at, t.status, t.remark, t.created_at,
		p.name AS package_name, p.user_limit AS package_user_limit,
		(SELECT COUNT(*) FROM sys_user u WHERE u.tenant_id = t.id) AS user_count
		FROM sys_tenant t LEFT JOIN sys_tenant_package p ON p.id = t.package_id
		WHERE %s ORDER BY t.id LIMIT %d OFFSET %d`, cond, size, (page-1)*size), args...)
	if err != nil {
		return nil, err
	}
	// 有效上限 = min(租户上限, 套餐上限),0 视为不限
	for _, r := range rows {
		maxUsers, pkgLimit := Int(r["max_users"]), Int(r["package_user_limit"])
		r["effective_user_limit"] = effectiveLimit(maxUsers, pkgLimit)
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// effectiveLimit 取两个上限中的有效值(0=不限;两者都有值时取较小)。
func effectiveLimit(a, b int64) int64 {
	if a <= 0 {
		return b
	}
	if b <= 0 {
		return a
	}
	if a < b {
		return a
	}
	return b
}

// TenantSave 新建/更新租户。
func TenantSave(id int64, code, name, plan string, maxUsers int, packageID int64,
	contact, phone, email, expireAt, remark string, status int) (int64, error) {
	code = strings.TrimSpace(code)
	name = strings.TrimSpace(name)
	if code == "" || name == "" {
		return 0, Fail(errcode.ErrParam, "租户编码与名称必填")
	}
	switch plan {
	case "free", "pro", "enterprise":
	default:
		return 0, Fail(errcode.ErrParam, "计费方案仅支持 free/pro/enterprise")
	}
	if maxUsers < 0 {
		return 0, Fail(errcode.ErrParam, "用户上限不能为负")
	}
	if expireAt != "" {
		if _, err := time.Parse("2006-01-02", expireAt); err != nil {
			return 0, Fail(errcode.ErrParam, "到期日格式应为 YYYY-MM-DD")
		}
	}
	if packageID > 0 {
		pkg, err := TenantPackageGet(packageID)
		if err != nil {
			return 0, err
		}
		if pkg == nil {
			return 0, Fail(errcode.ErrParam, "套餐不存在")
		}
		// 停用套餐仅用于历史保留,不可再绑定(否则"停用"失去意义)
		if Int(pkg["status"]) != 1 {
			return 0, Fail(errcode.ErrParam, "套餐「%s」已停用,不可绑定", Str(pkg["name"]))
		}
	}
	dup, err := qOne(`SELECT id FROM sys_tenant WHERE code = ? AND id <> ?`, code, id)
	if err != nil {
		return 0, err
	}
	if dup != nil {
		return 0, Fail(errcode.ErrParam, "租户编码已存在")
	}
	if id == 0 {
		return qExec(`INSERT INTO sys_tenant (code, name, plan, max_users, package_id, contact, phone, email,
			expire_at, remark, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			code, name, plan, maxUsers, nullIfZero(packageID), contact, phone, email, expireAt, remark, status)
	}
	return qExec(`UPDATE sys_tenant SET code = ?, name = ?, plan = ?, max_users = ?, package_id = ?, contact = ?,
		phone = ?, email = ?, expire_at = ?, remark = ?, status = ?,
		updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`,
		code, name, plan, maxUsers, nullIfZero(packageID), contact, phone, email, expireAt, remark, status, id)
}

func nullIfZero(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}

// TenantDelete 删除租户(默认租户与仍有用户的租户不可删除)。
func TenantDelete(id int64) (int64, error) {
	row, err := qOne(`SELECT code FROM sys_tenant WHERE id = ?`, id)
	if err != nil {
		return 0, err
	}
	if row == nil {
		return 0, Fail(errcode.ErrNotFound, "租户不存在")
	}
	if Str(row["code"]) == "default" {
		return 0, Fail(errcode.ErrParam, "默认租户不可删除")
	}
	n, err := qCount(`SELECT COUNT(*) FROM sys_user WHERE tenant_id = ?`, id)
	if err != nil {
		return 0, err
	}
	if n > 0 {
		return 0, Fail(errcode.ErrParam, "租户下仍有 %d 个用户,请先迁移或解绑", n)
	}
	return qExec(`DELETE FROM sys_tenant WHERE id = ?`, id)
}

// TenantUsers 租户下用户分页。
func TenantUsers(tenantID int64, page, size int) (*Page, error) {
	page, size = adminPage(page, size)
	if row, err := qOne(`SELECT id FROM sys_tenant WHERE id = ?`, tenantID); err != nil {
		return nil, err
	} else if row == nil {
		return nil, Fail(errcode.ErrNotFound, "租户不存在")
	}
	total, err := qCount(`SELECT COUNT(*) FROM sys_user WHERE tenant_id = ?`, tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT id, username, real_name, email, phone, status, created_at
		FROM sys_user WHERE tenant_id = ? ORDER BY id LIMIT %d OFFSET %d`, size, (page-1)*size), tenantID)
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// TenantBindUsers 批量把用户绑定到租户。
// 在事务内对租户行加锁后再校验上限并写库,避免并发迁入把用户数顶穿上限;
// 上限不足时整批拒绝,不做部分迁移。
func TenantBindUsers(tenantID int64, usernames []string) (map[string]any, error) {
	// 归一化 + 去重(事务外做,避免长事务)
	seen := map[string]bool{}
	var names []string
	for _, name := range usernames {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	var result map[string]any
	err := tx(func(txdb *gorm.DB) error {
		tenant, err := txOne(txdb, `SELECT t.id, t.code, t.max_users, p.user_limit AS package_user_limit
			FROM sys_tenant t LEFT JOIN sys_tenant_package p ON p.id = t.package_id
			WHERE t.id = ? FOR UPDATE OF t`, tenantID)
		if err != nil {
			return err
		}
		if tenant == nil {
			return Fail(errcode.ErrNotFound, "租户不存在")
		}
		limit := effectiveLimit(Int(tenant["max_users"]), Int(tenant["package_user_limit"]))
		current, err := txCount(txdb, `SELECT COUNT(*) FROM sys_user WHERE tenant_id = ?`, tenantID)
		if err != nil {
			return err
		}
		var targetIDs []any
		var skipped int64
		for _, name := range names {
			u, err := txOne(txdb, `SELECT id, tenant_id FROM sys_user WHERE username = ?`, name)
			if err != nil {
				return err
			}
			if u == nil || Int(u["tenant_id"]) == tenantID {
				skipped++
				continue
			}
			targetIDs = append(targetIDs, Int(u["id"]))
		}
		if limit > 0 && current+int64(len(targetIDs)) > limit {
			result = map[string]any{"bound": 0, "skipped": skipped, "limit": limit, "reached": true}
			return Fail(errcode.ErrState, "租户用户数将超过上限(%d):当前 %d,本次需迁入 %d", limit, current, len(targetIDs))
		}
		var bound int64
		for _, uid := range targetIDs {
			n, err := txExec(txdb, `UPDATE sys_user SET tenant_id = ?,
				updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`, tenantID, uid)
			if err != nil {
				return err
			}
			bound += n
		}
		result = map[string]any{"bound": bound, "skipped": skipped, "limit": limit}
		return nil
	})
	if err != nil {
		if result == nil {
			result = map[string]any{"bound": 0, "skipped": 0}
		}
		return result, err
	}
	return result, nil
}

// TenantUnbindUser 把用户移出租户(回到平台侧,tenant_id = NULL)。
func TenantUnbindUser(tenantID, userID int64) (int64, error) {
	return qExec(`UPDATE sys_user SET tenant_id = NULL,
		updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ? AND tenant_id = ?`, userID, tenantID)
}

// TenantStats 租户概览(总数/在用套餐/用户分布/即将到期)。
func TenantStats() (map[string]any, error) {
	overview, err := qOne(`SELECT COUNT(*) AS total,
		COALESCE(SUM(CASE WHEN status = 1 THEN 1 ELSE 0 END), 0) AS enabled,
		COALESCE(SUM(CASE WHEN package_id IS NULL THEN 1 ELSE 0 END), 0) AS without_package
		FROM sys_tenant`)
	if err != nil {
		return nil, err
	}
	byPlan, err := qList(`SELECT COALESCE(plan, 'free') AS plan, COUNT(*) AS n FROM sys_tenant GROUP BY 1 ORDER BY n DESC`)
	if err != nil {
		return nil, err
	}
	users, err := qOne(`SELECT COUNT(*) AS total,
		COALESCE(SUM(CASE WHEN tenant_id IS NULL THEN 1 ELSE 0 END), 0) AS unbound
		FROM sys_user`)
	if err != nil {
		return nil, err
	}
	expiring, err := qList(`SELECT id, name, expire_at FROM sys_tenant
		WHERE expire_at IS NOT NULL AND expire_at <> ''
		  AND expire_at <= to_char(now() + interval '30 days', 'YYYY-MM-DD')
		ORDER BY expire_at LIMIT 10`)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"overview": overview, "by_plan": byPlan, "users": users, "expiring": expiring,
	}, nil
}

// TenantPackageOptions 套餐下拉选项(仅启用)。
func TenantPackageOptions() ([]map[string]any, error) {
	return qList(`SELECT id, code, name, plan, user_limit, storage_quota_mb, price_monthly
		FROM sys_tenant_package WHERE status = 1 ORDER BY price_monthly, id`)
}

// TenantPlanLabel 计费方案中文名(报表/导出用)。
func TenantPlanLabel(plan string) string {
	switch plan {
	case "free":
		return "基础版"
	case "pro":
		return "专业版"
	case "enterprise":
		return "旗舰版"
	}
	return plan
}

// ParseIntDefault 字符串转 int(空/非法取默认值)。
func ParseIntDefault(v string, def int) int {
	if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
		return n
	}
	return def
}
