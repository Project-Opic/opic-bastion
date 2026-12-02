// Package k8s —— 机器管理服务层：台账 CRUD / 角色归属 / 连通检测 / 水位（B 层 k8s_machine）。
//
// 唯一写入口：本文件的函数（API 层不得直接调用 machineDB）。
// 中文文案逐字沿用上游 views.py 与 serializers.py，便于与参照实例并排比对。
package k8s

import (
	"fmt"
	"net"
	"strings"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
)

// machinePayload 组装与上游 MachineSerializer 字段一一对应的响应体。
// 组织归属与上游一致地按需解析集群展示名：cluster_name 存 slug，界面要显示集群名称。
func machinePayload(m Machine) map[string]any {
	clusterName := strings.TrimSpace(m.ClusterName)
	display := ""
	if clusterName != "" {
		if row, err := ops.One(`SELECT name FROM biz_k8s_cluster WHERE slug = $1 ORDER BY updated_at DESC LIMIT 1`, clusterName); err == nil && row != nil {
			display = strOf(row["name"])
		}
	}
	return map[string]any{
		"id": m.ID, "organization": m.OrganizationID,
		"name": m.Name, "ip_address": m.IPAddress, "ssh_port": m.SSHPort, "ssh_user": m.SSHUser,
		"has_password": m.EncryptedPassword != "", "password_rotated_at": m.PasswordRotatedAt,
		"roles": m.Roles, "role_display": roleDisplay(m.Roles),
		"cluster_name": clusterName, "cluster_display_name": display,
		"status": m.Status, "status_display": machineStatusLabels[m.Status],
		"last_test_message": m.LastTestMessage, "last_tested_at": m.LastTestedAt,
		"remark": m.Remark, "created_at": m.CreatedAt, "updated_at": m.UpdatedAt,
	}
}

// MachineList 分页查询机器台账。
func MachineList(q MachineQuery) (*service.Page, error) {
	rows, total, err := machineDB.ListMachines(q)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, machinePayload(row))
	}
	page, size := q.Page, q.Size
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 10
	}
	return &service.Page{List: items, Total: total, PageV: page, Size: size}, nil
}

// MachineGet 读取单台机器。
func MachineGet(id int64) (map[string]any, error) {
	m, err := mustMachine(id)
	if err != nil {
		return nil, err
	}
	return machinePayload(*m), nil
}

func mustMachine(id int64) (*Machine, error) {
	m, err := machineDB.GetMachine(id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, notFound("该机器不存在。")
	}
	return m, nil
}

// MachineBody 是新增/编辑的入参（密码只写不读，空值表示保持原密码）。
type MachineBody struct {
	Name      string
	IPAddress string
	SSHPort   int64
	SSHUser   string
	Roles     []string
	Password  string
	Remark    string
	Status    string
}

// MachineCreate 新增机器：IP 唯一、必填项校验、密码加密后落库。
func MachineCreate(body MachineBody) (map[string]any, error) {
	name := strings.TrimSpace(body.Name)
	if name == "" {
		return nil, paramError("请填写主机名。")
	}
	ip := strings.TrimSpace(body.IPAddress)
	if ip == "" || net.ParseIP(ip) == nil {
		return nil, paramError("请填写合法的机器 IP 地址。")
	}
	if existing, err := machineDB.GetMachineByIP(ip, 0); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, paramError("该 IP 地址已存在，请勿重复添加机器。")
	}
	port := body.SSHPort
	if port == 0 {
		port = 22
	}
	if port < 1 || port > 65535 {
		return nil, paramError("SSH 端口必须在 1-65535 之间。")
	}
	user := strings.TrimSpace(body.SSHUser)
	if user == "" {
		return nil, paramError("请填写登录用户名。")
	}
	encrypted, err := encryptMachinePassword(body.Password)
	if err != nil {
		return nil, err
	}
	m := &Machine{
		Name: name, IPAddress: ip, SSHPort: port, SSHUser: user,
		Roles: normalizeMachineRoles(body.Roles), Status: "unknown",
		Remark: strings.TrimSpace(body.Remark), EncryptedPassword: encrypted,
	}
	if encrypted != "" {
		m.PasswordRotatedAt = nowText()
	}
	if err := machineDB.InsertMachine(m); err != nil {
		return nil, err
	}
	// 密码轮换时间由库里 now() 之外的显式值承载，重新读一次拿到完整行（含 created_at）。
	return MachineGet(m.ID)
}

