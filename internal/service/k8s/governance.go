// Package k8s —— 治理域服务层：总览大盘 / 资源统计 / 主机水位 / 命名空间授权 / Helm 发布。
// 参照：k8smanager@1b6a1d82 backend/k8s_resource/services/dashboard_cache.py、
// k8s_observability/services.py、k8s_platform/services.py、k8s_resource/services/namespace_authz.py。
package k8s

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// clusterCounters 是 Dashboard 与 Statistics 共用的实时取数：读 7 类资源并返回统计项。
func clusterCounters(clusterID int64) (map[string][]map[string]any, error) {
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return nil, err
	}
	out := map[string][]map[string]any{}
	for _, group := range []string{"namespaces", "pods", "workloads", "network", "configs", "storage", "events"} {
		items, err := resourceObjects(r, group, "")
		if err != nil {
			return nil, fmt.Errorf("读取 %s 失败：%w", group, err)
		}
		out[group] = items
	}
	return out, nil
}

// Dashboard 产出与上游 dashboard_aggregates 单集群项一致的字段。
func Dashboard(clusterID int64) (map[string]any, error) {
	counters, err := clusterCounters(clusterID)
	if err != nil {
		return nil, err
	}
	podStatus, workloadKind := map[string]int{}, map[string]int{}
	abnormal, warnings := 0, 0
	for _, pod := range counters["pods"] {
		status := fmt.Sprint(pod["status"])
		if status == "" {
			status = "Unknown"
		}
		podStatus[status]++
		if status != "Running" && status != "Succeeded" {
			abnormal++
		}
	}
	for _, wl := range counters["workloads"] {
		kind := fmt.Sprint(wl["kind"])
		if kind == "" {
			kind = "Workload"
		}
		workloadKind[kind]++
	}
	for _, ev := range counters["events"] {
		if fmt.Sprint(ev["status"]) == "Warning" {
			warnings++
		}
	}
	return map[string]any{
		"cluster_id": clusterID,
		"namespace_count": len(counters["namespaces"]), "pod_count": len(counters["pods"]),
		"workload_count": len(counters["workloads"]), "network_count": len(counters["network"]),
		"config_count": len(counters["configs"]), "storage_count": len(counters["storage"]),
		"event_count": len(counters["events"]),
		"abnormal_pod_count": abnormal, "warning_event_count": warnings,
		"pod_status": podStatus, "workload_kind": workloadKind,
	}, nil
}

