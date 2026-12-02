// Package k8s —— 主机水位采集：SSH 只读命令读回 CPU / 内存 / 磁盘。
//
// 参照：k8smanager@1b6a1d82 backend/k8s_deployment/services/host_usage.py:1-540
//
// 口径要点（逐条对齐上游）：
//   - CPU 取 /proc/stat 两次采样（间隔 1 秒）差值。单次读到的是开机以来累计平均，
//     一台跑了半年的机器永远显示个位数，看不出刚刚跑满。
//   - 内存用 MemAvailable；老内核没有该字段时回落 MemFree+Buffers+Cached（偏保守）。
//   - 磁盘用 df -P -B1，只认 /dev/ 下的真实块设备，伪文件系统与 kubelet/docker 的 bind mount 过滤掉。
//   - 全部只读：cat /proc/*、df、hostname，不写文件、不改配置、不装东西。
package k8s

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// collectCommand 与上游 COLLECT_COMMAND 逐字一致：一条连接、一条命令，
// 先读全部静态量，再隔 1 秒读第二次 CPU 计数。全大写标记行用来划段，避免某台机器少打印
// 一行就错位到别的段落。
const collectCommand = `echo "HOSTNAME $(cat /proc/sys/kernel/hostname 2>/dev/null)"; ` +
	`echo "UPTIME $(cut -d' ' -f1 /proc/uptime 2>/dev/null)"; ` +
	`echo "LOADAVG $(cut -d' ' -f1-3 /proc/loadavg 2>/dev/null)"; ` +
	`echo "CORES $(grep -c ^processor /proc/cpuinfo 2>/dev/null)"; ` +
	`echo "MEMINFO"; cat /proc/meminfo 2>/dev/null; ` +
	`echo "DF"; df -P -B1 2>/dev/null; ` +
	`echo "STAT1"; grep "^cpu " /proc/stat 2>/dev/null; ` +
	`sleep 1; ` +
	`echo "STAT2"; grep "^cpu " /proc/stat 2>/dev/null`

const (
	collectTimeout   = 12 * time.Second
	collectWorkers   = 8
	cacheTTLSeconds  = 300 // 界面能接受多旧的数据
	refreshInterval  = 180 // 后台多久采一轮（本移植版按请求触发的读穿为主）
	maxCollectMachines = 30
)

// pseudoFilesystems 与上游 PSEUDO_FILESYSTEMS 同集合。
var pseudoFilesystems = map[string]bool{
	"tmpfs": true, "devtmpfs": true, "overlay": true, "overlay2": true, "squashfs": true,
	"shm": true, "ramfs": true, "none": true, "autofs": true, "proc": true, "sysfs": true,
	"cgroup": true, "cgroup2": true, "debugfs": true, "tracefs": true, "mqueue": true,
	"devpts": true, "securityfs": true, "pstore": true, "bpf": true, "configfs": true,
	"fusectl": true, "hugetlbfs": true,
}

var pseudoMountPrefixes = []string{
	"/run", "/sys", "/dev", "/proc", "/var/lib/kubelet", "/var/lib/docker",
	"/var/lib/containerd", "/snap", "/var/lib/rancher",
}

// MountUsage 是一个真实磁盘挂载点的用量。
type MountUsage struct {
	Device     string  `json:"device"`
	Mount      string  `json:"mount"`
	TotalBytes int64   `json:"total_bytes"`
	UsedBytes  int64   `json:"used_bytes"`
	Percent    float64 `json:"percent"`
}

// HostUsage 是一台机器一次采集的完整结果。
type HostUsage struct {
	Hostname      string       `json:"hostname"`
	UptimeSeconds int64        `json:"uptime_seconds"`
	Load          []float64    `json:"load"`
	Cores         int64        `json:"cores"`
	MemoryTotal   int64        `json:"memory_total_bytes"`
	MemoryUsed    int64        `json:"memory_used_bytes"`
	MemoryPercent *float64     `json:"memory_percent"`
	Mounts        []MountUsage `json:"mounts"`
	CPUPercent    *float64     `json:"cpu_percent"`
}

