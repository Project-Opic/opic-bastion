package k8s

import (
	"errors"
	"sort"
	"strings"
	"testing"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
)

type memClusterStore struct {
	clusters map[int64]*Cluster
	creds    map[int64]*Credential
	checks   []HealthCheck
	seq      int64
}

func newMemStore() *memClusterStore {
	return &memClusterStore{clusters: map[int64]*Cluster{}, creds: map[int64]*Credential{}}
}

func copyCluster(c *Cluster) *Cluster {
	dup := *c
	return &dup
}

func (m *memClusterStore) ListClusters(q ClusterQuery) ([]Cluster, int64, error) {
	out := []Cluster{}
	for _, c := range m.clusters {
		if q.Q != "" {
			hay := strings.Join([]string{c.Name, c.ClusterName, c.ContextName, c.UserName, c.APIServer, c.KubeVersion, c.RuntimeVersion, c.Remark}, " ")
			if !strings.Contains(strings.ToLower(hay), strings.ToLower(q.Q)) {
				continue
			}
		}
		if q.Status != "" && c.Status != q.Status {
			continue
		}
		out = append(out, *copyCluster(c))
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := availabilityOrder(out[i].Status), availabilityOrder(out[j].Status)
		if a != b {
			return a < b
		}
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	total := int64(len(out))
	page, size := q.Page, q.Size
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 10
	}
	start := int((int64(page) - 1) * int64(size))
	if start > len(out) {
		start = len(out)
	}
	end := start + size
	if end > len(out) {
		end = len(out)
	}
	return out[start:end], total, nil
}

func (m *memClusterStore) GetCluster(id int64) (*Cluster, error) {
	c, ok := m.clusters[id]
	if !ok {
		return nil, nil
	}
	return copyCluster(c), nil
}

func (m *memClusterStore) InsertCluster(c *Cluster) error {
	m.seq++
	c.ID = m.seq
	m.clusters[c.ID] = copyCluster(c)
	return nil
}

func (m *memClusterStore) UpdateCluster(c *Cluster) error {
	if _, ok := m.clusters[c.ID]; !ok {
		return notFound("该集群不存在。")
	}
	m.clusters[c.ID] = copyCluster(c)
	return nil
}

func (m *memClusterStore) DeleteCluster(id int64) error {
	if _, ok := m.clusters[id]; !ok {
		return notFound("该集群不存在。")
	}
	delete(m.clusters, id)
	return nil
}

func (m *memClusterStore) GetCredential(clusterID int64) (*Credential, error) {
	c, ok := m.creds[clusterID]
	if !ok {
		return nil, nil
	}
	dup := *c
	return &dup, nil
}

func (m *memClusterStore) UpsertCredential(c *Credential) error {
	dup := *c
	m.creds[c.ClusterID] = &dup
	return nil
}

func (m *memClusterStore) InsertHealthCheck(h *HealthCheck) error {
	m.checks = append(m.checks, *h)
	return nil
}

func (m *memClusterStore) ListHealthChecks(clusterID int64, _page, _size int) ([]HealthCheck, int64, error) {
	out := []HealthCheck{}
	for _, h := range m.checks {
		if clusterID == 0 || h.ClusterID == clusterID {
			out = append(out, h)
		}
	}
	return out, int64(len(out)), nil
}

func setupClusterTest(t *testing.T) *memClusterStore {
	t.Helper()
	m := newMemStore()
	oldStore, oldProbe := clusterDB, ProbeCluster
	clusterDB = m
	t.Setenv("K8S_SECRET_KEY", "cluster-test-secret")
	t.Setenv("K8S_LEGACY_SECRET_KEY", "")
	t.Cleanup(func() { clusterDB, ProbeCluster = oldStore, oldProbe })
	return m
}

func TestClusterCreateFillsMetadataFromKubeconfig(t *testing.T) {
	m := setupClusterTest(t)
	row, err := ClusterCreate(map[string]any{
		"name": "本机", "kubeconfig": minimalKubeconfig,
		"lb_mode": "cloud", "slug": "should-be-ignored",
	}, service.UserInfo{})
	if err != nil {
		t.Fatal(err)
	}
	if row["api_server"] != "https://127.0.0.1:6443" || row["cluster_name"] != "kubernetes" {
		t.Fatalf("kubeconfig 元数据未回填: %+v", row)
	}
	if row["has_kubeconfig"] != true || len(row["credential_fingerprint"].(string)) != 12 {
		t.Fatalf("凭据元数据不对: %+v", row)
	}
	c := m.clusters[row["id"].(int64)]
	if c.LBMode != "none" || c.Slug != "" {
		t.Fatalf("只读字段不应被写入: %+v", c)
	}
	stored := m.creds[c.ID].EncryptedKubeconfig
	if stored == "" || strings.Contains(stored, "current-context") || strings.HasPrefix(stored, "apiVersion") {
		t.Fatalf("凭据应以 Fernet 密文落库: %q", stored)
	}
}

