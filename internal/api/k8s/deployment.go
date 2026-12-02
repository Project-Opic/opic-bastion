// Package k8s —— 部署任务 HTTP 层：向导提交、任务中心、事件与日志流。
package k8s

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/api/common"
	svc "gitcode.com/opic-ontology/opic-techbase/internal/service/k8s"
)

func DeploymentList(c *gin.Context) {
	page, size := common.PageOf(c)
	out, err := svc.DeploymentList(svc.DeploymentQuery{
		Page: page, Size: size,
		Q: strings.TrimSpace(c.Query("q")), Status: strings.TrimSpace(c.Query("status")),
		TaskType: strings.TrimSpace(c.Query("task_type")),
	})
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

func DeploymentOptions(c *gin.Context) {
	common.OKJSON(c, map[string]any{
		"task_types": svc.SortedTaskTypes(),
		"statuses": map[string]string{
			"draft": "草稿", "validating": "预检中", "queued": "排队中", "running": "执行中",
			"succeeded": "成功", "failed": "失败", "cancelled": "已取消", "rollback_required": "需要人工回滚",
		},
	}, "")
}

func DeploymentGet(c *gin.Context) {
	out, err := svc.DeploymentGet(common.PathID(c, "id"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

func DeploymentCreate(c *gin.Context) {
	out, err := svc.DeploymentCreate(common.BindJSON(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

func DeploymentStart(c *gin.Context) {
	if err := svc.DeploymentStart(common.PathID(c, "id")); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, map[string]any{"message": "任务已入队"}, "")
}

func DeploymentCancel(c *gin.Context) {
	if err := svc.DeploymentCancel(common.PathID(c, "id")); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, map[string]any{"message": "任务已取消"}, "")
}

func DeploymentRetry(c *gin.Context) {
	if err := svc.DeploymentRetry(common.PathID(c, "id")); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, map[string]any{"message": "任务已重新入队"}, "")
}

func DeploymentDelete(c *gin.Context) {
	if err := svc.DeploymentDelete(common.PathID(c, "id")); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, nil, "")
}

func DeploymentDryRun(c *gin.Context) {
	out, err := svc.DeploymentDryRun(common.PathID(c, "id"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

func DeploymentEvents(c *gin.Context) {
	out, err := svc.DeploymentGet(common.PathID(c, "id"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, map[string]any{"events": out["events"]}, "")
}

func DeploymentLogs(c *gin.Context) {
	out, err := svc.DeploymentGet(common.PathID(c, "id"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	cursor, _ := strconv.Atoi(c.DefaultQuery("cursor", "0"))
	logs := out["logs"]
	if cursor > 0 {
		if all, ok := logs.([]map[string]any); ok {
			kept := make([]map[string]any, 0)
			for _, item := range all {
				if intOfAPI(item["id"]) > int64(cursor) {
					kept = append(kept, item)
				}
			}
			logs = kept
		}
	}
	common.OKJSON(c, map[string]any{"logs": logs}, "")
}

func intOfAPI(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case float64:
		return int64(x)
	case int:
		return int64(x)
	}
	return 0
}

// DeploymentBatchDelete POST /api/v1/k8s/deployments/batch-delete
func DeploymentBatchDelete(c *gin.Context) {
	data := common.BindJSON(c)
	ids := []int64{}
	for _, raw := range int64sOf(data["ids"]) {
		ids = append(ids, raw)
	}
	out, err := svc.DeploymentBatchDelete(ids)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}