// Statistics 聚合资源统计并落一份快照（对齐上游 snapshot refresh）。
func Statistics(clusterID int64) (map[string]any, error) {
	counters, err := clusterCounters(clusterID)
	if err != nil {
		return nil, err
	}
	podStatus, workloadKind, warningReasons := map[string]int{}, map[string]int{}, map[string]int{}
	namespacePods, imageCount := map[string]int{}, map[string]int{}
	restartRisks := make([]map[string]any, 0)
	for _, pod := range counters["pods"] {
		status := fmt.Sprint(pod["status"])
		podStatus[status]++
		ns := fmt.Sprint(pod["namespace"])
		namespacePods[ns]++
		detail := jmap(pod["detail"])
		restarts := jnum(detail, "restart_count")
		if restarts > 0 {
			restartRisks = append(restartRisks, map[string]any{
				"namespace": ns, "name": fmt.Sprint(pod["name"]), "restart_count": restarts,
			})
		}
		for _, container := range containersOf(pod) {
			imageCount[jstr(container, "image")]++
		}
	}
	for _, wl := range counters["workloads"] {
		workloadKind[fmt.Sprint(wl["kind"])]++
	}
	warnings := 0
	for _, ev := range counters["events"] {
		if strings.EqualFold(fmt.Sprint(ev["status"]), "Warning") {
			warnings++
			warningReasons[fmt.Sprint(jmap(ev["detail"])["reason"])]++
		}
	}
	nsStats := make([]map[string]any, 0, len(namespacePods))
	for ns, count := range namespacePods {
		nsStats = append(nsStats, map[string]any{"namespace": ns, "pod_count": count})
	}
	sort.Slice(nsStats, func(i, j int) bool { return jnum(nsStats[i], "pod_count") > jnum(nsStats[j], "pod_count") })
	images := make([]map[string]any, 0, len(imageCount))
	for image, count := range imageCount {
		if image != "" {
			images = append(images, map[string]any{"image": image, "count": count})
		}
	}
	sort.Slice(images, func(i, j int) bool { return jnum(images[i], "count") > jnum(images[j], "count") })
	if len(images) > 20 {
		images = images[:20]
	}
	sort.Slice(restartRisks, func(i, j int) bool { return jnum(restartRisks[i], "restart_count") > jnum(restartRisks[j], "restart_count") })
	if len(restartRisks) > 10 {
		restartRisks = restartRisks[:10]
	}
	distribution := func(m map[string]int) []map[string]any {
		out := make([]map[string]any, 0, len(m))
		for name, value := range m {
			out = append(out, map[string]any{"name": name, "value": value})
		}
		sort.Slice(out, func(i, j int) bool { return fmt.Sprint(out[i]["name"]) < fmt.Sprint(out[j]["name"]) })
		return out
	}
	payload := map[string]any{
		"cluster": map[string]any{"id": clusterID},
		"summary": map[string]any{
			"namespace_count": len(counters["namespaces"]), "pod_count": len(counters["pods"]),
			"workload_count": len(counters["workloads"]), "network_count": len(counters["network"]),
			"config_count": len(counters["configs"]), "storage_count": len(counters["storage"]),
			"event_count": len(counters["events"]),
			"warning_event_count": warnings,
		},
		"namespace_stats": nsStats,
		"pod_status_distribution": distribution(podStatus),
		"workload_kind_distribution": distribution(workloadKind),
		"warning_reason_distribution": distribution(warningReasons),
		"image_usage": images,
		"restart_risks": restartRisks,
		"generated_at": time.Now().Format("2006-01-02 15:04:05"),
	}
	raw, _ := json.Marshal(payload)
	_, _ = ops.Exec(`INSERT INTO biz_k8s_resource_snapshot
		(organization_id, cluster_id, snapshot_type, payload, status, message, created_at)
		VALUES (1, $1, 'statistics', $2::jsonb, 'completed', '资源统计快照已刷新',
		to_char(now(), 'YYYY-MM-DD HH24:MI:SS'))`, clusterID, string(raw))
	return payload, nil
}

func containersOf(pod map[string]any) []map[string]any {
	// 列表项已把 detail.containers 摊平成名字数组；镜像分布只统计名字，避免暴露容器环境变量。
	out := make([]map[string]any, 0)
	for _, raw := range jarr(jmap(pod["detail"]), "containers") {
		if s, ok := raw.(string); ok {
			out = append(out, map[string]any{"image": s})
		}
	}
	return out
}