// UsageItem 是接口逐台返回的那一项（对齐 MachineMetric.as_item 的键）。
type UsageItem struct {
	MachineID     int64    `json:"machine_id"`
	Status        string   `json:"status"`
	Error         string   `json:"error"`
	Hostname      string   `json:"hostname"`
	CPUPercent    *float64 `json:"cpu_percent"`
	MemoryPercent *float64 `json:"memory_percent"`
	DiskPercent   *float64 `json:"disk_percent"`
	SampledAt     string   `json:"sampled_at"`
}

// ---- 纯解析（无 IO，可直接单测） ----

func toInt(text string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func toFloat(text string) float64 {
	f, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return 0
	}
	return f
}

// percent 算使用率，总量为 0 时返回 0（与上游 _percent 一致）。
func percent(used, total int64) float64 {
	if total == 0 {
		return 0
	}
	ratio := float64(used) / float64(total)
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	return round1(ratio * 100)
}

func round1(v float64) float64 {
	scaled := v * 10
	if scaled >= 0 {
		scaled += 0.5
	} else {
		scaled -= 0.5
	}
	return float64(int64(scaled)) / 10
}

// parseCPUTimes 解析 /proc/stat 的 cpu 行，返回 (总量, 空闲)。
// 空闲取 idle+iowait：iowait 期间 CPU 并没有干活，算进忙碌会让一台等磁盘的机器看起来满负荷。
func parseCPUTimes(text string) (int64, int64) {
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 || fields[0] != "cpu" {
			continue
		}
		values := make([]int64, 0, 8)
		for _, item := range fields[1:] {
			values = append(values, toInt(item))
		}
		// guest/guest_nice 已计入 user/nice，只取前 8 项避免总量偏大。
		if len(values) > 8 {
			values = values[:8]
		}
		var total int64
		for _, v := range values {
			total += v
		}
		var idle int64
		if len(values) > 3 {
			idle += values[3]
		}
		if len(values) > 4 {
			idle += values[4]
		}
		return total, idle
	}
	return 0, 0
}

// cpuPercent 由两次采样算使用率；任一次缺失或时间未推进时返回 nil（「没采到」≠ 0%）。
func cpuPercent(first, second string) *float64 {
	t1, i1 := parseCPUTimes(first)
	t2, i2 := parseCPUTimes(second)
	if t1 == 0 || t2 == 0 {
		return nil
	}
	totalDelta := t2 - t1
	idleDelta := i2 - i1
	if totalDelta <= 0 {
		return nil
	}
	busy := totalDelta - idleDelta
	if busy < 0 {
		busy = 0
	}
	value := round1(float64(busy) / float64(totalDelta) * 100)
	return &value
}

// parseMeminfo 解析 /proc/meminfo，返回 (总量, 可用量) 字节。
func parseMeminfo(text string) (int64, int64) {
	values := map[string]int64{}
	for _, line := range strings.Split(text, "\n") {
		key, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}
		values[strings.TrimSpace(key)] = toInt(fields[0])
	}
	total := values["MemTotal"] * 1024
	available := values["MemAvailable"] * 1024
	if available == 0 {
		available = (values["MemFree"] + values["Buffers"] + values["Cached"]) * 1024
	}
	return total, available
}

