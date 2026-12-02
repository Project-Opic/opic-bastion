// Package k8s —— K8s 域 HTTP 层：只做解析、鉴权与响应装配，不碰 SQL 与 SDK。
package k8s

import (
	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/api/common"
	svc "gitcode.com/opic-ontology/opic-techbase/internal/service/k8s"
)

// VersionList GET /api/v1/version-baselines
func VersionList(c *gin.Context) {
	page, size := common.PageOf(c)
	rows, err := svc.VersionList(page, size, c.Query("q"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, rows, "")
}

// VersionGet GET /api/v1/version-baselines/:id
func VersionGet(c *gin.Context) {
	row, err := svc.VersionGet(common.PathID(c, "id"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// VersionCreate POST /api/v1/version-baselines
func VersionCreate(c *gin.Context) {
	id, err := svc.VersionCreate(common.BindJSON(c), common.UserOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, map[string]any{"id": id}, "")
}

// VersionUpdate PUT /api/v1/version-baselines/:id
func VersionUpdate(c *gin.Context) {
	err := svc.VersionUpdate(common.PathID(c, "id"), common.BindJSON(c), common.UserOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, nil, "")
}

// VersionDelete DELETE /api/v1/version-baselines/:id
func VersionDelete(c *gin.Context) {
	err := svc.VersionDelete(common.PathID(c, "id"), common.UserOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, nil, "")
}

// OSList GET /api/v1/os-systems
func OSList(c *gin.Context) {
	page, size := common.PageOf(c)
	rows, err := svc.OSList(page, size, c.Query("q"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, rows, "")
}

// OSGet GET /api/v1/os-systems/:id
func OSGet(c *gin.Context) {
	row, err := svc.OSGet(common.PathID(c, "id"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// OSCreate POST /api/v1/os-systems
func OSCreate(c *gin.Context) {
	id, err := svc.OSCreate(common.BindJSON(c), common.UserOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, map[string]any{"id": id}, "")
}

// OSUpdate PUT /api/v1/os-systems/:id
func OSUpdate(c *gin.Context) {
	err := svc.OSUpdate(common.PathID(c, "id"), common.BindJSON(c), common.UserOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, nil, "")
}

// OSDelete DELETE /api/v1/os-systems/:id
func OSDelete(c *gin.Context) {
	err := svc.OSDelete(common.PathID(c, "id"), common.UserOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, nil, "")
}

// DeployOptions GET /api/v1/deploy-options
func DeployOptions(c *gin.Context) {
	rows, err := svc.DeployOptions()
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, rows, "")
}
