// Package k8s —— Kubernetes 资源浏览/动作服务层。
// 参照：k8smanager@1b6a1d82 backend/k8s_resource/{views.py,services/resource_reader.py,services/resource_actions.py}。
// 输出字段（kind/name/namespace/status/summary/detail/yaml_summary）逐项对齐，保证前端可复用上游交互口径。
package k8s

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ResourceQuery 对齐上游 _filters + 分页：q/status/kind 过滤，page 从 1 起，每页 10 条。
type ResourceQuery struct {
	ClusterID int64
	Resource  string
	Namespace string
	Q         string
	Status    string
	Kind      string
	Page      int
}

var resourceGroups = map[string]bool{
	"namespaces": true, "nodes": true, "images": true, "pods": true, "workloads": true,
	"network": true, "configs": true, "storage": true, "events": true,
}

var eventAttachResources = map[string]bool{
	"pods": true, "workloads": true, "network": true, "configs": true, "storage": true,
}

// jmap/jstr/jnum/jarr 是 K8s JSON 的容错读取器：K8s 对象字段经常缺失或类型漂移，
// 读取器一律返回零值而不是 panic，避免单个异常对象打断整页列表。
func jmap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

func jstr(m map[string]any, key string) string {
	if s, ok := m[key].(string); ok {
		return s
	}
	return ""
}

func jnum(m map[string]any, key string) int64 {
	switch x := m[key].(type) {
	case float64:
		return int64(x)
	case int64:
		return x
	case int:
		return int64(x)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		return n
	}
	return 0
}

func jarr(m map[string]any, key string) []any {
	if a, ok := m[key].([]any); ok {
		return a
	}
	return []any{}
}

func jstrings(values []any) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func conditionsOf(status map[string]any) []map[string]any {
	out := make([]map[string]any, 0)
	for _, raw := range jarr(status, "conditions") {
		c := jmap(raw)
		out = append(out, map[string]any{
			"type": jstr(c, "type"), "status": jstr(c, "status"),
			"reason": jstr(c, "reason"), "message": jstr(c, "message"),
		})
	}
	return out
}

func selectorText(spec map[string]any) string {
	sel := jmap(jmap(spec["selector"])["matchLabels"])
	parts := make([]string, 0, len(sel))
	for _, k := range sortedKeys(sel) {
		parts = append(parts, k+"="+fmt.Sprint(sel[k]))
	}
	return strings.Join(parts, ",")
}

var manifestDropFields = map[string]bool{
	"creationTimestamp": true, "deletionGracePeriodSeconds": true, "deletionTimestamp": true,
	"finalizers": true, "generation": true, "managedFields": true, "ownerReferences": true,
	"resourceVersion": true, "selfLink": true, "uid": true,
}

// cleanEmpty 与上游同名函数一致：递归丢弃空 dict/list/null，使 YAML 摘要稳定。
func cleanEmpty(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, item := range x {
			cleaned := cleanEmpty(item)
			if cleaned == nil || cleaned == "" {
				continue
			}
			if c, ok := cleaned.(map[string]any); ok && len(c) == 0 {
				continue
			}
			if c, ok := cleaned.([]any); ok && len(c) == 0 {
				continue
			}
			out[k] = cleaned
		}
		return out
	case []any:
		out := make([]any, 0, len(x))
		for _, item := range x {
			cleaned := cleanEmpty(item)
			if cleaned == nil || cleaned == "" {
				continue
			}
			if c, ok := cleaned.(map[string]any); ok && len(c) == 0 {
				continue
			}
			if c, ok := cleaned.([]any); ok && len(c) == 0 {
				continue
			}
			out = append(out, cleaned)
		}
		return out
	}
	return v
}

// kindAPIVersions 对齐上游 KIND_API_VERSIONS，用于 YAML 摘要回填 apiVersion。
var kindAPIVersions = map[string]string{
	"Namespace": "v1", "Node": "v1", "Pod": "v1", "Service": "v1", "ConfigMap": "v1",
	"Secret": "v1", "ServiceAccount": "v1", "Event": "v1", "PersistentVolumeClaim": "v1",
	"PersistentVolume": "v1", "Deployment": "apps/v1", "StatefulSet": "apps/v1",
	"DaemonSet": "apps/v1", "Job": "batch/v1", "CronJob": "batch/v1",
	"HorizontalPodAutoscaler": "autoscaling/v2", "PodDisruptionBudget": "policy/v1",
	"Ingress": "networking.k8s.io/v1", "Role": "rbac.authorization.k8s.io/v1",
	"RoleBinding": "rbac.authorization.k8s.io/v1", "ClusterRole": "rbac.authorization.k8s.io/v1",
	"ClusterRoleBinding": "rbac.authorization.k8s.io/v1", "StorageClass": "storage.k8s.io/v1",
}

// manifestOf 生成可编辑的 YAML 摘要：去掉 status、易变的 metadata 字段与客户端最后应用注解。
func manifestOf(obj map[string]any, kind string) map[string]any {
	out := map[string]any{}
	for k, v := range obj {
		if k == "status" {
			continue
		}
		out[k] = v
	}
	if v, ok := out["apiVersion"].(string); !ok || v == "" {
		out["apiVersion"] = kindAPIVersions[kind]
	}
	if v, ok := out["kind"].(string); !ok || v == "" {
		out["kind"] = kind
	}
	meta := jmap(out["metadata"])
	cleanMeta := map[string]any{}
	for k, v := range meta {
		if manifestDropFields[k] {
			continue
		}
		cleanMeta[k] = v
	}
	if anns, ok := cleanMeta["annotations"].(map[string]any); ok {
		delete(anns, "kubectl.kubernetes.io/last-applied-configuration")
		if len(anns) == 0 {
			delete(cleanMeta, "annotations")
		}
	}
	out["metadata"] = cleanMeta
	if cleaned, ok := cleanEmpty(out).(map[string]any); ok {
		return cleaned
	}
	return out
}