// parseDF 解析 df -P -B1，只留真实块设备。
//
// 过滤理由：df 输出里没有文件系统类型，只能看设备名。真实块设备一定是 /dev/...；
// 网络文件系统（//server/share、host:/export）与 systemd-1、- 这类占位条目混进来，
// 磁盘水位就会变成与硬件无关的数。
func parseDF(text string) []MountUsage {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	mounts := make([]MountUsage, 0, len(lines))
	for index, line := range lines {
		if index == 0 {
			continue // 表头 Filesystem 1-blocks Used Available Capacity Mounted
		}
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		device := fields[0]
		mount := strings.Join(fields[5:], " ")
		if strings.Contains(device, ":") || strings.HasPrefix(device, "//") || !strings.HasPrefix(device, "/") {
			continue
		}
		if pseudoFilesystems[device[strings.LastIndex(device, "/")+1:]] {
			continue
		}
		skip := false
		for _, prefix := range pseudoMountPrefixes {
			if strings.HasPrefix(mount, prefix) {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		total := toInt(fields[1])
		used := toInt(fields[2])
		if total <= 0 {
			continue
		}
		mounts = append(mounts, MountUsage{
			Device: device, Mount: mount, TotalBytes: total, UsedBytes: used,
			Percent: percent(used, total),
		})
	}
	sort.SliceStable(mounts, func(i, j int) bool { return mounts[i].Percent > mounts[j].Percent })
	return mounts
}

// rootMount 挑系统盘：挂载点 / 优先，没有就取使用率最高的一项。
func rootMount(mounts []MountUsage) *MountUsage {
	for i := range mounts {
		if mounts[i].Mount == "/" {
			return &mounts[i]
		}
	}
	if len(mounts) == 0 {
		return nil
	}
	return &mounts[0]
}

// parseCollectOutput 按标记行切段解析采集输出；任何一段缺失只影响那一项。
func parseCollectOutput(text string) HostUsage {
	result := HostUsage{Load: []float64{}, Mounts: []MountUsage{}}
	buffers := map[string][]string{"meminfo": {}, "df": {}, "stat1": {}, "stat2": {}}
	section := ""
	for _, line := range strings.Split(text, "\n") {
		stripped := strings.TrimSpace(line)
		if stripped == "" {
			continue
		}
		switch stripped {
		case "MEMINFO", "DF", "STAT1", "STAT2":
			section = strings.ToLower(stripped)
			continue
		}
		if buffer, ok := buffers[section]; ok {
			buffers[section] = append(buffer, stripped)
			continue
		}
		keyword, rest, _ := strings.Cut(stripped, " ")
		value := strings.TrimSpace(rest)
		switch keyword {
		case "HOSTNAME":
			result.Hostname = value
		case "UPTIME":
			result.UptimeSeconds = int64(toFloat(value))
		case "LOADAVG":
			for _, item := range strings.Fields(value) {
				if len(result.Load) == 3 {
					break
				}
				result.Load = append(result.Load, toFloat(item))
			}
		case "CORES":
			result.Cores = toInt(value)
		}
	}
	total, available := parseMeminfo(strings.Join(buffers["meminfo"], "\n"))
	result.MemoryTotal = total
	if total > 0 {
		result.MemoryUsed = total - available
		if result.MemoryUsed < 0 {
			result.MemoryUsed = 0
		}
		memPercent := percent(result.MemoryUsed, total)
		result.MemoryPercent = &memPercent
	}
	result.Mounts = parseDF(strings.Join(buffers["df"], "\n"))
	result.CPUPercent = cpuPercent(strings.Join(buffers["stat1"], "\n"), strings.Join(buffers["stat2"], "\n"))
	return result
}

// ---- 采集（并发、失败也记账） ----

// collectMachineUsage 逐台采集，最多 8 台并发、最多 30 台。
// 采不到的机器同样返回一项（status=failed + 中文原因），界面据此显示「—」而不是留空。
func collectMachineUsage(machines []Machine) ([]UsageItem, string) {
	sampledAt := now().Local().Format("2006-01-02 15:04:05")
	if len(machines) > maxCollectMachines {
		machines = machines[:maxCollectMachines]
	}
	items := make([]UsageItem, len(machines))
	guard := make(chan struct{}, collectWorkers)
	var wg sync.WaitGroup
	for i := range machines {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			guard <- struct{}{}
			defer func() { <-guard }()
			items[index] = collectOne(machines[index], sampledAt)
		}(i)
	}
	wg.Wait()
	return items, sampledAt
}

// collectOne 采一台；未托管 SSH 密码时直接失败（上游同口径：机器通道只支持密码登录）。
func collectOne(m Machine, sampledAt string) UsageItem {
	item := UsageItem{MachineID: m.ID, SampledAt: sampledAt, Status: "failed"}
	password := machinePassword(m)
	if password == "" {
		item.Error = "该机器未托管 SSH 密码，无法采集水位"
		return item
	}
	output, err := sshRunCommand(m.IPAddress, m.SSHPort, m.SSHUser, password, collectCommand, collectTimeout)
	if err != nil && strings.TrimSpace(output) == "" {
		item.Error = truncateRunes(classifySSHError(err), 240)
		return item
	}
	usage := parseCollectOutput(output)
	item.Status = "ok"
	item.Hostname = usage.Hostname
	item.CPUPercent = usage.CPUPercent
	item.MemoryPercent = usage.MemoryPercent
	if root := rootMount(usage.Mounts); root != nil {
		disk := root.Percent
		item.DiskPercent = &disk
	}
	if item.Hostname == "" {
		item.Hostname = m.Name
	}
	return item
}

// truncateRunes 按字符（不是字节）截断，避免把中文原因截成半个字。
func truncateRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}

