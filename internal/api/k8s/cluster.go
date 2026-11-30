// Package k8s —— 集群档案 HTTP 层：解析 / 鉴权 / 响应装配，不碰 SQL 与 K8s SDK。
package k8s

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/api/common"
	svc "gitcode.com/opic-ontology/opic-techbase/internal/service/k8s"
)

func clusterQueryOf(c *gin.Context) svc.ClusterQuery {
	page, size := common.PageOf(c)
	return svc.ClusterQuery{Page: page, Size: size, Q: strings.TrimSpace(c.Query("q")), Status: strings.TrimSpace(c.Query("status"))}
}

// ClusterList GET /api/v1/k8s/clusters
func ClusterList(c *gin.Context) {
	rows, err := svc.ClusterList(clusterQueryOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, rows, "")
}

// ClusterGet GET /api/v1/k8s/clusters/:id
func ClusterGet(c *gin.Context) {
	row, err := svc.ClusterGet(common.PathID(c, "id"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// ClusterCreate POST /api/v1/k8s/clusters
func ClusterCreate(c *gin.Context) {
	row, err := svc.ClusterCreate(common.BindJSON(c), common.UserOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// ClusterUpdate PUT /api/v1/k8s/clusters/:id
func ClusterUpdate(c *gin.Context) {
	row, err := svc.ClusterUpdate(common.PathID(c, "id"), common.BindJSON(c), common.UserOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// ClusterDelete DELETE /api/v1/k8s/clusters/:id
func ClusterDelete(c *gin.Context) {
	if err := svc.ClusterDelete(common.PathID(c, "id")); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, nil, "")
}

// ClusterSummary GET /api/v1/k8s/clusters/summary
func ClusterSummary(c *gin.Context) {
	row, err := svc.ClusterSummary(clusterQueryOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// ClusterCertificates GET /api/v1/k8s/clusters/certificates
func ClusterCertificates(c *gin.Context) {
	row, err := svc.ClusterCertificates(clusterQueryOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// RevealKubeconfig POST /api/v1/k8s/clusters/:id/reveal-kubeconfig
func RevealKubeconfig(c *gin.Context) {
	row, err := svc.RevealKubeconfig(common.PathID(c, "id"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// ClusterTest POST /api/v1/k8s/clusters/:id/test
func ClusterTest(c *gin.Context) {
	row, err := svc.TestConnection(common.PathID(c, "id"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// ClusterSync POST /api/v1/k8s/clusters/:id/sync
func ClusterSync(c *gin.Context) {
	row, err := svc.SyncCluster(common.PathID(c, "id"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// ClusterDisable POST /api/v1/k8s/clusters/:id/disable
func ClusterDisable(c *gin.Context) { setClusterStatus(c, "disabled") }

// ClusterEnable POST /api/v1/k8s/clusters/:id/enable
func ClusterEnable(c *gin.Context) { setClusterStatus(c, "configured") }

func setClusterStatus(c *gin.Context, status string) {
	row, err := svc.SetStatus(common.PathID(c, "id"), status)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// HealthCheckList GET /api/v1/k8s/cluster-health-checks
func HealthCheckList(c *gin.Context) {
	page, size := common.PageOf(c)
	clusterID, _ := strconv.ParseInt(c.Query("cluster"), 10, 64)
	rows, err := svc.HealthCheckList(clusterID, page, size)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, rows, "")
}