// resourceItem 是上游 _resource 的 Go 对应物：所有列表项统一结构。
func resourceItem(obj map[string]any, kind, status, statusDisplay, summary string, detail map[string]any) map[string]any {
	meta := jmap(obj["metadata"])
	labels, annotations := jmap(meta["labels"]), jmap(meta["annotations"])
	if detail == nil {
		detail = map[string]any{}
	}
	return map[string]any{
		"kind": kind, "name": jstr(meta, "name"), "namespace": jstr(meta, "namespace"),
		"labels": labels, "annotations": annotations,
		"created_at": jstr(meta, "creationTimestamp"), "uid": jstr(meta, "uid"),
		"status": status, "status_display": statusDisplay, "summary": summary,
		"detail": detail, "yaml_summary": manifestOf(obj, kind),
	}
}

// emptyItem 对应上游 _empty_resource（镜像这类非 K8s 原生对象）。
func emptyItem(kind, name, namespace, uid, status, display, summary string, detail map[string]any) map[string]any {
	return map[string]any{
		"kind": kind, "name": name, "namespace": namespace, "labels": map[string]any{},
		"annotations": map[string]any{}, "created_at": "", "uid": uid,
		"status": status, "status_display": display, "summary": summary,
		"detail": detail,
		"yaml_summary": map[string]any{
			"apiVersion": "node.status/v1", "kind": kind,
			"metadata": map[string]any{"name": name, "namespace": namespace},
		},
	}
}

func formatBytes(v int64) string {
	switch {
	case v >= 1<<30:
		return fmt.Sprintf("%.2f GiB", float64(v)/float64(1<<30))
	case v >= 1<<20:
		return fmt.Sprintf("%.2f MiB", float64(v)/float64(1<<20))
	case v >= 1<<10:
		return fmt.Sprintf("%.2f KiB", float64(v)/float64(1<<10))
	}
	return fmt.Sprintf("%d B", v)
}

