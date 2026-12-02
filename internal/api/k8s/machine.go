// Package k8s —— 机器管理 HTTP 层：解析 / 鉴权 / 响应装配，不碰 SQL 与 SSH。
// 路径对齐上游 DRF 路由 machines/servers（含 summary/usage/assign/unassign/test 五个 @action）。
package k8s

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/api/common"
	svc "gitcode.com/opic-ontology/opic-techbase/internal/service/k8s"
)

func machineQueryOf(c *gin.Context) svc.MachineQuery {
	page, size := common.PageOf(c)
	return svc.MachineQuery{
		Page: page, Size: size,
		Q:      strings.TrimSpace(c.Query("q")),
		Status: strings.TrimSpace(c.Query("status")),
		Role:   strings.TrimSpace(c.Query("role")),
	}
}

// machineBodyOf 把请求体摊平成服务层入参；roles 允许字符串或数组。
func machineBodyOf(c *gin.Context) svc.MachineBody {
	data := common.BindJSON(c)
	body := svc.MachineBody{
		Name:      stringOf(data["name"]),
		IPAddress: stringOf(data["ip_address"]),
		SSHUser:   stringOf(data["ssh_user"]),
		Password:  stringOf(data["password"]),
		Remark:    stringOf(data["remark"]),
		Status:    stringOf(data["status"]),
		Roles:     stringsOf(data["roles"]),
	}
	if port, ok := data["ssh_port"]; ok {
		body.SSHPort = int64Of(port)
	}
	return body
}

func stringOf(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func int64Of(v any) int64 {
	switch x := v.(type) {
	case float64:
		return int64(x)
	case int64:
		return x
	case int:
		return int64(x)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		return n
	default:
		return 0
	}
}

// stringsOf 接受 ["master","etcd"] 与 "master" 两种写法（前端多选与单选都要能用）。
func stringsOf(v any) []string {
	switch x := v.(type) {
	case []any:
		out := make([]string, 0, len(x))
		for _, item := range x {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case []string:
		return x
	case string:
		if strings.TrimSpace(x) == "" {
			return []string{}
		}
		return []string{x}
	default:
		return []string{}
	}
}

// MachineList GET /api/v1/machines/servers
func MachineList(c *gin.Context) {
	rows, err := svc.MachineList(machineQueryOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, rows, "")
}

// MachineGet GET /api/v1/machines/servers/:id
func MachineGet(c *gin.Context) {
	row, err := svc.MachineGet(common.PathID(c, "id"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// MachineCreate POST /api/v1/machines/servers
func MachineCreate(c *gin.Context) {
	row, err := svc.MachineCreate(machineBodyOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// MachineUpdate PUT /api/v1/machines/servers/:id
func MachineUpdate(c *gin.Context) {
	row, err := svc.MachineUpdate(common.PathID(c, "id"), machineBodyOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// MachineDelete DELETE /api/v1/machines/servers/:id
func MachineDelete(c *gin.Context) {
	if err := svc.MachineDelete(common.PathID(c, "id")); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, nil, "")
}

// MachineSummary GET /api/v1/machines/servers/summary
func MachineSummary(c *gin.Context) {
	row, err := svc.MachineSummary(machineQueryOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// MachineTest POST /api/v1/machines/servers/:id/test
func MachineTest(c *gin.Context) {
	row, err := svc.MachineTest(common.PathID(c, "id"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// MachineUsage GET /api/v1/machines/servers/usage?ids=1,2,3
func MachineUsage(c *gin.Context) {
	raw := strings.TrimSpace(c.Query("ids"))
	ids := make([]int64, 0, 8)
	seen := map[int64]bool{}
	for _, chunk := range strings.Split(raw, ",") {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		value, err := strconv.ParseInt(chunk, 10, 64)
		if err != nil {
			common.FailJSON(c, svc.MachineUsageParamError("机器主键必须是数字："+chunk+"。"))
			return
		}
		if !seen[value] {
			seen[value] = true
			ids = append(ids, value)
		}
	}
	row, err := svc.MachineUsage(ids)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// MachineAssign POST /api/v1/machines/servers/assign
// body: {"cluster_name": "...", "nodes": [{"id": 1, "roles": ["master"]}]}
func MachineAssign(c *gin.Context) {
	data := common.BindJSON(c)
	clusterName := stringOf(data["cluster_name"])
	nodes := make([]svc.AssignNode, 0, 4)
	if list, ok := data["nodes"].([]any); ok {
		for _, item := range list {
			entry, ok := item.(map[string]any)
			if !ok {
				continue
			}
			nodes = append(nodes, svc.AssignNode{ID: int64Of(entry["id"]), Roles: stringsOf(entry["roles"])})
		}
	}
	row, err := svc.MachineAssign(clusterName, nodes)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// MachineUnassign POST /api/v1/machines/servers/unassign
// body: {"cluster_name": "...", "ids": [1,2]}
func MachineUnassign(c *gin.Context) {
	data := common.BindJSON(c)
	clusterName := stringOf(data["cluster_name"])
	ids := make([]int64, 0, 4)
	if list, ok := data["ids"].([]any); ok {
		for _, item := range list {
			ids = append(ids, int64Of(item))
		}
	}
	row, err := svc.MachineUnassign(clusterName, ids)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "")
}

// int64sOf 把 JSON 数字数组（含 json.Number / float64 / 字符串）归一成 int64 列表。
func int64sOf(v any) []int64 {
	out := []int64{}
	switch list := v.(type) {
	case []any:
		for _, item := range list {
			out = append(out, int64Of(item))
		}
	case []int64:
		out = append(out, list...)
	case []string:
		for _, item := range list {
			id, _ := strconv.ParseInt(strings.TrimSpace(item), 10, 64)
			out = append(out, id)
		}
	}
	return out
}