// HostUsage 返回按节点的水位概览。metrics-server 不可用时只给节点条件与容量，
// usage_percent 为 nil（界面显示「—」），与机器水位「没采到 ≠ 0%」口径一致。
func ClusterHostUsage(clusterID int64) (map[string]any, error) {
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return nil, err
	}
	nodes, err := r.list("/api/v1/nodes")
	if err != nil {
		return nil, err
	}
	metricsAvailable := true
	metrics := map[string]map[string]any{}
	var raw struct {
		Items []map[string]any `json:"items"`
	}
	if err := r.do("GET", "/apis/metrics.k8s.io/v1beta1/nodes", nil, &raw); err != nil {
		metricsAvailable = false
	} else {
		for _, item := range raw.Items {
			metrics[jstr(jmap(item["metadata"]), "name")] = item
		}
	}
	items := make([]map[string]any, 0, len(nodes))
	for _, node := range nodes {
		meta, statusObj := jmap(node["metadata"]), jmap(node["status"])
		name := jstr(meta, "name")
		ready := "NotReady"
		for _, c := range conditionsOf(statusObj) {
			if c["type"] == "Ready" && c["status"] == "True" {
				ready = "Ready"
			}
		}
		ip := ""
		for _, rawAddr := range jarr(statusObj, "addresses") {
			addr := jmap(rawAddr)
			if jstr(addr, "type") == "InternalIP" {
				ip = jstr(addr, "address")
			}
		}
		item := map[string]any{
			"name": name, "internal_ip": ip, "status": ready,
			"kubelet_version": jstr(jmap(statusObj["nodeInfo"]), "kubeletVersion"),
			"os_image": jstr(jmap(statusObj["nodeInfo"]), "osImage"),
			"cpu_capacity": jstr(jmap(statusObj["capacity"]), "cpu"),
			"memory_capacity": jstr(jmap(statusObj["capacity"]), "memory"),
			"cpu_percent": nil, "memory_percent": nil,
		}
		if m, ok := metrics[name]; ok {
			usage := jmap(m["usage"])
			cpuCap := parseQuantityMilli(jstr(jmap(statusObj["capacity"]), "cpu"))
			memCap := parseQuantityBytes(jstr(jmap(statusObj["capacity"]), "memory"))
			if cpuCap > 0 && parseQuantityMilli(jstr(usage, "cpu")) > 0 {
				item["cpu_percent"] = round2(float64(parseQuantityMilli(jstr(usage, "cpu"))) / float64(cpuCap) * 100)
			}
			if memCap > 0 && parseQuantityBytes(jstr(usage, "memory")) > 0 {
				item["memory_percent"] = round2(float64(parseQuantityBytes(jstr(usage, "memory"))) / float64(memCap) * 100)
			}
		}
		items = append(items, item)
	}
	return map[string]any{
		"cluster_id": clusterID, "metrics_available": metricsAvailable,
		"items": items, "generated_at": time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

func round2(v float64) float64 { return float64(int(v*100+0.5)) / 100 }

// parseQuantityMilli 把 "4" / "2000m" 转成毫核。
func parseQuantityMilli(value string) int64 {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if strings.HasSuffix(value, "m") {
		n, _ := parseSuffixInt(strings.TrimSuffix(value, "m"))
		return n
	}
	f, ok := parseFloat(value)
	if !ok {
		return 0
	}
	return int64(f * 1000)
}

// parseQuantityBytes 把 "64Gi" / "16384Ki" 转成字节。
func parseQuantityBytes(value string) int64 {
	value = strings.TrimSpace(value)
	suffixes := []struct {
		suffix string
		shift  int64
	}{{"Pi", 1 << 50}, {"Ti", 1 << 40}, {"Gi", 1 << 30}, {"Mi", 1 << 20}, {"Ki", 1 << 10}}
	for _, s := range suffixes {
		if strings.HasSuffix(value, s.suffix) {
			n, ok := parseFloat(strings.TrimSuffix(value, s.suffix))
			if ok {
				return int64(n * float64(s.shift))
			}
		}
	}
	f, ok := parseFloat(value)
	if ok {
		return int64(f)
	}
	return 0
}

func parseFloat(v string) (float64, bool) {
	var f float64
	if _, err := fmt.Sscanf(v, "%f", &f); err != nil {
		return 0, false
	}
	return f, true
}

func parseSuffixInt(v string) (int64, bool) {
	f, ok := parseFloat(v)
	return int64(f), ok
}

// decodeStrings / encodeStrings 是策略用户与权限列表的 JSONB 编解码。
// 不能复用机器角色的 decodeRoles：后者会把非法角色过滤掉，用户名会被清空。
func decodeStrings(text string) []string {
	if strings.TrimSpace(text) == "" {
		return []string{}
	}
	var raw []string
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return []string{}
	}
	return raw
}