// resourceObjects 按 resource 读取并装配全部条目。每个 API 组失败时按上游口径降级：
// 可选组（HPA/PDB/RBAC）失败忽略，主组失败则整页报错，避免给出误导性的空列表。
func resourceObjects(r *k8sREST, resource, namespace string) ([]map[string]any, error) {
	items := make([]map[string]any, 0)
	ns := func(group, namespaced, all string) string { return group + nsPath(namespace, namespaced, all) }
	switch resource {
	case "namespaces":
		rows, err := r.list("/api/v1/namespaces")
		if err != nil {
			return nil, err
		}
		for _, obj := range rows {
			status := jstr(jmap(obj["status"]), "phase")
			if status == "" {
				status = "Unknown"
			}
			items = append(items, resourceItem(obj, "Namespace", status, status,
				fmt.Sprintf("%d 个标签", len(jmap(jmap(obj["metadata"])["labels"]))),
				map[string]any{"conditions": conditionsOf(jmap(obj["status"]))}))
		}
	case "nodes":
		rows, err := r.list("/api/v1/nodes")
		if err != nil {
			return nil, err
		}
		for _, obj := range rows {
			statusObj, info := jmap(obj["status"]), jmap(jmap(obj["status"])["nodeInfo"])
			ready := "NotReady"
			for _, c := range conditionsOf(statusObj) {
				if c["type"] == "Ready" && c["status"] == "True" {
					ready = "Ready"
				}
			}
			ip := ""
			for _, raw := range jarr(statusObj, "addresses") {
				a := jmap(raw)
				if jstr(a, "type") == "InternalIP" {
					ip = jstr(a, "address")
				}
			}
			display := "不可用"
			if ready == "Ready" {
				display = "可用"
			}
			items = append(items, resourceItem(obj, "Node", ready, display,
				fmt.Sprintf("%s / %s", orDash(ip), orDash(jstr(info, "containerRuntimeVersion"))),
				map[string]any{
					"internal_ip": ip, "kubelet_version": jstr(info, "kubeletVersion"),
					"runtime_version": jstr(info, "containerRuntimeVersion"),
					"os_image": jstr(info, "osImage"), "architecture": jstr(info, "architecture"),
					"conditions": conditionsOf(statusObj),
				}))
		}
	case "images":
		rows, err := r.list("/api/v1/nodes")
		if err != nil {
			return nil, err
		}
		for _, node := range rows {
			nodeName := jstr(jmap(node["metadata"]), "name")
			for _, raw := range jarr(jmap(node["status"]), "images") {
				image := jmap(raw)
				names := jstrings(jarr(image, "names"))
				if len(names) == 0 {
					names = []string{"<none>"}
				}
				size := jnum(image, "sizeBytes")
				items = append(items, emptyItem("Image", names[0], "", nodeName+":"+names[0],
					"Cached", "已缓存", fmt.Sprintf("%s / %s", nodeName, formatBytes(size)),
					map[string]any{
						"node_name": nodeName, "image": names[0], "aliases": names,
						"alias_count": len(names), "size_bytes": size, "size": formatBytes(size),
					}))
			}
		}
		sort.SliceStable(items, func(i, j int) bool {
			a, b := items[i]["detail"].(map[string]any), items[j]["detail"].(map[string]any)
			if jstr(a, "node_name") == jstr(b, "node_name") {
				return fmt.Sprint(items[i]["name"]) < fmt.Sprint(items[j]["name"])
			}
			return jstr(a, "node_name") < jstr(b, "node_name")
		})
	case "pods":
		rows, err := r.list(ns("", "/pods", "/api/v1/pods"))
		if err != nil {
			return nil, err
		}
		for _, obj := range rows {
			statusObj, spec := jmap(obj["status"]), jmap(obj["spec"])
			restarts := int64(0)
			for _, raw := range jarr(statusObj, "containerStatuses") {
				restarts += jnum(jmap(raw), "restartCount")
			}
			containers := make([]string, 0)
			for _, raw := range jarr(spec, "containers") {
				containers = append(containers, jstr(jmap(raw), "name"))
			}
			phase := jstr(statusObj, "phase")
			if phase == "" {
				phase = "Unknown"
			}
			items = append(items, resourceItem(obj, "Pod", phase, phase,
				fmt.Sprintf("%s / 重启 %d 次", orDash(jstr(statusObj, "podIP")), restarts),
				map[string]any{
					"pod_ip": jstr(statusObj, "podIP"), "node_name": jstr(spec, "nodeName"),
					"containers": containers, "restart_count": restarts,
					"conditions": conditionsOf(statusObj),
				}))
		}
	case "workloads":
		var err error
		items, err = workloadObjects(r, ns, namespace)
		if err != nil {
			return nil, err
		}
	case "network":
		var err error
		items, err = networkObjects(r, ns, namespace)
		if err != nil {
			return nil, err
		}
	case "configs":
		var err error
		items, err = configObjects(r, ns, namespace)
		if err != nil {
			return nil, err
		}
	case "storage":
		var err error
		items, err = storageObjects(r, ns, namespace)
		if err != nil {
			return nil, err
		}
	case "events":
		rows, err := r.list(ns("", "/events", "/api/v1/events"))
		if err != nil {
			return nil, err
		}
		for _, obj := range rows {
			involved := jmap(obj["involvedObject"])
			reason := jstr(obj, "reason")
			items = append(items, resourceItem(obj, "Event", reason, reason,
				fmt.Sprintf("%s/%s / %s", jstr(involved, "kind"), jstr(involved, "name"), reason),
				map[string]any{
					"involved_kind": jstr(involved, "kind"), "involved_name": jstr(involved, "name"),
					"count": jnum(obj, "count"), "message": jstr(obj, "message"),
				}))
		}
	default:
		return nil, fmt.Errorf("未知的资源类别：%s", resource)
	}
	return items, nil
}

func orDash(v string) string {
	if strings.TrimSpace(v) == "" {
		return "-"
	}
	return v
}