// MachineUpdate 编辑机器：密码留空保持原值，IP 改动仍要过唯一性。
func MachineUpdate(id int64, body MachineBody) (map[string]any, error) {
	m, err := mustMachine(id)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		return nil, paramError("请填写主机名。")
	}
	ip := strings.TrimSpace(body.IPAddress)
	if ip == "" || net.ParseIP(ip) == nil {
		return nil, paramError("请填写合法的机器 IP 地址。")
	}
	if existing, err := machineDB.GetMachineByIP(ip, id); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, paramError("该 IP 地址已存在，请勿重复添加机器。")
	}
	port := body.SSHPort
	if port == 0 {
		port = m.SSHPort
	}
	if port < 1 || port > 65535 {
		return nil, paramError("SSH 端口必须在 1-65535 之间。")
	}
	user := strings.TrimSpace(body.SSHUser)
	if user == "" {
		return nil, paramError("请填写登录用户名。")
	}
	m.Name, m.IPAddress, m.SSHPort, m.SSHUser = name, ip, port, user
	m.Remark = strings.TrimSpace(body.Remark)
	if status := strings.TrimSpace(body.Status); status != "" && machineStatusLabels[status] != "" {
		m.Status = status
	}
	if body.Password != "" {
		encrypted, err := encryptMachinePassword(body.Password)
		if err != nil {
			return nil, err
		}
		m.EncryptedPassword = encrypted
		m.PasswordRotatedAt = nowText()
	}
	if err := machineDB.UpdateMachine(m); err != nil {
		return nil, err
	}
	return MachineGet(id)
}

// MachineDelete 删除机器；水位缓存随外键级联删除，SSH 会话保留（machine_id 置空）。
func MachineDelete(id int64) error {
	if _, err := mustMachine(id); err != nil {
		return err
	}
	return machineDB.DeleteMachine(id)
}

// MachineSummary 复刻上游 summary：一台机器可承担多个角色，各角色分别计数。
func MachineSummary(q MachineQuery) (map[string]any, error) {
	rows, _, err := machineDB.ListMachines(MachineQuery{Page: 1, Size: 200, Q: q.Q, Status: q.Status, Role: q.Role})
	if err != nil {
		return nil, err
	}
	roleCounts := map[string]int64{}
	statusCounts := map[string]int64{}
	var unassigned int64
	for _, row := range rows {
		codes := normalizeMachineRoles(row.Roles)
		if len(codes) == 0 {
			unassigned++
		}
		for _, code := range codes {
			roleCounts[code]++
		}
		statusCounts[row.Status]++
	}
	return map[string]any{
		"total": len(rows),
		"master": roleCounts["master"], "node": roleCounts["node"],
		"etcd": roleCounts["etcd"], "loadbalancer": roleCounts["loadbalancer"],
		"unassigned": unassigned,
		"available": statusCounts["available"], "unavailable": statusCounts["unavailable"],
		"unknown": statusCounts["unknown"],
	}, nil
}

// MachineTest 检测连通性：已托管密码则做 SSH 登录校验，否则只探端口。
// 说明文案不回显密码，失败分类与上游四类文案一致。
func MachineTest(id int64) (map[string]any, error) {
	m, err := mustMachine(id)
	if err != nil {
		return nil, err
	}
	password := machinePassword(*m)
	probe := SSHProbe{}
	switch {
	case strings.TrimSpace(m.EncryptedPassword) != "" && password == "":
		probe = SSHProbe{Detail: "SSH 密码解密失败，请重新设置该机器的密码", Mode: "decrypt_failed"}
	case password == "":
		ok, detail := tcpPortProbe(m.IPAddress, m.SSHPort)
		probe = SSHProbe{Success: ok, Detail: detail, Mode: "port_only"}
	default:
		probe = sshPasswordProbe(m.IPAddress, m.SSHPort, m.SSHUser, password)
	}
	status := "unavailable"
	if probe.Success {
		status = "available"
	}
	if err := machineDB.MarkMachineTest(id, status, truncateRunes(probe.Detail, 240), nowText()); err != nil {
		return nil, err
	}
	return MachineGet(id)
}

