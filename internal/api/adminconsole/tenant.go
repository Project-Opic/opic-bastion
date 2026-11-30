// Package adminconsole —— 租户与租户套餐端点(系统管理:租户/租户套餐)。
package adminconsole

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

// ---------- 套餐 ----------

// TenantPackageList GET /api/admin/tenant-packages
func TenantPackageList(c *gin.Context) {
	rows, err := service.TenantPackageList()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

// TenantPackageOptions GET /api/admin/tenant-package-options
func TenantPackageOptions(c *gin.Context) {
	rows, err := service.TenantPackageOptions()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

type tenantPackageBody struct {
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	Plan            string  `json:"plan"`
	UserLimit       int     `json:"user_limit"`
	StorageQuotaMB  int     `json:"storage_quota_mb"`
	PriceMonthly    float64 `json:"price_monthly"`
	PermissionCodes string  `json:"permission_codes"`
	Remark          string  `json:"remark"`
	Status          int     `json:"status"`
}

// TenantPackageSave POST/PUT /api/admin/tenant-packages
func TenantPackageSave(c *gin.Context) {
	var b tenantPackageBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.TenantPackageSave(paramID(c), b.Code, b.Name, b.Plan, b.UserLimit, b.StorageQuotaMB,
		b.PriceMonthly, b.PermissionCodes, b.Remark, b.Status)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// TenantPackageDelete DELETE /api/admin/tenant-packages/:id
func TenantPackageDelete(c *gin.Context) {
	n, err := service.TenantPackageDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// ---------- 租户 ----------

// TenantList GET /api/admin/tenants
func TenantList(c *gin.Context) {
	page, err := service.TenantList(queryInt(c, "page", 1), queryInt(c, "size", 20), c.Query("keyword"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

type tenantBody struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Plan      string `json:"plan"`
	MaxUsers  int    `json:"max_users"`
	PackageID int64  `json:"package_id"`
	Contact   string `json:"contact"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	ExpireAt  string `json:"expire_at"`
	Remark    string `json:"remark"`
	Status    int    `json:"status"`
}

// TenantSave POST/PUT /api/admin/tenants
func TenantSave(c *gin.Context) {
	var b tenantBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.TenantSave(paramID(c), b.Code, b.Name, b.Plan, b.MaxUsers, b.PackageID,
		b.Contact, b.Phone, b.Email, b.ExpireAt, b.Remark, b.Status)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// TenantDelete DELETE /api/admin/tenants/:id
func TenantDelete(c *gin.Context) {
	n, err := service.TenantDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// TenantUsers GET /api/admin/tenants/:id/users
func TenantUsers(c *gin.Context) {
	page, err := service.TenantUsers(paramID(c), queryInt(c, "page", 1), queryInt(c, "size", 20))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

type tenantBindBody struct {
	Usernames []string `json:"usernames"`
}

// TenantBindUsers POST /api/admin/tenants/:id/users
func TenantBindUsers(c *gin.Context) {
	var b tenantBindBody
	if err := c.ShouldBindJSON(&b); err != nil || len(b.Usernames) == 0 {
		c.JSON(200, errcode.Error(errcode.ErrParam, "usernames 不能为空"))
		return
	}
	res, err := service.TenantBindUsers(paramID(c), b.Usernames)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, res)
}

// TenantUnbindUser DELETE /api/admin/tenants/:id/users/:userId
func TenantUnbindUser(c *gin.Context) {
	uid, _ := strconv.ParseInt(c.Param("userId"), 10, 64)
	if uid == 0 {
		c.JSON(200, errcode.Error(errcode.ErrParam, "userId 非法"))
		return
	}
	n, err := service.TenantUnbindUser(paramID(c), uid)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// TenantStats GET /api/admin/tenant-stats
func TenantStats(c *gin.Context) {
	stats, err := service.TenantStats()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, stats)
}