func workloadObjects(r *k8sREST, ns func(string, string, string) string, namespace string) ([]map[string]any, error) {
	items := make([]map[string]any, 0)
	apps := "/apis/apps/v1"
	for _, kind := range []string{"deployments", "statefulsets", "daemonsets"} {
		rows, err := r.list(ns(apps, "/"+kind, "/"+kind))
		if err != nil {
			return nil, err
		}
		for _, obj := range rows {
			statusObj, spec := jmap(obj["status"]), jmap(obj["spec"])
			var desired, ready, total int64
			var detail map[string]any
			switch kind {
			case "deployments":
				desired, ready = jnum(spec, "replicas"), jnum(statusObj, "readyReplicas")
				detail = map[string]any{"selector": selectorText(spec), "conditions": conditionsOf(statusObj)}
			case "statefulsets":
				desired, ready = jnum(spec, "replicas"), jnum(statusObj, "readyReplicas")
				detail = map[string]any{"conditions": conditionsOf(statusObj)}
			default:
				desired, ready = jnum(statusObj, "desiredNumberScheduled"), jnum(statusObj, "numberReady")
				detail = map[string]any{"conditions": conditionsOf(statusObj)}
			}
			status := "Ready"
			if ready != desired {
				status = "Updating"
			}
			label := fmt.Sprintf("%d/%d", ready, desired)
			summary := "副本 " + label
			if kind == "daemonsets" {
				summary = "节点 " + label
			}
			total = desired
			_ = total
			items = append(items, resourceItem(obj, titleKind(kind), status, label, summary, detail))
		}
	}
	batchGroup := "/apis/batch/v1"
	for _, kind := range []string{"jobs", "cronjobs"} {
		rows, err := r.list(ns(batchGroup, "/"+kind, "/"+kind))
		if err != nil {
			return nil, err
		}
		for _, obj := range rows {
			statusObj, spec := jmap(obj["status"]), jmap(obj["spec"])
			if kind == "jobs" {
				succeeded, failed := jnum(statusObj, "succeeded"), jnum(statusObj, "failed")
				status := "Running"
				if failed > 0 {
					status = "Failed"
				} else if succeeded > 0 {
					status = "Succeeded"
				}
				items = append(items, resourceItem(obj, "Job", status, status,
					fmt.Sprintf("成功 %d / 失败 %d", succeeded, failed),
					map[string]any{"conditions": conditionsOf(statusObj)}))
			} else {
				suspend := false
				if v, ok := spec["suspend"].(bool); ok {
					suspend = v
				}
				status := "Active"
				if suspend {
					status = "Suspended"
				}
				items = append(items, resourceItem(obj, "CronJob", status, status,
					orDash(jstr(spec, "schedule")),
					map[string]any{"schedule": jstr(spec, "schedule"), "suspend": suspend}))
			}
		}
	}
	// HPA / PDB 是可选 API 组：老集群缺失时静默跳过，与主组失败区别对待。
	if rows, err := r.list(ns("/apis/autoscaling/v2", "/horizontalpodautoscalers", "/horizontalpodautoscalers")); err == nil {
		for _, obj := range rows {
			spec, statusObj := jmap(obj["spec"]), jmap(obj["status"])
			current, desired := jnum(statusObj, "currentReplicas"), jnum(statusObj, "desiredReplicas")
			status := "Ready"
			if current != desired {
				status = "Scaling"
			}
			label := fmt.Sprintf("%d/%d", current, desired)
			target := jmap(spec["scaleTargetRef"])
			items = append(items, resourceItem(obj, "HorizontalPodAutoscaler", status, label,
				fmt.Sprintf("副本 %s / 范围 %d-%d", label, jnum(spec, "minReplicas"), jnum(spec, "maxReplicas")),
				map[string]any{
					"target_kind": jstr(target, "kind"), "target_name": jstr(target, "name"),
					"min_replicas": jnum(spec, "minReplicas"), "max_replicas": jnum(spec, "maxReplicas"),
					"current_replicas": current, "desired_replicas": desired,
					"conditions": conditionsOf(statusObj),
				}))
		}
	}
	if rows, err := r.list(ns("/apis/policy/v1", "/poddisruptionbudgets", "/poddisruptionbudgets")); err == nil {
		for _, obj := range rows {
			spec, statusObj := jmap(obj["spec"]), jmap(obj["status"])
			allowed := jnum(statusObj, "disruptionsAllowed")
			status := "Limited"
			if allowed > 0 {
				status = "Ready"
			}
			items = append(items, resourceItem(obj, "PodDisruptionBudget", status,
				fmt.Sprintf("允许 %d", allowed),
				fmt.Sprintf("健康 %d/%d / 可驱逐 %d", jnum(statusObj, "currentHealthy"), jnum(statusObj, "expectedPods"), allowed),
				map[string]any{
					"disruptions_allowed": allowed, "current_healthy": jnum(statusObj, "currentHealthy"),
					"desired_healthy": jnum(statusObj, "desiredHealthy"), "expected_pods": jnum(statusObj, "expectedPods"),
					"selector": selectorText(spec), "conditions": conditionsOf(statusObj),
				}))
		}
	}
	return items, nil
}

func titleKind(plural string) string {
	switch plural {
	case "deployments":
		return "Deployment"
	case "statefulsets":
		return "StatefulSet"
	case "daemonsets":
		return "DaemonSet"
	}
	return plural
}

func networkObjects(r *k8sREST, ns func(string, string, string) string, namespace string) ([]map[string]any, error) {
	items := make([]map[string]any, 0)
	rows, err := r.list(ns("", "/services", "/api/v1/services"))
	if err != nil {
		return nil, err
	}
	for _, obj := range rows {
		spec := jmap(obj["spec"])
		ports := make([]string, 0)
		for _, raw := range jarr(spec, "ports") {
			p := jmap(raw)
			ports = append(ports, fmt.Sprintf("%d:%v/%s", jnum(p, "port"), p["targetPort"], jstr(p, "protocol")))
		}
		svcType := jstr(spec, "type")
		if svcType == "" {
			svcType = "Service"
		}
		items = append(items, resourceItem(obj, "Service", svcType, svcType,
			fmt.Sprintf("%s / %s", orDash(jstr(spec, "clusterIP")), orDash(strings.Join(ports, ", "))),
			map[string]any{"cluster_ip": jstr(spec, "clusterIP"), "ports": ports, "selector": jmap(spec["selector"])}))
	}
	rows, err = r.list(ns("/apis/networking.k8s.io/v1", "/ingresses", "/ingresses"))
	if err != nil {
		return nil, err
	}
	for _, obj := range rows {
		spec := jmap(obj["spec"])
		hosts := make([]string, 0)
		for _, raw := range jarr(spec, "rules") {
			if h := jstr(jmap(raw), "host"); h != "" {
				hosts = append(hosts, h)
			}
		}
		items = append(items, resourceItem(obj, "Ingress", "Configured", "已配置",
			orDash(strings.Join(hosts, ", ")),
			map[string]any{"hosts": hosts, "class_name": jstr(spec, "ingressClassName")}))
	}
	return items, nil
}

