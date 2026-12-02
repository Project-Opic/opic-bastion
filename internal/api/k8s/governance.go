// Package k8s —— 治理域 HTTP 层：大盘 / 统计 / 水位 / 授权 / 审计 / Helm。
package k8s

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/api/common"
	svc "gitcode.com/opic-ontology/opic-techbase/internal/service/k8s"
)

func auditQueryOf(c *gin.Context) svc.OperationAuditQuery {
	page, size := common.PageOf(c)
	id, _ := strconv.ParseInt(strings.TrimSpace(c.Query("cluster")), 10, 64)
	return svc.OperationAuditQuery{
		Page: page, Size: size, ClusterID: id,
		Action: strings.TrimSpace(c.Query("action")), Q: strings.TrimSpace(c.Query("q")),
	}
}

// Dashboard GET /api/v1/k8s/dashboard
func Dashboard(c *gin.Context) {
	out, err := svc.Dashboard(clusterIDOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

// Statistics GET /api/v1/k8s/statistics
func Statistics(c *gin.Context) {
	out, err := svc.Statistics(clusterIDOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

// ClusterHostUsage GET /api/v1/k8s/host-usage
func ClusterHostUsage(c *gin.Context) {
	out, err := svc.ClusterHostUsage(clusterIDOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

// NamespacePolicyList GET /api/v1/k8s/namespace-policies
func NamespacePolicyList(c *gin.Context) {
	page, size := common.PageOf(c)
	clusterID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("cluster")), 10, 64)
	out, err := svc.NamespacePolicyList(page, size, clusterID,
		strings.TrimSpace(c.Query("namespace")), strings.TrimSpace(c.Query("q")))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

func policyBodyOf(c *gin.Context) svc.NamespacePolicyBody {
	data := common.BindJSON(c)
	body := svc.NamespacePolicyBody{
		Name: strings.TrimSpace(stringOf(data["name"])),
		Namespace: strings.TrimSpace(stringOf(data["namespace"])),
		Scope: strings.TrimSpace(stringOf(data["scope"])),
		ResourceTypes: stringsOf(data["resource_types"]),
		ActionScope: strings.TrimSpace(stringOf(data["action_scope"])),
		Users: stringsOf(data["users"]), Permissions: stringsOf(data["permissions"]),
		Role: strings.TrimSpace(stringOf(data["role"])),
		ValidFrom: strings.TrimSpace(stringOf(data["valid_from"])),
		ValidUntil: strings.TrimSpace(stringOf(data["valid_until"])),
		Status: strings.TrimSpace(stringOf(data["status"])),
		Remark: strings.TrimSpace(stringOf(data["remark"])),
	}
	body.DepartmentID = int64Of(data["department_id"])
	body.ClusterID = int64Of(data["cluster_id"])
	if body.ClusterID == 0 {
		body.ClusterID = int64Of(data["cluster"])
	}
	return body
}

func NamespacePolicyCreate(c *gin.Context) {
	out, err := svc.NamespacePolicyUpsert(0, policyBodyOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

func NamespacePolicyUpdate(c *gin.Context) {
	id := common.PathID(c, "id")
	out, err := svc.NamespacePolicyUpsert(id, policyBodyOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

func NamespacePolicyDelete(c *gin.Context) {
	if err := svc.NamespacePolicyDelete(common.PathID(c, "id")); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, nil, "")
}

func NamespacePolicyScope(c *gin.Context) {
	out, err := svc.NamespaceScope(clusterIDOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

// OperationAudits GET /api/v1/k8s/audits/operations
func OperationAudits(c *gin.Context) {
	out, err := svc.OperationAudits(auditQueryOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

// SecretAccessAudits GET /api/v1/k8s/audits/secrets
func SecretAccessAudits(c *gin.Context) {
	out, err := svc.SecretAccessAudits(auditQueryOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

// HelmReleases GET /api/v1/k8s/platform/helm/releases
func HelmReleases(c *gin.Context) {
	out, err := svc.HelmReleases(clusterIDOf(c),
		strings.TrimSpace(c.Query("namespace")), strings.TrimSpace(c.Query("q")))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

// HelmAction POST /api/v1/k8s/platform/helm/releases/:action
func HelmAction(c *gin.Context) {
	data := common.BindJSON(c)
	clusterID := clusterIDOf(c)
	if id := int64Of(data["cluster"]); id > 0 {
		clusterID = id
	}
	out, err := svc.HelmAction(clusterID, strings.ToLower(strings.TrimSpace(c.Param("action"))),
		strings.TrimSpace(stringOf(data["namespace"])), strings.TrimSpace(stringOf(data["name"])), data)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

// SnapshotRefresh POST /api/v1/k8s/resource-snapshots/refresh
func SnapshotRefresh(c *gin.Context) {
	clusterID := int64Of(common.BindJSON(c)["cluster"])
	if clusterID == 0 {
		clusterID = clusterIDOf(c)
	}
	out, err := svc.RefreshSnapshot(clusterID)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}