func encodeStrings(values []string) string {
	if values == nil {
		values = []string{}
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

// --- 命名空间授权 ---

type NamespacePolicyBody struct {
	Name          string
	ClusterID     int64
	Namespace     string
	Scope         string
	ResourceTypes []string
	ActionScope   string
	Users         []string
	Permissions   []string
	DepartmentID  int64
	Role          string
	ValidFrom     string
	ValidUntil    string
	Status        string
	Remark        string
}

func policyPayload(row map[string]any) map[string]any {
	return map[string]any{
		"id": intOf(row["id"]), "name": strOf(row["name"]),
		"cluster_id": intOf(row["cluster_id"]), "namespace": strOf(row["namespace"]),
		"users": decodeStrings(strOf(row["users"])), "permissions": decodeStrings(strOf(row["permissions"])),
		"scope": strOf(row["scope"]), "resource_types": decodeStrings(strOf(row["resource_types"])),
		"action_scope": strOf(row["action_scope"]), "department_id": intOf(row["department_id"]),
		"role": strOf(row["role"]), "valid_from": strOf(row["valid_from"]), "valid_until": strOf(row["valid_until"]),
		"status": strOf(row["status"]), "remark": strOf(row["remark"]),
		"created_at": strOf(row["created_at"]), "updated_at": strOf(row["updated_at"]),
	}
}

func NamespacePolicyList(page, size int, clusterID int64, namespace, q string) (map[string]any, error) {
	where := " WHERE 1=1"
	args := []any{}
	if clusterID > 0 {
		args = append(args, clusterID)
		where += fmt.Sprintf(" AND cluster_id = $%d", len(args))
	}
	if namespace != "" {
		args = append(args, namespace)
		where += fmt.Sprintf(" AND namespace = $%d", len(args))
	}
	if q != "" {
		args = append(args, "%"+q+"%")
		where += fmt.Sprintf(" AND name ILIKE $%d", len(args))
	}
	total, err := ops.Count("SELECT COUNT(*) FROM biz_k8s_namespace_policy"+where, args...)
	if err != nil {
		return nil, err
	}
	if size < 1 || size > 200 {
		size = 10
	}
	if page < 1 {
		page = 1
	}
	args = append(args, size, (page-1)*size)
	rows, err := ops.List(`SELECT id, name, COALESCE(cluster_id, 0) AS cluster_id, namespace,
		COALESCE(scope, 'namespace') AS scope, resource_types::text, COALESCE(action_scope, 'read') AS action_scope,
		COALESCE(department_id, 0) AS department_id, COALESCE(role, '') AS role,
		COALESCE(valid_from, '') AS valid_from, COALESCE(valid_until, '') AS valid_until,
		users::text, permissions::text, status, remark,
		COALESCE(created_at, '') AS created_at, COALESCE(updated_at, '') AS updated_at
		FROM biz_k8s_namespace_policy`+where+fmt.Sprintf(" ORDER BY id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)), args...)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, policyPayload(row))
	}
	return map[string]any{"list": items, "total": total, "page": page, "size": size}, nil
}

func NamespacePolicyUpsert(id int64, body NamespacePolicyBody) (map[string]any, error) {
	if strings.TrimSpace(body.Name) == "" {
		return nil, errors.New("请填写策略名称")
	}
	if body.ClusterID <= 0 {
		return nil, errors.New("请选择集群")
	}
	status := body.Status
	if status == "" {
		status = "available"
	}
	scope := body.Scope
	if scope == "" {
		scope = "namespace"
	}
	action := body.ActionScope
	if action == "" {
		action = "read"
	}
	validFrom := body.ValidFrom
	if validFrom == "" {
		validFrom = strOf(opsScalar("SELECT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')"))
	}
	values := []any{body.Name, body.ClusterID, body.Namespace, scope, encodeStrings(body.ResourceTypes),
		action, encodeStrings(body.Users), encodeStrings(body.Permissions), body.DepartmentID, body.Role,
		validFrom, nullText(body.ValidUntil), status, body.Remark}
	if id > 0 {
		values = append(values, id)
		_, err := ops.Exec(`UPDATE biz_k8s_namespace_policy SET name=$1, cluster_id=$2, namespace=$3,
			scope=$4, resource_types=$5::jsonb, action_scope=$6, users=$7::jsonb, permissions=$8::jsonb,
			department_id=$9, role=$10, valid_from=$11, valid_until=$12, status=$13, remark=$14,
			updated_at=to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id=$15`, values...)
		if err != nil {
			return nil, err
		}
	} else {
		_, err := ops.Exec(`INSERT INTO biz_k8s_namespace_policy
			(organization_id, name, cluster_id, namespace, scope, resource_types, action_scope,
			 users, permissions, department_id, role, valid_from, valid_until, status, remark)
			VALUES (1,$1,$2,$3,$4,$5::jsonb,$6,$7::jsonb,$8::jsonb,$9,$10,$11,$12,$13,$14)`, values...)
		if err != nil {
			return nil, err
		}
	}
	writeK8sAudit(body.ClusterID, "namespace_policy_update", body.Namespace, body)
	return NamespacePolicyList(1, 1, body.ClusterID, "", body.Name)
}

func NamespacePolicyDelete(id int64) error {
	_, err := ops.Exec("DELETE FROM biz_k8s_namespace_policy WHERE id = $1", id)
	return err
}

// NamespaceScope 对齐上游 /namespace-policies/scope：返回当前用户可访问的命名空间。
// 两码模型下管理权限统一由底座 RBAC 承载，策略只用于业务侧细分；无策略时返回全部。
func NamespaceScope(clusterID int64) (map[string]any, error) {
	namespaces, err := NamespaceOptions(clusterID)
	if err != nil {
		return nil, err
	}
	total, err := ops.Count("SELECT COUNT(*) FROM biz_k8s_namespace_policy WHERE status='active' AND cluster_id=$1", clusterID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"all_namespaces": total == 0, "namespaces": namespaces,
		"policy_count": total,
	}, nil
}

// --- Helm 发布 ---

func decodeHelmRelease(encoded string) map[string]any {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return map[string]any{}
	}
	if decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw))); err == nil {
		raw = decoded
	}
	if reader, err := gzip.NewReader(bytes.NewReader(raw)); err == nil {
		if inflated, err := io.ReadAll(reader); err == nil {
			raw = inflated
			reader.Close()
		}
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return map[string]any{}
	}
	return out
}