func configObjects(r *k8sREST, ns func(string, string, string) string, namespace string) ([]map[string]any, error) {
	items := make([]map[string]any, 0)
	rows, err := r.list(ns("", "/configmaps", "/api/v1/configmaps"))
	if err != nil {
		return nil, err
	}
	for _, obj := range rows {
		data := jmap(obj["data"])
		keys := make([]string, 0, len(data))
		for k := range data {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		items = append(items, resourceItem(obj, "ConfigMap", "Configured", "已配置",
			fmt.Sprintf("%d 个键", len(data)),
			map[string]any{"key_count": len(data), "keys": keys, "data": data}))
	}
	rows, err = r.list(ns("", "/secrets", "/api/v1/secrets"))
	if err != nil {
		return nil, err
	}
	for _, obj := range rows {
		data := jmap(obj["data"])
		keys := make([]string, 0, len(data))
		for k := range data {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		secretType := jstr(obj, "type")
		if secretType == "" {
			secretType = "Opaque"
		}
		// Secret 值一律不外泄；reveal 动作单独鉴权并写审计（B3）。
		items = append(items, resourceItem(obj, "Secret", "Configured", "已配置",
			fmt.Sprintf("%s / %d 个键", secretType, len(data)),
			map[string]any{"type": secretType, "key_count": len(data), "keys": keys, "values_hidden": true}))
	}
	// RBAC 为可选组，失败静默降级（与上游 try/except 同口径）。
	if rows, err := r.list(ns("", "/serviceaccounts", "/api/v1/serviceaccounts")); err == nil {
		for _, obj := range rows {
			secrets := jstrings(jarr(obj, "secrets"))
			names := make([]string, 0, len(secrets))
			for _, raw := range secrets {
				names = append(names, jstr(jmap(raw), "name"))
			}
			items = append(items, resourceItem(obj, "ServiceAccount", "Configured", "已配置",
				fmt.Sprintf("%d 个 Secret 引用", len(names)),
				map[string]any{"secret_count": len(names), "secrets": names}))
		}
	}
	rbac := "/apis/rbac.authorization.k8s.io/v1"
	if rows, err := r.list(ns(rbac, "/roles", "/roles")); err == nil {
		for _, obj := range rows {
			rules := jarr(obj, "rules")
			items = append(items, resourceItem(obj, "Role", "Configured", "已配置",
				fmt.Sprintf("%d 条规则", len(rules)),
				map[string]any{"rule_count": len(rules), "rules": rules}))
		}
	}
	if rows, err := r.list(ns(rbac, "/rolebindings", "/rolebindings")); err == nil {
		for _, obj := range rows {
			subjects := jarr(obj, "subjects")
			ref := jmap(obj["roleRef"])
			items = append(items, resourceItem(obj, "RoleBinding", "Configured", "已配置",
				fmt.Sprintf("%s/%s / %d 个主体", jstr(ref, "kind"), jstr(ref, "name"), len(subjects)),
				map[string]any{"subjects": subjects, "role_ref": ref}))
		}
	}
	if rows, err := r.list(rbac + "/clusterroles"); err == nil {
		for _, obj := range rows {
			rules := jarr(obj, "rules")
			items = append(items, resourceItem(obj, "ClusterRole", "Configured", "已配置",
				fmt.Sprintf("%d 条规则", len(rules)),
				map[string]any{"rule_count": len(rules), "rules": rules}))
		}
	}
	if rows, err := r.list(rbac + "/clusterrolebindings"); err == nil {
		for _, obj := range rows {
			subjects := jarr(obj, "subjects")
			ref := jmap(obj["roleRef"])
			items = append(items, resourceItem(obj, "ClusterRoleBinding", "Configured", "已配置",
				fmt.Sprintf("%s/%s / %d 个主体", jstr(ref, "kind"), jstr(ref, "name"), len(subjects)),
				map[string]any{"subjects": subjects, "role_ref": ref}))
		}
	}
	return items, nil
}

func storageObjects(r *k8sREST, ns func(string, string, string) string, namespace string) ([]map[string]any, error) {
	items := make([]map[string]any, 0)
	rows, err := r.list(ns("", "/persistentvolumeclaims", "/api/v1/persistentvolumeclaims"))
	if err != nil {
		return nil, err
	}
	for _, obj := range rows {
		statusObj, spec := jmap(obj["status"]), jmap(obj["spec"])
		capacity := jstr(jmap(statusObj["capacity"]), "storage")
		phase := jstr(statusObj, "phase")
		if phase == "" {
			phase = "Unknown"
		}
		modes := jstrings(jarr(spec, "accessModes"))
		items = append(items, resourceItem(obj, "PersistentVolumeClaim", phase, phase,
			fmt.Sprintf("%s / %s", orDash(capacity), orDash(jstr(spec, "storageClassName"))),
			map[string]any{"capacity": capacity, "storage_class_name": jstr(spec, "storageClassName"), "access_modes": modes}))
	}
	rows, err = r.list("/api/v1/persistentvolumes")
	if err != nil {
		return nil, err
	}
	for _, obj := range rows {
		spec, statusObj := jmap(obj["spec"]), jmap(obj["status"])
		claim := jmap(spec["claimRef"])
		claimNS := jstr(claim, "namespace")
		if namespace != "" && claimNS != namespace {
			continue
		}
		phase := jstr(statusObj, "phase")
		if phase == "" {
			phase = "Unknown"
		}
		capacity := jstr(jmap(spec["capacity"]), "storage")
		items = append(items, resourceItem(obj, "PersistentVolume", phase, phase,
			fmt.Sprintf("%s / %s", orDash(capacity), orDash(jstr(claim, "name"))),
			map[string]any{"capacity": capacity, "claim": jstr(claim, "name"), "claim_namespace": claimNS,
				"reclaim_policy": jstr(spec, "persistentVolumeReclaimPolicy"), "access_modes": jstrings(jarr(spec, "accessModes"))}))
	}
	if rows, err := r.list("/apis/storage.k8s.io/v1/storageclasses"); err == nil {
		for _, obj := range rows {
			items = append(items, resourceItem(obj, "StorageClass", "Configured", "已配置",
				orDash(jstr(obj, "provisioner")),
				map[string]any{
					"provisioner": jstr(obj, "provisioner"),
					"reclaim_policy": jstr(obj, "reclaimPolicy"),
					"volume_binding_mode": jstr(obj, "volumeBindingMode"),
				}))
		}
	}
	return items, nil
}

// attachEvents 为 Pod/工作负载/网络/配置/存储条目附加关联事件，对齐上游 EVENT_ATTACH_RESOURCES。
func attachEvents(r *k8sREST, items []map[string]any, namespace, resource string) {
	if !eventAttachResources[resource] {
		return
	}
	events, err := r.list(nsPath(namespace, "/events", "/api/v1/events"))
	if err != nil {
		return
	}
	for _, item := range items {
		name, ns := fmt.Sprint(item["name"]), fmt.Sprint(item["namespace"])
		matched := make([]map[string]any, 0)
		for _, ev := range events {
			involved := jmap(ev["involvedObject"])
			if jstr(involved, "name") == name && (ns == "" || jstr(involved, "namespace") == ns) {
				matched = append(matched, map[string]any{
					"reason": jstr(ev, "reason"), "message": jstr(ev, "message"),
					"type": jstr(ev, "type"), "count": jnum(ev, "count"),
					"last_timestamp": jstr(ev, "lastTimestamp"),
				})
			}
		}
		detail := jmap(item["detail"])
		detail["events"] = matched
		item["detail"] = detail
	}
}

func matchesResource(item map[string]any, q, status, kind string) bool {
	lower := strings.ToLower(q)
	if lower != "" {
		haystack := strings.ToLower(fmt.Sprint(item["name"]) + " " + fmt.Sprint(item["namespace"]) + " " +
			fmt.Sprint(item["kind"]) + " " + fmt.Sprint(item["summary"]) + " " + fmt.Sprint(item["detail"]))
		if !strings.Contains(haystack, lower) {
			return false
		}
	}
	if status != "" && fmt.Sprint(item["status"]) != status {
		return false
	}
	if kind != "" && !strings.EqualFold(fmt.Sprint(item["kind"]), kind) {
		return false
	}
	return true
}

// ResourceList 返回与上游 _paginate 等价的分页结构，并额外带 page/size 方便底座前端翻页。
func ResourceList(q ResourceQuery) (map[string]any, error) {
	if !resourceGroups[q.Resource] {
		return nil, fmt.Errorf("未知的资源类别：%s", q.Resource)
	}
	r, err := newK8sRESTForCluster(q.ClusterID)
	if err != nil {
		return nil, err
	}
	items, err := resourceObjects(r, q.Resource, q.Namespace)
	if err != nil {
		return nil, err
	}
	if q.Resource != "events" {
		attachEvents(r, items, q.Namespace, q.Resource)
	}
	filtered := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if q.Namespace != "" {
			ns := fmt.Sprint(item["namespace"])
			if ns != "" && ns != q.Namespace {
				continue
			}
		}
		if matchesResource(item, q.Q, q.Status, q.Kind) {
			filtered = append(filtered, item)
		}
	}
	page := q.Page
	if page < 1 {
		page = 1
	}
	const size = 10
	start := (page - 1) * size
	end := start + size
	if start > len(filtered) {
		start = len(filtered)
	}
	if end > len(filtered) {
		end = len(filtered)
	}
	return map[string]any{
		"count": len(filtered), "results": filtered[start:end],
		"list": filtered[start:end], "total": len(filtered),
		"page": page, "size": size,
	}, nil
}

// NamespaceOptions 供资源页命名空间下拉框；返回全部 Namespace 名称（上游 namespace-options）。
func NamespaceOptions(clusterID int64) ([]string, error) {
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return nil, err
	}
	rows, err := r.list("/api/v1/namespaces")
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, obj := range rows {
		if name := jstr(jmap(obj["metadata"]), "name"); name != "" {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out, nil
}

// ResourceItem 读单个对象（详情抽屉的 YAML 编辑回填）。
func ResourceItem(clusterID int64, apiVersion, kind, namespace, name string) (map[string]any, error) {
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return nil, err
	}
	path, err := objectPath(apiVersion, kind, namespace, name, "")
	if err != nil {
		return nil, err
	}
	var obj map[string]any
	if err := r.do(http.MethodGet, path, nil, &obj); err != nil {
		return nil, err
	}
	return obj, nil
}

// apiVersion/kind → REST 路径。只放行已知类型，避免把用户输入的路径片段拼进 URL。
var kindPaths = map[string]struct{ group, plural string; namespaced bool }{
	"Namespace": {"", "namespaces", false}, "Node": {"", "nodes", false},
	"Pod": {"", "pods", true}, "Service": {"", "services", true},
	"ConfigMap": {"", "configmaps", true}, "Secret": {"", "secrets", true},
	"ServiceAccount": {"", "serviceaccounts", true}, "PersistentVolumeClaim": {"", "persistentvolumeclaims", true},
	"PersistentVolume": {"", "persistentvolumes", false},
	"Deployment": {"/apis/apps/v1", "deployments", true},
	"StatefulSet": {"/apis/apps/v1", "statefulsets", true},
	"DaemonSet": {"/apis/apps/v1", "daemonsets", true},
	"Job": {"/apis/batch/v1", "jobs", true}, "CronJob": {"/apis/batch/v1", "cronjobs", true},
	"HorizontalPodAutoscaler": {"/apis/autoscaling/v2", "horizontalpodautoscalers", true},
	"PodDisruptionBudget": {"/apis/policy/v1", "poddisruptionbudgets", true},
	"Ingress": {"/apis/networking.k8s.io/v1", "ingresses", true},
	"Role": {"/apis/rbac.authorization.k8s.io/v1", "roles", true},
	"RoleBinding": {"/apis/rbac.authorization.k8s.io/v1", "rolebindings", true},
	"ClusterRole": {"/apis/rbac.authorization.k8s.io/v1", "clusterroles", false},
	"ClusterRoleBinding": {"/apis/rbac.authorization.k8s.io/v1", "clusterrolebindings", false},
	"StorageClass": {"/apis/storage.k8s.io/v1", "storageclasses", false},
}

func objectPath(apiVersion, kind, namespace, name, subresource string) (string, error) {
	spec, ok := kindPaths[kind]
	if !ok {
		return "", fmt.Errorf("不支持的资源类型：%s", kind)
	}
	if strings.ContainsAny(name, "/?") || strings.ContainsAny(namespace, "/?") {
		return "", errors.New("资源名称包含非法字符")
	}
	// group 为空代表 core/v1；必须显式补 /api/v1，否则会拼出 /namespaces/... 的无效路径。
	base := spec.group
	if base == "" {
		base = "/api/v1"
	}
	if spec.namespaced {
		if namespace == "" {
			return "", fmt.Errorf("%s 是命名空间级资源，请指定 namespace", kind)
		}
		base += "/namespaces/" + namespace
	}
	base += "/" + spec.plural + "/" + name
	if subresource != "" {
		base += "/" + subresource
	}
	return base, nil
}

// ResourceAction 实现上游八类动作。返回 message 供前端提示，detail 带执行结果。
func ResourceAction(clusterID int64, action string, data map[string]any) (map[string]any, error) {
	kind, namespace, name := strings.TrimSpace(jstr(data, "kind")), strings.TrimSpace(jstr(data, "namespace")), strings.TrimSpace(jstr(data, "name"))
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return nil, err
	}
	switch action {
	case "cordon", "uncordon":
		path, err := objectPath("", "Node", "", name, "")
		if err != nil {
			return nil, err
		}
		body := map[string]any{"spec": map[string]any{"unschedulable": action == "cordon"}}
		if err := r.do(http.MethodPatch, path, body, &map[string]any{}); err != nil {
			return nil, err
		}
		msg := "节点已标记为不可调度"
		if action == "uncordon" {
			msg = "节点已恢复调度"
		}
		return map[string]any{"message": msg, "action": action}, nil
	case "drain":
		path, err := objectPath("", "Node", "", name, "")
		if err != nil {
			return nil, err
		}
		_ = r.do(http.MethodPatch, path, map[string]any{"spec": map[string]any{"unschedulable": true}}, &map[string]any{})
		pods, err := r.list("/api/v1/nodes/" + name + "/proxy/api/v1/pods")
		count := 0
		if err == nil {
			for _, pod := range pods {
				pns, pname := jstr(jmap(pod["metadata"]), "namespace"), jstr(jmap(pod["metadata"]), "name")
				if pns == "" || pname == "" {
					continue
				}
				if err := r.do(http.MethodDelete, "/api/v1/namespaces/"+pns+"/pods/"+pname, nil, nil); err == nil {
					count++
				}
			}
		}
		return map[string]any{"message": fmt.Sprintf("节点已排空，驱逐 Pod %d 个", count), "action": action, "pods_drained": count}, nil
	case "scale":
		path, err := objectPath("", kind, namespace, name, "scale")
		if err != nil {
			return nil, err
		}
		replicas := jnum(data, "replicas")
		if replicas < 0 {
			return nil, errors.New("副本数不能小于 0")
		}
		if err := r.do(http.MethodPatch, path, map[string]any{"spec": map[string]any{"replicas": replicas}}, &map[string]any{}); err != nil {
			return nil, err
		}
		return map[string]any{"message": fmt.Sprintf("已扩缩容到 %d 个副本", replicas), "action": action, "replicas": replicas}, nil
	case "restart":
		if kind != "Deployment" && kind != "StatefulSet" && kind != "DaemonSet" {
			return nil, errors.New("重启动作仅支持 Deployment / StatefulSet / DaemonSet")
		}
		path, err := objectPath("", kind, namespace, name, "")
		if err != nil {
			return nil, err
		}
		body := map[string]any{"spec": map[string]any{"template": map[string]any{"metadata": map[string]any{
			"annotations": map[string]any{"kubectl.kubernetes.io/restartedAt": time.Now().UTC().Format(time.RFC3339)},
		}}}}
		if err := r.do(http.MethodPatch, path, body, &map[string]any{}); err != nil {
			return nil, err
		}
		return map[string]any{"message": "已触发滚动重启", "action": action}, nil
	case "suspend":
		if kind != "CronJob" {
			return nil, errors.New("暂停动作仅支持 CronJob")
		}
		path, err := objectPath("", kind, namespace, name, "")
		if err != nil {
			return nil, err
		}
		suspend := true
		if v, ok := data["suspend"].(bool); ok {
			suspend = v
		}
		if err := r.do(http.MethodPatch, path, map[string]any{"spec": map[string]any{"suspend": suspend}}, &map[string]any{}); err != nil {
			return nil, err
		}
		msg := "定时任务已暂停"
		if !suspend {
			msg = "定时任务已恢复"
		}
		return map[string]any{"message": msg, "action": action}, nil
	case "trigger":
		// 手动触发：按 jobTemplate 创建一个临时 Job（带时间戳后缀，不覆盖既有对象）。
		path, err := objectPath("", "CronJob", namespace, name, "")
		if err != nil {
			return nil, err
		}
		var cron map[string]any
		if err := r.do(http.MethodGet, path, nil, &cron); err != nil {
			return nil, err
		}
		template := jmap(jmap(cron["spec"])["jobTemplate"])
		job := map[string]any{
			"apiVersion": "batch/v1", "kind": "Job",
			"metadata": map[string]any{
				"name": name + "-manual-" + strings.ToLower(time.Now().UTC().Format("150405")),
				"namespace": namespace,
				"labels": map[string]any{"k8smanager/manual-trigger": "true"},
			},
			"spec": template["spec"],
		}
		if err := r.do(http.MethodPost, "/apis/batch/v1/namespaces/"+namespace+"/jobs", job, &map[string]any{}); err != nil {
			return nil, err
		}
		return map[string]any{"message": "已手动触发定时任务", "action": action}, nil
	case "reveal":
		if kind != "Secret" {
			return nil, errors.New("查看动作仅支持 Secret")
		}
		path, err := objectPath("", kind, namespace, name, "")
		if err != nil {
			return nil, err
		}
		var secret map[string]any
		if err := r.do(http.MethodGet, path, nil, &secret); err != nil {
			return nil, err
		}
		values := map[string]string{}
		for key, raw := range jmap(secret["data"]) {
			if encoded, ok := raw.(string); ok {
				if decoded, err := base64.StdEncoding.DecodeString(encoded); err == nil {
					values[key] = string(decoded)
				}
			}
		}
		writeK8sAudit(clusterID, "secret_reveal", fmt.Sprintf("%s/%s", namespace, name), data)
		recordSecretAccess(clusterID, namespace, name)
		return map[string]any{"message": "已读取 Secret 内容（本次访问已记入审计）", "action": action, "values": values}, nil
	case "delete":
		path, err := objectPath("", kind, namespace, name, "")
		if err != nil {
			return nil, err
		}
		if err := r.do(http.MethodDelete, path, nil, nil); err != nil {
			return nil, err
		}
		writeK8sAudit(clusterID, "resource_delete", fmt.Sprintf("%s/%s/%s", kind, namespace, name), data)
		return map[string]any{"message": "资源已删除", "action": action}, nil
	}
	return nil, fmt.Errorf("不支持的资源动作：%s", action)
}

