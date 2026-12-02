// Package k8s —— 机器管理的行为测试。
//
// 纪律：测「口径」而不是测「接口返回 200」。这里的用例都对着上游
// k8smanager@1b6a1d82 的同一份实现取数（host_usage.py 的解析函数与 models.py 的角色归一化），
// 差分会直接体现为用例失败，而不是等到界面上看到 0%。
package k8s

import (
	"errors"
	"testing"
	"time"
)

// TestNormalizeMachineRoles 对齐上游 normalize_machine_roles：
// 非法值丢弃、重复值去重、输出顺序按 ROLES 清单而非输入顺序。
func TestNormalizeMachineRoles(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{"空输入", nil, []string{}},
		{"单项", []string{"master"}, []string{"master"}},
		{"输入顺序打乱仍按清单输出", []string{"etcd", "master"}, []string{"master", "etcd"}},
		{"去重", []string{"node", "node"}, []string{"node"}},
		{"非法值丢弃", []string{"worker", "master"}, []string{"master"}},
		{"全非法", []string{"x"}, []string{}},
		{"四项全选", []string{"loadbalancer", "etcd", "node", "master"}, []string{"master", "node", "etcd", "loadbalancer"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeMachineRoles(tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("长度不符：got=%v want=%v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("第 %d 项不符：got=%v want=%v", i, got, tc.want)
				}
			}
		})
	}
}

// TestRoleDisplay 未分配时必须显示「未分配」，多角色用「 / 」连接。
func TestRoleDisplay(t *testing.T) {
	if got := roleDisplay(nil); got != "未分配" {
		t.Fatalf("空角色应显示未分配，got=%q", got)
	}
	if got := roleDisplay([]string{"master", "etcd"}); got != "master / etcd" {
		t.Fatalf("多角色展示不符，got=%q", got)
	}
	if got := roleDisplay([]string{"loadbalancer"}); got != "负载均衡" {
		t.Fatalf("负载均衡标签不符，got=%q", got)
	}
}

// TestParseCPUTimes 空闲必须取 idle+iowait：iowait 期间 CPU 没干活，
// 算进忙碌会让一台等磁盘的机器看起来满负荷。
func TestParseCPUTimes(t *testing.T) {
	// user nice system idle iowait irq softirq steal
	line := "cpu  100 0 100 700 100 0 0 0 0 0"
	total, idle := parseCPUTimes(line)
	if total != 1000 {
		t.Fatalf("总量应只取前 8 项 = 1000，got=%d", total)
	}
	if idle != 800 {
		t.Fatalf("空闲应为 idle+iowait = 800，got=%d", idle)
	}
}

// TestCPUPercent 两次采样求差；任一次缺失或时间未推进时必须返回 nil（「没采到」≠0%）。
func TestCPUPercent(t *testing.T) {
	first := "cpu  100 0 100 700 100 0 0 0"
	second := "cpu  200 0 200 900 100 0 0 0"
	got := cpuPercent(first, second)
	if got == nil {
		t.Fatal("应当算出使用率")
	}
	// 差量：总 +400（1000→1400），空闲 +200（800→1000）→ 忙碌 200/400 = 50%
	if *got != 50 {
		t.Fatalf("使用率应为 50，got=%v", *got)
	}
	if cpuPercent("", second) != nil {
		t.Fatal("缺失第一次采样时应返回 nil")
	}
	if cpuPercent(first, first) != nil {
		t.Fatal("总时间未推进时应返回 nil（避免除零）")
	}
}

// TestParseMeminfo 优先 MemAvailable；缺失时回落 MemFree+Buffers+Cached。
func TestParseMeminfo(t *testing.T) {
	total, available := parseMeminfo("MemTotal:       16000000 kB\nMemAvailable:    4000000 kB\n")
	if total != 16000000*1024 {
		t.Fatalf("总量换算不为字节，got=%d", total)
	}
	if available != 4000000*1024 {
		t.Fatalf("可用量换算不为字节，got=%d", available)
	}
	// 3.10 内核无 MemAvailable：回落口径偏保守，宁可把占用报高。
	_, fallback := parseMeminfo("MemTotal: 1000 kB\nMemFree: 100 kB\nBuffers: 50 kB\nCached: 150 kB\n")
	if fallback != 300*1024 {
		t.Fatalf("回落口径应为 MemFree+Buffers+Cached，got=%d", fallback)
	}
}

// TestParseDF 只留 /dev/ 真实块设备：网络文件系统、伪文件系统、容器 bind mount 全部过滤。
func TestParseDF(t *testing.T) {
	output := `Filesystem     1-blocks      Used Available Capacity Mounted on
/dev/sda2     107374182400 53687091200 53687091200      50% /
tmpfs           8000000000         0  8000000000       0% /run
//srv/share     100000000         1   99999999       1% /mnt/share
srv:/export     100000000         1   99999999       1% /mnt/nfs
/dev/sdb1     100000000000 95000000000 5000000000      95% /data
`
	mounts := parseDF(output)
	if len(mounts) != 2 {
		t.Fatalf("应只留下 / 与 /data 两块盘，got=%d：%+v", len(mounts), mounts)
	}
	// 排序按使用率倒序
	if mounts[0].Mount != "/data" {
		t.Fatalf("最高使用率应排在前面，got=%s", mounts[0].Mount)
	}
	if mounts[1].Percent != 50 {
		t.Fatalf("根分区使用率应为 50，got=%v", mounts[1].Percent)
	}
}

