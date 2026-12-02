// Package k8s —— K8s 域数据模型与持久化接缝（唯一写入口在服务层，见 02-architecture.md）。
package k8s

import (
	"encoding/json"
	"fmt"

)

// Cluster 对齐 k8smanager K8sCluster 模型（ organization 在 PG 里以 organization_id 承载）。
type Cluster struct {
	ID                  int64
	OrganizationID      int64
	Name                string
	Slug                string
	Origin              string
	ClusterName         string
	ContextName         string
	UserName            string
	APIServer           string
	PublicAPIServer     string
	InternalAPIServer   string
	APIServerVIP        string
	LBMode              string
	AuthType            string
	KubeVersion         string
	RuntimeVersion      string
	NetworkPlugin       string
	NodeCount           int64
	Status              string
	LastTestStatus      string
	LastTestMessage     string
	LastTestedAt        string
	LastSyncedAt        string
	Remark              string
	CreatedAt           string
	UpdatedAt           string
}

// Credential 对齐 K8sClusterCredential：所有密文列只存 Fernet token，明文永不落库。
type Credential struct {
	ClusterID                int64
	EncryptedKubeconfig      string
	EncryptedClientCertificate string
	EncryptedClientKey       string
	EncryptedCA              string
	EncryptedToken           string
	SourcePath               string
	Fingerprint              string
	RotatedAt                string
}

// HealthCheck 对齐 K8sClusterHealthCheck。
type HealthCheck struct {
	ID             int64
	OrganizationID int64
	ClusterID      int64
	Status         string
	LatencyMS      int64
	Message        string
	Detail         string // JSON 原文
	CheckedAt      string
}

type ClusterQuery struct {
	Page, Size int
	Q, Status  string
}

// clusterStore 是持久化接缝；测试注入内存实现，生产走 PostgreSQL。
type clusterStore interface {
	ListClusters(ClusterQuery) ([]Cluster, int64, error)
	GetCluster(id int64) (*Cluster, error)
	InsertCluster(*Cluster) error
	UpdateCluster(*Cluster) error
	DeleteCluster(id int64) error
	GetCredential(clusterID int64) (*Credential, error)
	UpsertCredential(*Credential) error
	InsertHealthCheck(*HealthCheck) error
	ListHealthChecks(clusterID int64, page, size int) ([]HealthCheck, int64, error)
}

var clusterDB clusterStore = pgClusterStore{}

// SetClusterStore 仅供测试注入。
func SetClusterStore(s clusterStore) { clusterDB = s }

type pgClusterStore struct{}

const clusterColumns = `id, COALESCE(organization_id, 0) AS organization_id, name, slug, origin, cluster_name,
 context_name, user_name, api_server, public_api_server, internal_api_server, api_server_vip,
 lb_mode, auth_type, kube_version, runtime_version, network_plugin, node_count, status,
 last_test_status, last_test_message, COALESCE(last_tested_at, '') AS last_tested_at, COALESCE(last_synced_at, '') AS last_synced_at,
 COALESCE(remark, '') AS remark, COALESCE(created_at, '') AS created_at, COALESCE(updated_at, '') AS updated_at`

func scanCluster(m map[string]any) Cluster {
	return Cluster{
		ID: intOf(m["id"]), OrganizationID: intOf(m["organization_id"]),
		Name: strOf(m["name"]), Slug: strOf(m["slug"]), Origin: strOf(m["origin"]),
		ClusterName: strOf(m["cluster_name"]), ContextName: strOf(m["context_name"]), UserName: strOf(m["user_name"]),
		APIServer: strOf(m["api_server"]), PublicAPIServer: strOf(m["public_api_server"]),
		InternalAPIServer: strOf(m["internal_api_server"]), APIServerVIP: strOf(m["api_server_vip"]),
		LBMode: strOf(m["lb_mode"]), AuthType: strOf(m["auth_type"]),
		KubeVersion: strOf(m["kube_version"]), RuntimeVersion: strOf(m["runtime_version"]),
		NetworkPlugin: strOf(m["network_plugin"]), NodeCount: intOf(m["node_count"]),
		Status: strOf(m["status"]), LastTestStatus: strOf(m["last_test_status"]),
		LastTestMessage: strOf(m["last_test_message"]), LastTestedAt: strOf(m["last_tested_at"]),
		LastSyncedAt: strOf(m["last_synced_at"]), Remark: strOf(m["remark"]),
		CreatedAt: strOf(m["created_at"]), UpdatedAt: strOf(m["updated_at"]),
	}
}