// AssignNode 是批量绑定到某个集群部署时的单台入参。
type AssignNode struct {
	ID    int64
	Roles []string
}

// MachineAssign 把选中机器批量绑定到集群部署，写角色与所属集群。
func MachineAssign(clusterName string, nodes []AssignNode) (map[string]any, error) {
	clusterName = strings.TrimSpace(clusterName)
	if clusterName == "" {
		return nil, paramError("缺少部署名称，无法绑定节点。")
	}
	if len(nodes) == 0 {
		return nil, paramError("请至少选择一台机器。")
	}
	seen := map[int64]bool{}
	payload := make([]map[string]any, 0, len(nodes))
	for _, node := range nodes {
		roles := normalizeMachineRoles(node.Roles)
		if len(roles) == 0 {
			return nil, paramError("每台机器至少要分配一个集群角色。")
		}
		if seen[node.ID] {
			continue
		}
		seen[node.ID] = true
		m, err := mustMachine(node.ID)
		if err != nil {
			return nil, paramError("部分机器不存在或不在当前组织范围内，请刷新后重试。")
		}
		if err := machineDB.UpdateMachineRoles(m.ID, roles, clusterName); err != nil {
			return nil, err
		}
		updated, err := MachineGet(m.ID)
		if err != nil {
			return nil, err
		}
		payload = append(payload, updated)
	}
	return map[string]any{"cluster_name": clusterName, "assigned": len(payload), "machines": payload}, nil
}

// MachineUnassign 把机器从集群部署中解绑：清空角色与所属集群。
// 传 clusterName 时只解绑确实属于该部署的机器，避免误清别的集群的绑定。
func MachineUnassign(clusterName string, ids []int64) (map[string]any, error) {
	if len(ids) == 0 {
		return nil, paramError("请至少选择一台机器。")
	}
	clusterName = strings.TrimSpace(clusterName)
	released := make([]int64, 0, len(ids))
	for _, id := range ids {
		m, err := machineDB.GetMachine(id)
		if err != nil {
			return nil, err
		}
		if m == nil {
			continue
		}
		if clusterName != "" && m.ClusterName != clusterName {
			continue
		}
		if err := machineDB.UpdateMachineRoles(m.ID, []string{}, ""); err != nil {
			return nil, err
		}
		released = append(released, m.ID)
	}
	return map[string]any{"unassigned": len(released), "ids": released}, nil
}

// MachineUsageParamError 把 API 层解析 ids 失败转成同域错误码，避免各层各写一套 400 文案。
func MachineUsageParamError(message string) error { return paramError(message) }

// MachineUsage 读穿式返回指定机器的水位，顺序按 ids 走。
// 采不到的机器也在 items 里，带失败原因（界面据此显示「—」）。
func MachineUsage(ids []int64) (map[string]any, error) {
	if len(ids) == 0 {
		return nil, paramError("请指定要采集的机器。")
	}
	if len(ids) > maxCollectMachines {
		return nil, paramError(fmt.Sprintf("一次最多采集 %d 台机器。", maxCollectMachines))
	}
	machines := make([]Machine, 0, len(ids))
	for _, id := range ids {
		m, err := machineDB.GetMachine(id)
		if err != nil {
			return nil, err
		}
		if m == nil {
			continue // 不可见的 id 当作不存在，不泄漏「这台机器存在」这件事
		}
		machines = append(machines, *m)
	}
	if len(machines) == 0 {
		return map[string]any{"sampled_at": "", "items": []UsageItem{}}, nil
	}
	items, sampledAt, err := usageForMachines(machines)
	if err != nil {
		return nil, err
	}
	return map[string]any{"sampled_at": sampledAt, "items": items}, nil
}
