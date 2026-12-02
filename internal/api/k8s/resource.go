// Package k8s —— 资源浏览/动作 HTTP 层。只做参数解析与响应装配，K8s 访问一律下沉服务层。
package k8s

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/api/common"
	svc "gitcode.com/opic-ontology/opic-techbase/internal/service/k8s"
)

// clusterIDOf 只从 query 取集群 ID。写接口由各 handler 在 BindJSON 之后用 body 覆盖，
// 避免 Gin 的 ShouldBindJSON 重复读取已消费的 Request.Body。
func clusterIDOf(c *gin.Context) int64 {
	id, _ := strconv.ParseInt(strings.TrimSpace(c.Query("cluster")), 10, 64)
	return id
}

func bodyCluster(data map[string]any, fallback int64) int64 {
	if id := int64Of(data["cluster"]); id > 0 {
		return id
	}
	return fallback
}

// ResourceList GET /api/v1/k8s/resources/:resource
func ResourceList(c *gin.Context) {
	q := svc.ResourceQuery{
		ClusterID: clusterIDOf(c),
		Resource:  strings.ToLower(strings.TrimSpace(c.Param("resource"))),
		Namespace: strings.TrimSpace(c.Query("namespace")),
		Q:         strings.TrimSpace(c.Query("q")),
		Status:    strings.TrimSpace(c.Query("status")),
		Kind:      strings.TrimSpace(c.Query("kind")),
	}
	q.Page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	out, err := svc.ResourceList(q)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

// NamespaceOptions GET /api/v1/k8s/resources/namespace-options
func NamespaceOptions(c *gin.Context) {
	rows, err := svc.NamespaceOptions(clusterIDOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, map[string]any{"namespaces": rows}, "")
}

// ResourceItemGet GET /api/v1/k8s/resources/:resource/item
func ResourceItemGet(c *gin.Context) {
	data := map[string]any{
		"apiVersion": c.Query("apiVersion"), "kind": c.Query("kind"),
		"namespace": c.Query("namespace"), "name": c.Query("name"),
	}
	kind := stringOf(data["kind"])
	if kind == "" {
		kind = resourceKindOf(c.Param("resource"))
		data["kind"] = kind
	}
	obj, err := svc.ResourceItem(clusterIDOf(c), stringOf(data["apiVersion"]), kind,
		stringOf(data["namespace"]), stringOf(data["name"]))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, obj, "")
}

// resourceKindOf 把列表类别名映射成默认 Kind；具体子类型由前端 kind 参数覆盖。
func resourceKindOf(resource string) string {
	switch strings.ToLower(resource) {
	case "namespaces":
		return "Namespace"
	case "nodes":
		return "Node"
	case "pods":
		return "Pod"
	case "network":
		return "Service"
	case "configs":
		return "ConfigMap"
	case "storage":
		return "PersistentVolumeClaim"
	}
	return ""
}

// ResourceItemPatch PUT /api/v1/k8s/resources/:resource/item
func ResourceItemPatch(c *gin.Context) {
	manifest := common.BindJSON(c)
	obj, err := svc.ResourcePatch(bodyCluster(manifest, clusterIDOf(c)), manifest)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, obj, "")
}

// ResourceItemDelete DELETE /api/v1/k8s/resources/:resource/item
func ResourceItemDelete(c *gin.Context) {
	data := common.BindJSON(c)
	if len(data) == 0 {
		data = map[string]any{
			"kind": c.Query("kind"), "namespace": c.Query("namespace"), "name": c.Query("name"),
		}
	}
	out, err := svc.ResourceAction(bodyCluster(data, clusterIDOf(c)), "delete", data)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

// ResourceCreate POST /api/v1/k8s/resources/:resource
func ResourceCreate(c *gin.Context) {
	manifest := common.BindJSON(c)
	obj, err := svc.ResourceCreate(bodyCluster(manifest, clusterIDOf(c)), manifest)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, obj, "")
}

// ResourceAction POST /api/v1/k8s/actions/:action
func ResourceAction(c *gin.Context) {
	data := common.BindJSON(c)
	out, err := svc.ResourceAction(bodyCluster(data, clusterIDOf(c)), strings.ToLower(strings.TrimSpace(c.Param("action"))), data)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

// PodLogs GET /api/v1/k8s/logs/pods
func PodLogs(c *gin.Context) {
	tail, _ := strconv.ParseInt(c.DefaultQuery("tail", "200"), 10, 64)
	text, err := svc.PodLogs(clusterIDOf(c), strings.TrimSpace(c.Query("namespace")),
		strings.TrimSpace(c.Query("pod")), strings.TrimSpace(c.Query("container")), tail)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, map[string]any{"logs": text}, "")
}
