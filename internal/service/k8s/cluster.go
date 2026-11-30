// Package k8s —— 集群档案服务层：CRUD / 连通检测 / 证书，B 层行为等价实现。
// 唯一写入口：本文件的函数（API 层不得直接调用 clusterDB）。
package k8s

import (
	"sort"
	"strings"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

const credentialMask = "********"

var statusLabels = map[string]string{
	"available": "可用", "configured": "已配置", "deploying": "部署中",
	"unconfigured": "未配置", "unavailable": "不可用", "disabled": "已禁用", "destroyed": "已销毁",
}
var authTypeLabels = map[string]string{
	"kubeconfig": "KubeConfig", "token": "ServiceAccount Token", "certificate": "Client Certificate",
}
var originLabels = map[string]string{"imported": "导入", "deployed": "平台部署"}

// EnsureNotDeploying / EnsureNotDestroyed 的中文文案逐字沿用 views.py:34-54。
func ensureNotDestroyed(c *Cluster) error {
	if c.Status == "destroyed" {
		return stateError("该集群已被平台清理，节点上不再有 Kubernetes 组件，请直接重新部署。")
	}
	return nil
}

func ensureNotDeploying(c *Cluster) error {
	if c.Status == "deploying" {
		return stateError("集群仍在部署中，暂不能执行该操作。")
	}
	return ensureNotDestroyed(c)
}

func clusterPayload(c *Cluster, cred *Credential) map[string]any {
	has := cred != nil && cred.EncryptedKubeconfig != ""
	source, fingerprint, rotated := "", "", ""
	if cred != nil {
		source = cred.SourcePath
		if len(cred.Fingerprint) > 12 {
			fingerprint = cred.Fingerprint[:12]
		} else {
			fingerprint = cred.Fingerprint
		}
		rotated = cred.RotatedAt
	}
	return map[string]any{
		"id": c.ID, "organization": c.OrganizationID, "name": c.Name, "slug": c.Slug,
		"origin": c.Origin, "origin_display": originLabels[c.Origin],
		"cluster_name": c.ClusterName, "context_name": c.ContextName, "user_name": c.UserName,
		"api_server": c.APIServer, "public_api_server": c.PublicAPIServer,
		"internal_api_server": c.InternalAPIServer, "api_server_vip": c.APIServerVIP,
		"lb_mode": c.LBMode, "auth_type": c.AuthType, "auth_type_display": authTypeLabels[c.AuthType],
		"has_kubeconfig": has, "credential_source_path": source,
		"credential_fingerprint": fingerprint, "credential_rotated_at": rotated,
		"kube_version": c.KubeVersion, "runtime_version": c.RuntimeVersion,
		"network_plugin": c.NetworkPlugin, "node_count": c.NodeCount,
		"status": c.Status, "status_display": statusLabels[c.Status],
		"last_test_status": c.LastTestStatus, "last_test_message": c.LastTestMessage,
		"last_tested_at": c.LastTestedAt, "last_synced_at": c.LastSyncedAt,
		"remark": c.Remark, "created_at": c.CreatedAt, "updated_at": c.UpdatedAt,
	}
}

func getClusterWithCredential(id int64) (*Cluster, *Credential, error) {
	c, err := clusterDB.GetCluster(id)
	if err != nil || c == nil {
		if err == nil {
			err = notFound("该集群不存在。")
		}
		return nil, nil, err
	}
	cred, err := clusterDB.GetCredential(id)
	return c, cred, err
}

// ClusterList 支持 q（ILIKE 多字段）与 status 过滤，分页/排序与参照侧一致。
func ClusterList(q ClusterQuery) (*service.Page, error) {
	rows, total, err := clusterDB.ListClusters(q)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for i := range rows {
		cred, err := clusterDB.GetCredential(rows[i].ID)
		if err != nil {
			return nil, err
		}
		out = append(out, clusterPayload(&rows[i], cred))
	}
	page, size := q.Page, q.Size
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 10
	}
	return &service.Page{List: out, Total: total, PageV: page, Size: size}, nil
}

// ClusterGet GET 单个集群。
func ClusterGet(id int64) (map[string]any, error) {
	c, cred, err := getClusterWithCredential(id)
	if err != nil {
		return nil, err
	}
	return clusterPayload(c, cred), nil
}

