// Package k8s —— K8s 治理域审计写入与查询。
// 参照：k8smanager@1b6a1d82 backend/k8s_cluster/views.py:write_k8s_audit
// 与 backend/k8s_audit/serializers.py 的字段口径。
package k8s

import (
	"encoding/json"
	"fmt"
	"strings"

)

// writeK8sAudit 是资源动作的统一审计写口。审计失败不阻断业务动作（与上游 finally 语义一致）：
// 集群操作已成功时必须向用户返回成功，审计缺失由运维告警补偿。
func writeK8sAudit(clusterID int64, action, resource string, detail any) {
	payload := "{}"
	if detail != nil {
		if raw, err := json.Marshal(detail); err == nil {
			payload = string(raw)
		}
	}
	clusterIDValue := any(nil)
	if clusterID > 0 {
		clusterIDValue = clusterID
	}
	_, _ = ops.Exec(`INSERT INTO biz_k8s_operation_audit
		(organization_id, cluster_id, action, resource, detail, operator, status, created_at)
		VALUES (1, $1, $2, $3, $4::jsonb, 'admin', 'success', to_char(now(), 'YYYY-MM-DD HH24:MI:SS'))`,
		clusterIDValue, action, truncateText(resource, 320), truncateText(payload, 20000))
}

func truncateText(s string, limit int) string {
	if len(s) > limit {
		return s[:limit]
	}
	return s
}

// OperationAuditQuery 对齐上游 K8sOperationAuditViewSet 的过滤参数。
type OperationAuditQuery struct {
	Page, Size int
	ClusterID  int64
	Action     string
	Q          string
}

// OperationAudits 返回操作审计分页列表。
func OperationAudits(q OperationAuditQuery) (map[string]any, error) {
	where := " WHERE 1=1"
	args := []any{}
	if q.ClusterID > 0 {
		args = append(args, q.ClusterID)
		where += fmt.Sprintf(" AND cluster_id = $%d", len(args))
	}
	if strings.TrimSpace(q.Action) != "" {
		args = append(args, strings.TrimSpace(q.Action))
		where += fmt.Sprintf(" AND action = $%d", len(args))
	}
	if strings.TrimSpace(q.Q) != "" {
		args = append(args, "%"+strings.TrimSpace(q.Q)+"%")
		where += fmt.Sprintf(" AND (action ILIKE $%d OR resource ILIKE $%d OR operator ILIKE $%d)",
			len(args), len(args), len(args))
	}
	total, err := ops.Count("SELECT COUNT(*) FROM biz_k8s_operation_audit"+where, args...)
	if err != nil {
		return nil, err
	}
	size := q.Size
	if size < 1 || size > 200 {
		size = 10
	}
	page := q.Page
	if page < 1 {
		page = 1
	}
	args = append(args, size, (page-1)*size)
	rows, err := ops.List(`SELECT id, COALESCE(cluster_id, 0) AS cluster_id, action, resource, detail::text, operator,
		status, message, COALESCE(created_at, '') AS created_at FROM biz_k8s_operation_audit`+where+
		fmt.Sprintf(" ORDER BY id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)), args...)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, map[string]any{
			"id": intOf(row["id"]), "cluster_id": intOf(row["cluster_id"]),
			"action": strOf(row["action"]), "resource": strOf(row["resource"]),
			"detail": row["detail"], "operator": strOf(row["operator"]),
			"status": strOf(row["status"]), "message": strOf(row["message"]),
			"created_at": strOf(row["created_at"]),
		})
	}
	return map[string]any{"list": items, "total": total, "page": page, "size": size}, nil
}

// SecretAccessAudits 返回 Secret 访问审计（reveal 动作写入）。
func SecretAccessAudits(q OperationAuditQuery) (map[string]any, error) {
	where := " WHERE 1=1"
	args := []any{}
	if q.ClusterID > 0 {
		args = append(args, q.ClusterID)
		where += fmt.Sprintf(" AND cluster_id = $%d", len(args))
	}
	if strings.TrimSpace(q.Q) != "" {
		args = append(args, "%"+strings.TrimSpace(q.Q)+"%")
		where += fmt.Sprintf(" AND (namespace ILIKE $%d OR secret_name ILIKE $%d OR operator ILIKE $%d)",
			len(args), len(args), len(args))
	}
	total, err := ops.Count("SELECT COUNT(*) FROM biz_k8s_secret_access_audit"+where, args...)
	if err != nil {
		return nil, err
	}
	size := q.Size
	if size < 1 || size > 200 {
		size = 10
	}
	page := q.Page
	if page < 1 {
		page = 1
	}
	args = append(args, size, (page-1)*size)
	rows, err := ops.List(`SELECT id, COALESCE(cluster_id, 0) AS cluster_id, namespace, secret_name, operator, action,
		COALESCE(created_at, '') AS created_at FROM biz_k8s_secret_access_audit`+where+
		fmt.Sprintf(" ORDER BY id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)), args...)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, map[string]any{
			"id": intOf(row["id"]), "cluster_id": intOf(row["cluster_id"]),
			"namespace": strOf(row["namespace"]), "secret_name": strOf(row["secret_name"]),
			"operator": strOf(row["operator"]), "action": strOf(row["action"]),
			"created_at": strOf(row["created_at"]),
		})
	}
	return map[string]any{"list": items, "total": total, "page": page, "size": size}, nil
}

// recordSecretAccess 在 reveal 成功时补写 Secret 专项审计。
func recordSecretAccess(clusterID int64, namespace, name string) {
	_, _ = ops.Exec(`INSERT INTO biz_k8s_secret_access_audit
		(organization_id, cluster_id, namespace, secret_name, operator, action, created_at)
		VALUES (1, $1, $2, $3, 'admin', 'reveal', to_char(now(), 'YYYY-MM-DD HH24:MI:SS'))`,
		clusterID, namespace, name)
}