// ---- 缓存读写（读穿） ----

// usageForMachines 是读穿逻辑：缓存比 TTL 新就直接用，过期或缺失的现场补采再写回。
// 失败结果同样缓存 —— 关机的机器在上限之内只会被重连一次，而不是每次刷新都重连。
func usageForMachines(machines []Machine) ([]UsageItem, string, error) {
	if len(machines) == 0 {
		return []UsageItem{}, "", nil
	}
	ids := make([]int64, 0, len(machines))
	for _, m := range machines {
		ids = append(ids, m.ID)
	}
	cached, err := machineDB.ListMetrics(ids)
	if err != nil {
		return nil, "", err
	}
	byID := make(map[int64]MachineMetric, len(cached))
	for _, item := range cached {
		byID[item.MachineID] = item
	}
	current := now().Local()
	items := make([]UsageItem, 0, len(machines))
	stale := make([]Machine, 0, len(machines))
	for _, m := range machines {
		row, ok := byID[m.ID]
		if ok && cacheFresh(row.SampledAt, current) {
			items = append(items, metricToItem(row))
			continue
		}
		stale = append(stale, m)
	}
	sampledAt := ""
	if len(stale) > 0 {
		fresh, at := collectMachineUsage(stale)
		sampledAt = at
		for _, item := range fresh {
			if err := machineDB.UpsertMetric(itemToMetric(item)); err != nil {
				return nil, "", err
			}
			items = append(items, item)
		}
	}
	// 输出顺序按请求顺序（调用方按 ids 传入），便于前端逐行对齐。
	index := make(map[int64]int, len(items))
	for i, item := range items {
		index[item.MachineID] = i
	}
	ordered := make([]UsageItem, 0, len(machines))
	for _, m := range machines {
		if i, ok := index[m.ID]; ok {
			ordered = append(ordered, items[i])
		}
	}
	if sampledAt == "" && len(ordered) > 0 {
		sampledAt = ordered[0].SampledAt
	}
	return ordered, sampledAt, nil
}

// cacheFresh 判断缓存是否还在有效期内；时间戳来自未来（改过系统时钟）也算不新鲜。
func cacheFresh(sampledAt string, current time.Time) bool {
	if strings.TrimSpace(sampledAt) == "" {
		return false
	}
	parsed, err := time.ParseInLocation("2006-01-02 15:04:05", sampledAt, current.Location())
	if err != nil {
		return false
	}
	// 库里存的是 UTC 文本，这里按 UTC 解析后再比较。
	parsed = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), parsed.Hour(), parsed.Minute(), parsed.Second(), 0, time.UTC)
	age := current.UTC().Sub(parsed)
	if age < 0 {
		return false
	}
	return age < cacheTTLSeconds*time.Second
}

func metricToItem(m MachineMetric) UsageItem {
	return UsageItem{
		MachineID: m.MachineID, Status: m.Status, Error: m.Error, Hostname: m.Hostname,
		CPUPercent: m.CPUPercent, MemoryPercent: m.MemoryPercent, DiskPercent: m.DiskPercent,
		SampledAt: m.SampledAt,
	}
}

func itemToMetric(item UsageItem) *MachineMetric {
	return &MachineMetric{
		MachineID: item.MachineID, Status: item.Status, Error: item.Error,
		Hostname: item.Hostname, CPUPercent: item.CPUPercent,
		MemoryPercent: item.MemoryPercent, DiskPercent: item.DiskPercent,
		SampledAt: item.SampledAt,
	}
}

// machinePassword 解密 SSH 密码；解不开按「没有密码」处理（上游 decrypt 失败亦为空串）。
func machinePassword(m Machine) string {
	if strings.TrimSpace(m.EncryptedPassword) == "" {
		return ""
	}
	cipher, err := CipherFromEnv()
	if err != nil {
		return ""
	}
	return cipher.Decrypt(m.EncryptedPassword)
}

func encryptMachinePassword(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	cipher, err := CipherFromEnv()
	if err != nil {
		return "", fmt.Errorf("SSH 密码加密失败：%w", err)
	}
	return cipher.Encrypt(raw)
}