// saveKubeconfig 把 kubeconfig 与其中的证书材料分别加密落库（serializers.py:83-102）。
func saveKubeconfig(c *Cluster, raw string) error {
	if raw == "" || raw == credentialMask {
		return nil
	}
	meta, err := ParseKubeconfigText(raw)
	if err != nil {
		return paramError("KubeConfig 解析失败：" + err.Error())
	}
	cipher, err := CipherFromEnv()
	if err != nil {
		return err
	}
	cred := &Credential{
		ClusterID: c.ID, EncryptedKubeconfig: cipherMustEncrypt(cipher, raw),
		EncryptedClientCertificate: cipherMustEncrypt(cipher, meta.ClientCertificateData),
		EncryptedClientKey: cipherMustEncrypt(cipher, meta.ClientKeyData),
		EncryptedCA: cipherMustEncrypt(cipher, meta.CertificateAuthorityData),
		EncryptedToken: cipherMustEncrypt(cipher, meta.Token),
		Fingerprint: KubeconfigFingerprint(raw), RotatedAt: nowText(),
	}
	old, err := clusterDB.GetCredential(c.ID)
	if err == nil && old != nil {
		cred.SourcePath = old.SourcePath
	}
	return clusterDB.UpsertCredential(cred)
}

func cipherMustEncrypt(cipher *SecretCipher, value string) string {
	token, _ := cipher.Encrypt(value)
	return token
}