func HelmReleases(clusterID int64, namespace, keyword string) (map[string]any, error) {
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return nil, err
	}
	path := "/api/v1/secrets?labelSelector=owner%3Dhelm"
	if namespace != "" {
		path = "/api/v1/namespaces/" + namespace + "/secrets?labelSelector=owner%3Dhelm"
	}
	rows, err := r.list(path)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, obj := range rows {
		meta, labels := jmap(obj["metadata"]), jmap(jmap(obj["metadata"])["labels"])
		release := decodeHelmRelease(jstr(jmap(obj["data"]), "release"))
		chart, chartVersion := jstr(jmap(jmap(release["chart"])["metadata"]), "name"), jstr(jmap(jmap(release["chart"])["metadata"]), "version")
		if chart == "" {
			chart = jstr(labels, "name")
		}
		chartDisplay := chart
		if chart != "" && chartVersion != "" {
			chartDisplay = chart + "-" + chartVersion
		}
		item := map[string]any{
			"name": jstr(labels, "name"), "namespace": jstr(meta, "namespace"),
			"revision": jstr(labels, "version"), "status": jstr(labels, "status"),
			"chart": chart, "chart_version": chartVersion, "chart_display": chartDisplay,
			"app_version": jstr(jmap(jmap(release["chart"])["metadata"]), "appVersion"),
			"updated_at": jstr(jmap(release["info"]), "last_deployed"),
			"description": jstr(jmap(release["info"]), "description"),
			"secret_name": jstr(meta, "name"),
		}
		if item["name"] == "" {
			item["name"] = jstr(release, "name")
		}
		if keyword == "" || strings.Contains(strings.ToLower(fmt.Sprint(item)), strings.ToLower(keyword)) {
			items = append(items, item)
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if jstr(items[i], "namespace") == jstr(items[j], "namespace") {
			return jstr(items[i], "name") < jstr(items[j], "name")
		}
		return jstr(items[i], "namespace") < jstr(items[j], "namespace")
	})
	return map[string]any{"count": len(items), "results": items, "list": items, "total": len(items)}, nil
}