// TestRootMount 系统盘优先 /，没有 / 时取使用率最高的一项。
func TestRootMount(t *testing.T) {
	mounts := []MountUsage{{Mount: "/data", Percent: 95}, {Mount: "/", Percent: 50}}
	if got := rootMount(mounts); got == nil || got.Mount != "/" {
		t.Fatalf("应优先返回 /，got=%+v", got)
	}
	if got := rootMount([]MountUsage{{Mount: "/data", Percent: 95}}); got == nil || got.Mount != "/data" {
		t.Fatalf("无 / 时应返回使用率最高项，got=%+v", got)
	}
	if got := rootMount(nil); got != nil {
		t.Fatalf("无挂载点时应返回 nil，got=%+v", got)
	}
}

// TestParseCollectOutput 按标记行切段：任何一段缺失只影响那一项。
func TestParseCollectOutput(t *testing.T) {
	output := `HOSTNAME node-01
UPTIME 12345.67
LOADAVG 0.5 0.4 0.3
CORES 16
MEMINFO
MemTotal:       16000000 kB
MemAvailable:    8000000 kB
DF
Filesystem 1-blocks Used Available Capacity Mounted on
/dev/sda2 1000 500 500 50% /
STAT1
cpu  100 0 100 700 100 0 0 0
STAT2
cpu  200 0 200 900 100 0 0 0
`
	usage := parseCollectOutput(output)
	if usage.Hostname != "node-01" {
		t.Fatalf("主机名解析不符，got=%q", usage.Hostname)
	}
	if usage.Cores != 16 {
		t.Fatalf("核数解析不符，got=%d", usage.Cores)
	}
	if usage.MemoryPercent == nil || *usage.MemoryPercent != 50 {
		t.Fatalf("内存使用率应为 50，got=%v", usage.MemoryPercent)
	}
	if usage.CPUPercent == nil || *usage.CPUPercent != 50 {
		t.Fatalf("CPU 使用率应为 50，got=%v", usage.CPUPercent)
	}
	if len(usage.Mounts) != 1 || usage.Mounts[0].Mount != "/" {
		t.Fatalf("挂载点解析不符，got=%+v", usage.Mounts)
	}

	// 只给 HOSTNAME：其余项为空而不是 0（0% 与「没采到」是两件事）。
	partial := parseCollectOutput("HOSTNAME only-name\n")
	if partial.CPUPercent != nil {
		t.Fatalf("缺少 CPU 采样时应为 nil，got=%v", *partial.CPUPercent)
	}
	if partial.MemoryPercent != nil {
		t.Fatalf("缺少 meminfo 时应为 nil，got=%v", *partial.MemoryPercent)
	}
}

// TestPercentClamp 使用率钳制在 0-100 并保留一位小数。
func TestPercentClamp(t *testing.T) {
	if got := percent(0, 0); got != 0 {
		t.Fatalf("总量为 0 时应返回 0，got=%v", got)
	}
	if got := percent(2, 1); got != 100 {
		t.Fatalf("超过总量应钳制为 100，got=%v", got)
	}
	if got := percent(1, 3); got != 33.3 {
		t.Fatalf("应保留一位小数 33.3，got=%v", got)
	}
}

// TestCacheFresh 过期、空串、未来时间都算不新鲜（宁可多采一次）。
func TestCacheFresh(t *testing.T) {
	current := now()
	if cacheFresh("", current) {
		t.Fatal("空时间戳应不新鲜")
	}
	if cacheFresh("not-a-time", current) {
		t.Fatal("非法时间戳应不新鲜")
	}
	fresh := current.UTC().Add(-10 * time.Second).Format("2006-01-02 15:04:05")
	if !cacheFresh(fresh, current) {
		t.Fatal("10 秒前的缓存应新鲜")
	}
	stale := current.UTC().Add(-600 * time.Second).Format("2006-01-02 15:04:05")
	if cacheFresh(stale, current) {
		t.Fatal("10 分钟前的缓存应不新鲜")
	}
	future := current.UTC().Add(600 * time.Second).Format("2006-01-02 15:04:05")
	if cacheFresh(future, current) {
		t.Fatal("未来时间戳应不新鲜")
	}
}

// TestClassifySSHError 四类失败文案逐字对齐上游 system_tools.py:297-306。
func TestClassifySSHError(t *testing.T) {
	cases := map[string]string{
		"ssh: handshake failed: unable to authenticate":       "SSH 登录被拒绝：用户名或密码不正确",
		"ssh: handshake failed: read tcp: connection refused": "SSH 协议协商失败：目标端口可能不是 SSH 服务",
		"dial tcp 1.2.3.4:22: i/o timeout":                    "无法连接目标 SSH 端口，请检查网络和防火墙策略",
	}
	for input, want := range cases {
		if got := classifySSHError(errors.New(input)); got != want {
			t.Fatalf("输入 %q 分类不符：got=%q want=%q", input, got, want)
		}
	}
}