// ClusterCreate 落库前先解析 kubeconfig 并回填 api_server 等只读字段（serializers.py:104-126）。
func ClusterCreate(data map[string]any, user service.UserInfo) (map[string]any, error) {
	raw := strOf(data["kubeconfig"])
	c := &Cluster{
		// 组织归属属于 M1（identity/ops），当前底座 UserInfo 没有组织字段，先置 0；
		// 数据范围收敛在 M1 补齐，不在本切片伪造第二份真相。
		OrganizationID: 0, Name: strOf(data["name"]),
		Origin: "imported", LBMode: "none", Status: "configured", AuthType: "kubeconfig",
	}
	if c.Status == "" {
		c.Status = "configured"
	}
	c.APIServer = strOf(data["api_server"])
	c.PublicAPIServer = strOf(data["public_api_server"])
	c.InternalAPIServer = strOf(data["internal_api_server"])
	c.APIServerVIP = strOf(data["api_server_vip"])
	c.AuthType = firstNonEmpty(strOf(data["auth_type"]), "kubeconfig")
	c.KubeVersion = strOf(data["kube_version"])
	c.NetworkPlugin = strOf(data["network_plugin"])
	c.NodeCount = intOf(data["node_count"])
	c.Remark = strOf(data["remark"])
	if status := strOf(data["status"]); status != "" && status != "deploying" {
		c.Status = status
	}
	if raw != "" && raw != credentialMask {
		meta, err := ParseKubeconfigText(raw)
		if err != nil {
			return nil, paramError("KubeConfig 解析失败：" + err.Error())
		}
		if c.APIServer == "" {
			c.APIServer = meta.APIServer
		}
		c.ClusterName, c.ContextName, c.UserName = meta.ClusterName, meta.ContextName, meta.UserName
		c.AuthType = "kubeconfig"
	}
	if c.APIServer == "" {
		return nil, paramError("请填写 API Server，或粘贴可解析的 KubeConfig")
	}
	if err := clusterDB.InsertCluster(c); err != nil {
		return nil, err
	}
	if err := saveKubeconfig(c, raw); err != nil {
		return nil, err
	}
	cred, err := clusterDB.GetCredential(c.ID)
	if err != nil {
		return nil, err
	}
	return clusterPayload(c, cred), nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// ClusterUpdate 只接受 serializer 的可写字段；lb_mode/slug/origin/检测字段一律忽略（C004 权限收敛同理）。
func ClusterUpdate(id int64, data map[string]any, _ service.UserInfo) (map[string]any, error) {
	c, _, err := getClusterWithCredential(id)
	if err != nil {
		return nil, err
	}
	raw := strOf(data["kubeconfig"])
	if raw != "" && raw != credentialMask {
		meta, err := ParseKubeconfigText(raw)
		if err != nil {
			return nil, paramError("KubeConfig 解析失败：" + err.Error())
		}
		if strOf(data["api_server"]) == "" {
			c.APIServer = meta.APIServer
		}
		c.ClusterName, c.ContextName, c.UserName = meta.ClusterName, meta.ContextName, meta.UserName
		c.AuthType = "kubeconfig"
	}
	for key, value := range data {
		switch key {
		case "name":
			c.Name = strOf(value)
		case "api_server":
			if s := strOf(value); s != "" {
				c.APIServer = s
			}
		case "public_api_server":
			c.PublicAPIServer = strOf(value)
		case "internal_api_server":
			c.InternalAPIServer = strOf(value)
		case "api_server_vip":
			c.APIServerVIP = strOf(value)
		case "auth_type":
			if s := strOf(value); s != "" {
				c.AuthType = s
			}
		case "kube_version":
			c.KubeVersion = strOf(value)
		case "runtime_version":
			c.RuntimeVersion = strOf(value)
		case "network_plugin":
			c.NetworkPlugin = strOf(value)
		case "node_count":
			c.NodeCount = intOf(value)
		case "remark":
			c.Remark = strOf(value)
		}
	}
	if err := clusterDB.UpdateCluster(c); err != nil {
		return nil, err
	}
	if err := saveKubeconfig(c, raw); err != nil {
		return nil, err
	}
	return ClusterGet(id)
}

// ClusterDelete 删除集群记录（机器解绑属于 M4，届时在本入口统一编排，保持单一写入口）。
func ClusterDelete(id int64) error { return clusterDB.DeleteCluster(id) }

// markTestResult 持久化最近一次检测结果并追加健康记录（models.py:85-100）。
func markTestResult(c *Cluster, status, message string, latencyMS int64, detail any) error {
	c.LastTestStatus = status
	c.LastTestMessage = truncateMessage(message)
	c.LastTestedAt = nowText()
	if c.Status != "disabled" && c.Status != "destroyed" {
		c.Status = status
	}
	if err := clusterDB.UpdateCluster(c); err != nil {
		return err
	}
	return clusterDB.InsertHealthCheck(&HealthCheck{
		OrganizationID: c.OrganizationID, ClusterID: c.ID, Status: status,
		LatencyMS: latencyMS, Message: message, Detail: jsonText(detail),
	})
}

// TestConnection 复刻 services.test_cluster_connection 的状态与错误文案。
func TestConnection(id int64) (map[string]any, error) {
	c, cred, err := getClusterWithCredential(id)
	if err != nil {
		return nil, err
	}
	if c.Status == "disabled" {
		if err := markTestResult(c, "disabled", "集群已禁用，不能测试连接", 0, map[string]any{}); err != nil {
			return nil, err
		}
		return clusterPayload(c, cred), nil
	}
	if err := ensureNotDeploying(c); err != nil {
		return nil, err
	}
	result, err := ProbeCluster(*c, cred)
	if err != nil {
		if err := markTestResult(c, "unavailable", "连接失败："+TranslateK8sError(err), 0, map[string]any{}); err != nil {
			return nil, err
		}
		return clusterPayload(c, cred), nil
	}
	c.KubeVersion, c.NodeCount = result.KubeVersion, result.NodeCount
	c.RuntimeVersion, c.NetworkPlugin = result.RuntimeVersion, result.NetworkPlugin
	c.LastSyncedAt = nowText()
	if err := markTestResult(c, result.Status, result.Message, result.LatencyMS, result); err != nil {
		return nil, err
	}
	return clusterPayload(c, cred), nil
}

// SyncCluster 复刻 services.sync_cluster_summary：不追加健康记录。
func SyncCluster(id int64) (map[string]any, error) {
	c, cred, err := getClusterWithCredential(id)
	if err != nil {
		return nil, err
	}
	if err := ensureNotDeploying(c); err != nil {
		return nil, err
	}
	result, err := ProbeCluster(*c, cred)
	if err != nil {
		return nil, errcode.Fail(errcode.ErrK8sState, "%s", "连接失败："+TranslateK8sError(err))
	}
	c.KubeVersion, c.NodeCount = result.KubeVersion, result.NodeCount
	c.RuntimeVersion, c.NetworkPlugin = result.RuntimeVersion, result.NetworkPlugin
	c.Status = result.Status
	c.LastSyncedAt, c.LastTestedAt = nowText(), nowText()
	c.LastTestStatus, c.LastTestMessage = result.Status, truncateMessage(result.Message)
	if err := clusterDB.UpdateCluster(c); err != nil {
		return nil, err
	}
	return clusterPayload(c, cred), nil
}

// RevealKubeconfig 是显式查看明文的唯一入口（权限在路由层收敛为两码，差异 C004）。
func RevealKubeconfig(id int64) (map[string]any, error) {
	c, cred, err := getClusterWithCredential(id)
	if err != nil {
		return nil, err
	}
	if err := ensureNotDeploying(c); err != nil {
		return nil, err
	}
	if cred == nil || cred.EncryptedKubeconfig == "" {
		return nil, paramError("集群未配置 kubeconfig 凭据")
	}
	return map[string]any{"kubeconfig": cipherForRead().Decrypt(cred.EncryptedKubeconfig)}, nil
}

// SetStatus 对应 disable/enable 动作；destroyed 集群不允许改状态（views.py:215-231）。
func SetStatus(id int64, status string) (map[string]any, error) {
	c, cred, err := getClusterWithCredential(id)
	if err != nil {
		return nil, err
	}
	if err := ensureNotDestroyed(c); err != nil {
		return nil, err
	}
	c.Status = status
	if err := clusterDB.UpdateCluster(c); err != nil {
		return nil, err
	}
	return clusterPayload(c, cred), nil
}

// ClusterSummary 对应 GET /k8s/clusters/summary/。
func ClusterSummary(q ClusterQuery) (map[string]any, error) {
	rows, _, err := clusterDB.ListClusters(q)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{"available": 0, "disabled": 0, "unavailable": 0, "configured": 0,
		"deploying": 0, "unconfigured": 0, "destroyed": 0}
	credentialCount, nodeCount := 0, int64(0)
	for i := range rows {
		counts[rows[i].Status]++
		nodeCount += rows[i].NodeCount
		cred, err := clusterDB.GetCredential(rows[i].ID)
		if err != nil {
			return nil, err
		}
		if cred != nil && cred.EncryptedKubeconfig != "" {
			credentialCount++
		}
	}
	health, _, err := clusterDB.ListHealthChecks(0, 1, 1)
	if err != nil {
		return nil, err
	}
	checkedAt, message := "", ""
	if len(health) > 0 {
		checkedAt, message = health[0].CheckedAt, health[0].Message
	}
	return map[string]any{
		"total": len(rows), "available": counts["available"], "disabled": counts["disabled"],
		"unavailable": counts["unavailable"], "configured": counts["configured"],
		"deploying": counts["deploying"], "credential_count": credentialCount,
		"node_count": nodeCount, "last_checked_at": checkedAt, "last_check_message": message,
	}, nil
}

// ClusterCertificates 对应 GET /k8s/clusters/certificates/：读不到的排最后，最紧迫的排最前。
func ClusterCertificates(q ClusterQuery) (map[string]any, error) {
	rows, _, err := clusterDB.ListClusters(q)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for i := range rows {
		cred, err := clusterDB.GetCredential(rows[i].ID)
		if err != nil {
			return nil, err
		}
		items = append(items, CertificateSummary(rows[i], cred))
	}
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i]["days_left"], items[j]["days_left"]
		aNil, bNil := a == nil, b == nil
		if aNil != bNil {
			return !aNil
		}
		if aNil {
			return false
		}
		return a.(*int64) != nil && b.(*int64) != nil && *a.(*int64) < *b.(*int64)
	})
	return map[string]any{"generated_at": nowText(), "items": items}, nil
}

// HealthCheckList 对应只读的 cluster-health-checks 资源。
func HealthCheckList(clusterID int64, page, size int) (*service.Page, error) {
	rows, total, err := clusterDB.ListHealthChecks(clusterID, page, size)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, h := range rows {
		out = append(out, map[string]any{
			"id": h.ID, "organization": h.OrganizationID, "cluster": h.ClusterID,
			"status": h.Status, "latency_ms": h.LatencyMS, "message": h.Message,
			"detail": h.Detail, "checked_at": h.CheckedAt,
			"created_at": h.CheckedAt, "updated_at": h.CheckedAt,
		})
	}
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 10
	}
	return &service.Page{List: out, Total: total, PageV: page, Size: size}, nil
}

// normalizeStatus 是留给后续部署模块共用的状态白名单校验。
func normalizeStatus(s string) string {
	s = strings.TrimSpace(s)
	if _, ok := statusLabels[s]; ok {
		return s
	}
	return ""
}