func TestClusterCreateRejectsBadKubeconfigAndMissingServer(t *testing.T) {
	setupClusterTest(t)
	if _, err := ClusterCreate(map[string]any{"name": "x", "kubeconfig": "apiVersion: v1\nclusters:\n- cluster:\nBAD"}, service.UserInfo{}); err == nil ||
		!strings.Contains(err.Error(), "KubeConfig 解析失败") {
		t.Fatalf("坏 kubeconfig 文案不对: %v", err)
	}
	if _, err := ClusterCreate(map[string]any{"name": "x"}, service.UserInfo{}); err == nil ||
		err.Error() != "请填写 API Server，或粘贴可解析的 KubeConfig" {
		t.Fatalf("缺 api_server 文案不对: %v", err)
	}
}

func TestClusterStateGuards(t *testing.T) {
	m := setupClusterTest(t)
	dep := &Cluster{ID: 1, Name: "prod", Status: "deploying"}
	m.clusters[1] = dep
	for _, call := range []func() error{
		func() error { _, err := TestConnection(1); return err },
		func() error { _, err := SyncCluster(1); return err },
		func() error { _, err := RevealKubeconfig(1); return err },
	} {
		if err := call(); err == nil || err.Error() != "集群仍在部署中，暂不能执行该操作。" {
			t.Fatalf("部署中集群必须拒绝连接动作: %v", err)
		}
	}
	dep.Status = "destroyed"
	if _, err := SetStatus(1, "configured"); err == nil ||
		err.Error() != "该集群已被平台清理，节点上不再有 Kubernetes 组件，请直接重新部署。" {
		t.Fatalf("已销毁集群不能改状态: %v", err)
	}
}

func TestTestConnectionPersistsSuccessAndFailure(t *testing.T) {
	m := setupClusterTest(t)
	m.clusters[1] = &Cluster{ID: 1, Name: "prod", Status: "configured", NetworkPlugin: "calico"}
	ProbeCluster = func(_ Cluster, _ *Credential) (ProbeResult, error) {
		return ProbeResult{
			Status: "available", Message: "连接成功，Kubernetes v1.30.0，节点 1 个",
			KubeVersion: "v1.30.0", NodeCount: 1, RuntimeVersion: "containerd://1.7.0",
			NetworkPlugin: "calico", NodeSummary: map[string]any{"total": 1},
		}, nil
	}
	row, err := TestConnection(1)
	if err != nil || row["status"] != "available" || row["last_test_message"] != "连接成功，Kubernetes v1.30.0，节点 1 个" {
		t.Fatalf("成功探测未落库: %+v %v", row, err)
	}
	if len(m.checks) != 1 || m.checks[0].Status != "available" {
		t.Fatalf("应追加一条健康记录: %+v", m.checks)
	}
	ProbeCluster = func(_ Cluster, _ *Credential) (ProbeResult, error) {
		return ProbeResult{}, errors.New("Unauthorized")
	}
	row, err = TestConnection(1)
	if err != nil || row["status"] != "unavailable" ||
		row["last_test_message"] != "连接失败：Kubernetes 凭据已过期或无效，请重新导入集群凭据" {
		t.Fatalf("失败探测的错误文案不对: %+v %v", row, err)
	}
	if len(m.checks) != 2 {
		t.Fatalf("失败也应留下健康记录，现有 %d 条", len(m.checks))
	}
	// 禁用集群不再探测，直接给固定文案。
	m.clusters[1].Status = "disabled"
	row, err = TestConnection(1)
	if err != nil || row["last_test_message"] != "集群已禁用，不能测试连接" {
		t.Fatalf("禁用集群文案不对: %+v %v", row, err)
	}
}

func TestClusterSummary(t *testing.T) {
	m := setupClusterTest(t)
	m.clusters[1] = &Cluster{ID: 1, Name: "a", Status: "deploying", NodeCount: 3}
	m.clusters[2] = &Cluster{ID: 2, Name: "b", Status: "configured", NodeCount: 2}
	m.creds[2] = &Credential{ClusterID: 2, EncryptedKubeconfig: "cipher"}
	m.checks = []HealthCheck{{ClusterID: 2, Message: "上次检测", CheckedAt: "2026-01-01 00:00:00"}}
	row, err := ClusterSummary(ClusterQuery{Page: 1, Size: 10})
	if err != nil {
		t.Fatal(err)
	}
	if row["total"] != 2 || row["deploying"] != 1 || row["credential_count"] != 1 ||
		row["node_count"] != int64(5) || row["last_check_message"] != "上次检测" {
		t.Fatalf("概览统计不对: %+v", row)
	}
}