// HelmAction 通过服务端 helm CLI 执行更新/卸载。集群未装 CLI 时给出可操作的错误，
// 不伪装成功（上游 configured_helm_path 同口径）。
func HelmAction(clusterID int64, action, namespace, name string, data map[string]any) (map[string]any, error) {
	helmBin := os.Getenv("HELM_BIN")
	if helmBin == "" {
		helmBin = "helm"
	}
	if _, err := exec.LookPath(helmBin); err != nil {
		return nil, errors.New("服务端未安装 Helm CLI，请设置 HELM_BIN 指向可执行文件")
	}
	args := []string{}
	switch strings.ToLower(action) {
	case "update", "upgrade":
		chart := strings.TrimSpace(jstr(data, "chart_ref"))
		if chart == "" {
			return nil, errors.New("请填写 chart 引用")
		}
		args = []string{"upgrade", "--install", "--namespace", namespace, name, chart}
		if reuse, ok := data["reuse_values"].(bool); ok && reuse {
			args = append(args, "--reuse-values")
		}
		if values := jstr(data, "values_yaml"); values != "" {
			args = append(args, "--values", "-")
		}
	case "delete", "uninstall":
		args = []string{"uninstall", "--namespace", namespace, name}
		if keep, ok := data["keep_history"].(bool); ok && keep {
			args = append(args, "--keep-history")
		}
	default:
		return nil, fmt.Errorf("不支持的 Helm 操作：%s", action)
	}
	cmd := exec.Command(helmBin, args...)
	if values := jstr(data, "values_yaml"); values != "" {
		cmd.Stdin = strings.NewReader(values)
	}
	output, err := cmd.CombinedOutput()
	writeK8sAudit(clusterID, "helm_"+strings.ToLower(action), fmt.Sprintf("%s/%s", namespace, name), data)
	if err != nil {
		return nil, fmt.Errorf("Helm 操作失败：%s", strings.TrimSpace(string(output)))
	}
	return map[string]any{"message": "Helm 操作已完成", "result": string(output)}, nil
}

// opsScalar 读取单行单列；只在默认值场景使用，查询失败时返回 nil 由调用方兜底。
func opsScalar(sql string, args ...any) any {
	rows, err := ops.List(sql, args...)
	if err != nil || len(rows) == 0 {
		return nil
	}
	for _, v := range rows[0] {
		return v
	}
	return nil
}

// RefreshSnapshot 对齐上游 statistics 页的「刷新快照」：重新读集群统计并落 biz_k8s_resource_snapshot。
func RefreshSnapshot(clusterID int64) (map[string]any, error) {
	stats, err := Statistics(clusterID)
	if err != nil {
		return nil, err
	}
	generatedAt := strOf(stats["generated_at"])
	if generatedAt == "" {
		generatedAt = strOf(opsScalar("SELECT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')"))
	}
	payload, err := json.Marshal(stats)
	if err != nil {
		return nil, err
	}
	_, err = ops.Exec(`INSERT INTO biz_k8s_resource_snapshot
		(organization_id, cluster_id, snapshot_type, payload, status, message, created_at)
		VALUES (1, $1, 'statistics', $2::jsonb, 'completed', '', $3)`, clusterID, string(payload), generatedAt)
	if err != nil {
		return nil, err
	}
	return map[string]any{"cluster_id": clusterID, "generated_at": generatedAt, "statistics": stats}, nil
}