// availabilityOrder 复刻参照实现的 Case/When 排序：部署中 → 可用 → 已配置 → 未配置 → 不可用 → 禁用 → 其余。
func availabilityOrder(status string) int {
	switch status {
	case "deploying":
		return 0
	case "available":
		return 1
	case "configured":
		return 2
	case "unconfigured":
		return 3
	case "unavailable":
		return 4
	case "disabled":
		return 5
	default:
		return 6
	}
}

func (pgClusterStore) ListClusters(q ClusterQuery) ([]Cluster, int64, error) {
	where := " WHERE 1=1"
	args := []any{}
	if q.Q != "" {
		// 参照侧是 icontains 多字段 OR；PG 用 ILIKE，空串口径在 E005 登记。
		where += ` AND (name ILIKE $1 OR cluster_name ILIKE $1 OR context_name ILIKE $1
			OR user_name ILIKE $1 OR api_server ILIKE $1 OR kube_version ILIKE $1
			OR runtime_version ILIKE $1 OR remark ILIKE $1)`
		args = append(args, "%"+q.Q+"%")
	}
	if q.Status != "" {
		where += fmt.Sprintf(" AND status = $%d", len(args)+1)
		args = append(args, q.Status)
	}
	total, err := ops.Count("SELECT COUNT(*) FROM biz_k8s_cluster"+where, args...)
	if err != nil {
		return nil, 0, err
	}
	page, size := q.Page, q.Size
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 10
	}
	args = append(args, size, (page-1)*size)
	rows, err := ops.List(`SELECT `+clusterColumns+` FROM biz_k8s_cluster`+where+
		fmt.Sprintf(` ORDER BY CASE status WHEN 'deploying' THEN 0 WHEN 'available' THEN 1
			WHEN 'configured' THEN 2 WHEN 'unconfigured' THEN 3 WHEN 'unavailable' THEN 4
			WHEN 'disabled' THEN 5 ELSE 6 END, name, id LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	out := make([]Cluster, 0, len(rows))
	for _, row := range rows {
		out = append(out, scanCluster(row))
	}
	return out, total, nil
}

func (pgClusterStore) GetCluster(id int64) (*Cluster, error) {
	row, err := ops.One("SELECT "+clusterColumns+" FROM biz_k8s_cluster WHERE id = $1", id)
	if err != nil || row == nil {
		return nil, err
	}
	c := scanCluster(row)
	return &c, nil
}

func (pgClusterStore) InsertCluster(c *Cluster) error {
	row, err := ops.One(`INSERT INTO biz_k8s_cluster
		(organization_id, name, slug, origin, cluster_name, context_name, user_name,
		 api_server, public_api_server, internal_api_server, api_server_vip, lb_mode,
		 auth_type, kube_version, runtime_version, network_plugin, node_count, status, remark)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19) RETURNING id`,
		c.OrganizationID, c.Name, c.Slug, c.Origin, c.ClusterName, c.ContextName, c.UserName,
		c.APIServer, c.PublicAPIServer, c.InternalAPIServer, c.APIServerVIP, c.LBMode,
		c.AuthType, c.KubeVersion, c.RuntimeVersion, c.NetworkPlugin, c.NodeCount, c.Status, c.Remark)
	if err != nil {
		return err
	}
	c.ID = intOf(row["id"])
	return nil
}

func (pgClusterStore) UpdateCluster(c *Cluster) error {
	_, err := ops.Exec(`UPDATE biz_k8s_cluster SET name=$1, api_server=$2, public_api_server=$3,
		internal_api_server=$4, api_server_vip=$5, auth_type=$6, kube_version=$7,
		runtime_version=$8, network_plugin=$9, node_count=$10, status=$11,
		last_test_status=$12, last_test_message=$13, last_tested_at=$14, last_synced_at=$15,
		remark=$16, updated_at=to_char(now(),'YYYY-MM-DD HH24:MI:SS') WHERE id=$17`,
		c.Name, c.APIServer, c.PublicAPIServer, c.InternalAPIServer, c.APIServerVIP,
		c.AuthType, c.KubeVersion, c.RuntimeVersion, c.NetworkPlugin, c.NodeCount, c.Status,
		c.LastTestStatus, c.LastTestMessage, nullText(c.LastTestedAt), nullText(c.LastSyncedAt),
		c.Remark, c.ID)
	return err
}

func (pgClusterStore) DeleteCluster(id int64) error {
	n, err := ops.Exec("DELETE FROM biz_k8s_cluster WHERE id = $1", id)
	if err != nil {
		return err
	}
	if n == 0 {
		return notFound("该集群不存在。")
	}
	return nil
}

const credentialColumns = `cluster_id, encrypted_kubeconfig, encrypted_client_certificate,
 encrypted_client_key, encrypted_certificate_authority, encrypted_token, source_path,
 fingerprint, COALESCE(rotated_at, '') AS rotated_at`

func (pgClusterStore) GetCredential(clusterID int64) (*Credential, error) {
	row, err := ops.One("SELECT "+credentialColumns+" FROM biz_k8s_cluster_credential WHERE cluster_id = $1", clusterID)
	if err != nil || row == nil {
		return nil, err
	}
	return &Credential{
		ClusterID: intOf(row["cluster_id"]), EncryptedKubeconfig: strOf(row["encrypted_kubeconfig"]),
		EncryptedClientCertificate: strOf(row["encrypted_client_certificate"]),
		EncryptedClientKey: strOf(row["encrypted_client_key"]), EncryptedCA: strOf(row["encrypted_certificate_authority"]),
		EncryptedToken: strOf(row["encrypted_token"]), SourcePath: strOf(row["source_path"]),
		Fingerprint: strOf(row["fingerprint"]), RotatedAt: strOf(row["rotated_at"]),
	}, nil
}

func (pgClusterStore) UpsertCredential(cred *Credential) error {
	_, err := ops.Exec(`INSERT INTO biz_k8s_cluster_credential
		(cluster_id, encrypted_kubeconfig, encrypted_client_certificate, encrypted_client_key,
		 encrypted_certificate_authority, encrypted_token, source_path, fingerprint, rotated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (cluster_id) DO UPDATE SET
		 encrypted_kubeconfig=EXCLUDED.encrypted_kubeconfig,
		 encrypted_client_certificate=EXCLUDED.encrypted_client_certificate,
		 encrypted_client_key=EXCLUDED.encrypted_client_key,
		 encrypted_certificate_authority=EXCLUDED.encrypted_certificate_authority,
		 encrypted_token=EXCLUDED.encrypted_token, source_path=EXCLUDED.source_path,
		 fingerprint=EXCLUDED.fingerprint, rotated_at=EXCLUDED.rotated_at,
		 updated_at=to_char(now(),'YYYY-MM-DD HH24:MI:SS')`,
		cred.ClusterID, cred.EncryptedKubeconfig, cred.EncryptedClientCertificate,
		cred.EncryptedClientKey, cred.EncryptedCA, cred.EncryptedToken,
		cred.SourcePath, cred.Fingerprint, nullText(cred.RotatedAt))
	return err
}

func (pgClusterStore) InsertHealthCheck(h *HealthCheck) error {
	detail := h.Detail
	if detail == "" {
		detail = "{}"
	}
	_, err := ops.Exec(`INSERT INTO biz_k8s_cluster_health_check
		(organization_id, cluster_id, status, latency_ms, message, detail, checked_at)
		VALUES ($1,$2,$3,$4,$5,$6::jsonb,$7)`,
		h.OrganizationID, h.ClusterID, h.Status, h.LatencyMS, truncateMessage(h.Message), detail, nowText())
	return err
}

func (pgClusterStore) ListHealthChecks(clusterID int64, page, size int) ([]HealthCheck, int64, error) {
	where := " WHERE 1=1"
	args := []any{}
	if clusterID > 0 {
		where += fmt.Sprintf(" AND cluster_id = $%d", len(args)+1)
		args = append(args, clusterID)
	}
	total, err := ops.Count("SELECT COUNT(*) FROM biz_k8s_cluster_health_check"+where, args...)
	if err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 10
	}
	args = append(args, size, (page-1)*size)
	rows, err := ops.List(`SELECT id, COALESCE(organization_id, 0) AS organization_id, cluster_id, status,
		latency_ms, message, detail::text, checked_at FROM biz_k8s_cluster_health_check`+where+
		fmt.Sprintf(` ORDER BY checked_at DESC, id DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	out := make([]HealthCheck, 0, len(rows))
	for _, row := range rows {
		out = append(out, HealthCheck{
			ID: intOf(row["id"]), OrganizationID: intOf(row["organization_id"]),
			ClusterID: intOf(row["cluster_id"]), Status: strOf(row["status"]),
			LatencyMS: intOf(row["latency_ms"]), Message: strOf(row["message"]),
			Detail: strOf(row["detail"]), CheckedAt: strOf(row["checked_at"]),
		})
	}
	return out, total, nil
}

func truncateMessage(s string) string {
	if len(s) > 240 {
		return s[:240]
	}
	return s
}

func jsonText(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}
