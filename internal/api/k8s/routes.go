// Package k8s —— /api/v1 路由注册。A 层底座 /api 保持不动，两族并存（D-01/A 层回归硬约束）。
//
// 权限：读接口登录即可（数据范围在 service 层收敛），写接口要求 system:k8s:manage（D-03 两码模型）。
package k8s

import (
	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/middleware"
)

// Register 把 K8s 域接口挂到 /api/v1 组。
func Register(v1 *gin.RouterGroup) {
	authed := v1.Group("", middleware.LoginRequired())
	write := v1.Group("", middleware.LoginRequired(), middleware.OperationAudit())

	manage := func(h gin.HandlerFunc) []gin.HandlerFunc {
		return []gin.HandlerFunc{middleware.RequirePermission("system:k8s:manage"), h}
	}

	// ---- IF-BAS 版本基线（B 层 k8s_config）----
	authed.GET("/version-baselines", VersionList)
	authed.GET("/version-baselines/:id", VersionGet)
	write.POST("/version-baselines", manage(VersionCreate)...)
	write.PUT("/version-baselines/:id", manage(VersionUpdate)...)
	write.DELETE("/version-baselines/:id", manage(VersionDelete)...)

	// ---- IF-OS 操作系统（B 层 k8s_config）----
	authed.GET("/os-systems", OSList)
	authed.GET("/os-systems/:id", OSGet)
	write.POST("/os-systems", manage(OSCreate)...)
	write.PUT("/os-systems/:id", manage(OSUpdate)...)
	write.DELETE("/os-systems/:id", manage(OSDelete)...)

	// ---- 部署向导选项：只需登录（参照侧仅需部署页权限，两码模型下不额外加码）----
	authed.GET("/deploy-options", DeployOptions)
}