// ResourceCreate / ResourcePatch / ResourceDelete 对应上游单对象的 create/patch/delete。
func ResourceCreate(clusterID int64, manifest map[string]any) (map[string]any, error) {
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return nil, err
	}
	kind := jstr(manifest, "kind")
	spec, ok := kindPaths[kind]
	if !ok {
		return nil, fmt.Errorf("不支持创建的资源类型：%s", kind)
	}
	namespace := jstr(jmap(manifest["metadata"]), "namespace")
	path := spec.group
	if spec.namespaced {
		if namespace == "" {
			namespace = "default"
			meta := jmap(manifest["metadata"])
			meta["namespace"] = namespace
			manifest["metadata"] = meta
		}
		path += "/namespaces/" + namespace
	}
	path += "/" + spec.plural
	var created map[string]any
	if err := r.do(http.MethodPost, path, manifest, &created); err != nil {
		return nil, err
	}
	writeK8sAudit(clusterID, "resource_create", fmt.Sprintf("%s/%s", kind, jstr(jmap(created["metadata"]), "name")), manifest)
	return created, nil
}

func ResourcePatch(clusterID int64, manifest map[string]any) (map[string]any, error) {
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return nil, err
	}
	kind := jstr(manifest, "kind")
	meta := jmap(manifest["metadata"])
	path, err := objectPath(jstr(manifest, "apiVersion"), kind, jstr(meta, "namespace"), jstr(meta, "name"), "")
	if err != nil {
		return nil, err
	}
	var patched map[string]any
	if err := r.do(http.MethodPatch, path, manifest, &patched); err != nil {
		return nil, err
	}
	writeK8sAudit(clusterID, "resource_update", fmt.Sprintf("%s/%s", kind, jstr(meta, "name")), manifest)
	return patched, nil
}

// PodLogs 对齐上游 logs/pods：非流式读取最后 tail 行，容器可指定。
func PodLogs(clusterID int64, namespace, pod, container string, tail int64) (string, error) {
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return "", err
	}
	if namespace == "" || pod == "" || strings.ContainsAny(namespace, "/?") || strings.ContainsAny(pod, "/?") {
		return "", errors.New("请指定合法的 namespace 与 Pod 名称")
	}
	if tail < 1 || tail > 5000 {
		tail = 200
	}
	path := "/api/v1/namespaces/" + namespace + "/pods/" + pod + "/log?tailLines=" + strconv.FormatInt(tail, 10)
	if container != "" {
		path += "&container=" + container
	}
	return r.text(path)
}
