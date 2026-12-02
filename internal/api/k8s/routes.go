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

	// ---- IF-CL 集群档案（B 层 k8s_cluster）----
	// 静态路径先注册，避免与 /clusters/:id 同级冲突。
	authed.GET("/k8s/clusters/summary", ClusterSummary)
	authed.GET("/k8s/clusters/certificates", ClusterCertificates)
	authed.GET("/k8s/clusters", ClusterList)
	authed.GET("/k8s/clusters/:id", ClusterGet)
	write.POST("/k8s/clusters", manage(ClusterCreate)...)
	write.PUT("/k8s/clusters/:id", manage(ClusterUpdate)...)
	write.DELETE("/k8s/clusters/:id", manage(ClusterDelete)...)
	authed.GET("/k8s/cluster-health-checks", HealthCheckList)

	// 连接类动作：参照侧 reveal 有精细动作码，两码模型下统一用 manage（C004 已登记）。
	write.POST("/k8s/clusters/:id/reveal-kubeconfig", manage(RevealKubeconfig)...)
	write.POST("/k8s/clusters/:id/test", manage(ClusterTest)...)
	write.POST("/k8s/clusters/:id/sync", manage(ClusterSync)...)
	write.POST("/k8s/clusters/:id/disable", manage(ClusterDisable)...)
	write.POST("/k8s/clusters/:id/enable", manage(ClusterEnable)...)

	// ---- 部署向导选项：只需登录（参照侧仅需部署页权限，两码模型下不额外加码）----
	authed.GET("/deploy-options", DeployOptions)

	// ---- IF-MACHINE 机器台账（B 层 k8s_machine）----
	// 路径逐字沿用上游 DRF 路由 machines/servers，按语义对等（04-k8s-parity.md 第 1 项）。
	// 静态路径（summary/usage/assign/unassign）先注册，避免与 /machines/servers/:id 冲突。
	authed.GET("/machines/servers/summary", MachineSummary)
	authed.GET("/machines/servers/usage", MachineUsage)
	authed.GET("/machines/servers", MachineList)
	authed.GET("/machines/servers/:id", MachineGet)
	write.POST("/machines/servers", manage(MachineCreate)...)
	write.PUT("/machines/servers/:id", manage(MachineUpdate)...)
	write.DELETE("/machines/servers/:id", manage(MachineDelete)...)
	write.POST("/machines/servers/:id/test", manage(MachineTest)...)
	write.POST("/machines/servers/assign", manage(MachineAssign)...)
	write.POST("/machines/servers/unassign", manage(MachineUnassign)...)

	// ---- IF-RES 资源浏览 / 动作（B 层 k8s_resource）----
	// 静态路径必须在 /k8s/resources/:resource 之前注册，避免被参数路由吞掉。
	authed.GET("/k8s/resources/namespace-options", NamespaceOptions)
	authed.GET("/k8s/resources/:resource/item", ResourceItemGet)
	authed.GET("/k8s/resources/:resource", ResourceList)
	write.PUT("/k8s/resources/:resource/item", manage(ResourceItemPatch)...)
	write.DELETE("/k8s/resources/:resource/item", manage(ResourceItemDelete)...)
	write.POST("/k8s/resources/:resource", manage(ResourceCreate)...)
	write.POST("/k8s/actions/:action", manage(ResourceAction)...)
	authed.GET("/k8s/logs/pods", PodLogs)
	authed.GET("/k8s/pods/exec/preflight", PodExecPreflight)
	// PodExec 走 RegisterTerminalRoutes 注册（需要 WSQueryToken 支持浏览器 WebSocket）。

	// ---- IF-GOV 治理域（B 层 k8s_resource / k8s_observability / k8s_audit / k8s_platform）----
	authed.GET("/k8s/dashboard", Dashboard)
	authed.GET("/k8s/statistics", Statistics)
	authed.GET("/k8s/host-usage", ClusterHostUsage)
	authed.GET("/k8s/namespace-policies/scope", NamespacePolicyScope)
	authed.GET("/k8s/namespace-policies", NamespacePolicyList)
	authed.GET("/k8s/namespace-policies/:id", NamespacePolicyList)
	write.POST("/k8s/namespace-policies", manage(NamespacePolicyCreate)...)
	write.PUT("/k8s/namespace-policies/:id", manage(NamespacePolicyUpdate)...)
	write.DELETE("/k8s/namespace-policies/:id", manage(NamespacePolicyDelete)...)
	authed.GET("/k8s/audits/operations", OperationAudits)
	authed.GET("/k8s/audits/secrets", SecretAccessAudits)
	authed.GET("/k8s/platform/helm/releases", HelmReleases)
	write.POST("/k8s/platform/helm/releases/:action", manage(HelmAction)...)
	write.POST("/k8s/resource-snapshots/refresh", manage(SnapshotRefresh)...)

	// ---- IF-DEP 部署任务（B 层 k8s_deployment）----
	authed.GET("/k8s/deployments/options", DeploymentOptions)
	authed.GET("/k8s/deployments", DeploymentList)
	authed.GET("/k8s/deployments/:id", DeploymentGet)
	authed.GET("/k8s/deployments/:id/events", DeploymentEvents)
	authed.GET("/k8s/deployments/:id/logs", DeploymentLogs)
	write.POST("/k8s/deployments", manage(DeploymentCreate)...)
	write.POST("/k8s/deployments/:id/start", manage(DeploymentStart)...)
	write.POST("/k8s/deployments/:id/cancel", manage(DeploymentCancel)...)
	write.POST("/k8s/deployments/:id/retry", manage(DeploymentRetry)...)
	write.POST("/k8s/deployments/:id/dry-run", manage(DeploymentDryRun)...)
	write.DELETE("/k8s/deployments/:id", manage(DeploymentDelete)...)
	write.POST("/k8s/deployments/batch-delete", manage(DeploymentBatchDelete)...)
}
