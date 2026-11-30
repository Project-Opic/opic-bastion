// Package service —— 登录地理解析(最佳努力,绝不阻塞登录)。
//
// 解析客户端 IP 的归属地域与经纬度,用于「登录日志地域分布」与「在线用户地域」。
// 设计约束(对齐安全审计):
//   - 超时 600ms,任何失败一律降级为空结果,不影响登录主流程;
//   - 进程内缓存(10 分钟),避免每个会话重复打外部服务;
//   - 私有/保留地址直接返回「内网/私有」,不发起外部请求;
//   - 可通过环境变量 GEO_LOOKUP=off 完全关闭(不联网);
//   - 基线用 HTTP(ip-api.com 免费档仅提供 HTTP,HTTPS 需付费 key,返回 403 并致地域解析失败);
//     持有付费 key 或自建服务时用 GEO_LOOKUP_URL 覆盖为对应端点。
package service

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	geoMu      sync.Mutex
	geoCache   = map[string]geoEntry{}
	geoEnabled = !strings.EqualFold(os.Getenv("GEO_LOOKUP"), "off")
	// geoBase 地理查询端点:默认 HTTP(免费档);可用 GEO_LOOKUP_URL 覆盖(付费 key / 自建)。
	geoBase = func() string {
		if v := strings.TrimSpace(os.Getenv("GEO_LOOKUP_URL")); v != "" {
			return v
		}
		return "http://ip-api.com/json/"
	}()
	// geoClient 专用于地理查询,严格超时,避免拖累登录链路。
	geoClient = &http.Client{Timeout: 600 * time.Millisecond}
)

// Geo 一次 IP 归属解析结果。HasCoord 为真时 Lng/Lat 可用(用于地图落点)。
type Geo struct {
	Region   string  // 展示串,如「中国 浙江 杭州」;内网为「内网/私有」
	Country  string  // 国家/地区,如「中国」
	Province string  // 省/州,如「浙江」
	City     string  // 市,如「杭州」
	Lng      float64 // 经度(GCJ-02/WGS-84 近似,ip-api 原值)
	Lat      float64 // 纬度
	HasCoord bool
}

type geoEntry struct {
	geo Geo
	at  time.Time
}

type ipApiResp struct {
	Status     string  `json:"status"`
	Message    string  `json:"message"`
	Country    string  `json:"country"`
	RegionName string  `json:"regionName"`
	City       string  `json:"city"`
	Lat        float64 `json:"lat"`
	Lon        float64 `json:"lon"`
}

// isPrivateIP 判断私有/回环/未指定地址(这些地址无公网归属,不应发起地理查询)。
func isPrivateIP(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsUnspecified()
}

// ResolveGeo 解析 IP 归属地域与坐标(最佳努力)。失败返回零值 Geo,不 panic、不阻塞。
func ResolveGeo(ip string) Geo {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return Geo{}
	}
	if isPrivateIP(ip) {
		return Geo{Region: "内网/私有"}
	}
	if !geoEnabled {
		return Geo{}
	}
	// 命中缓存直接返回
	geoMu.Lock()
	if e, ok := geoCache[ip]; ok && time.Since(e.at) < 10*time.Minute {
		g := e.geo
		geoMu.Unlock()
		return g
	}
	geoMu.Unlock()

	g := resolveGeoRemote(ip)

	geoMu.Lock()
	geoCache[ip] = geoEntry{geo: g, at: time.Now()}
	geoMu.Unlock()
	return g
}

// ResolveRegion 兼容入口:只要展示串。
func ResolveRegion(ip string) string {
	return ResolveGeo(ip).Region
}

// resolveGeoRemote 真实发起一次 ip-api 查询(严格超时,失败返回零值)。
// lang=zh-CN 让国家/省/市直接返回中文,便于展示与省级聚合。
func resolveGeoRemote(ip string) Geo {
	url := geoBase + ip + "?fields=status,message,country,regionName,city,lat,lon&lang=zh-CN"
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return Geo{}
	}
	req.Header.Set("User-Agent", "opic-techbase/geo")
	resp, err := geoClient.Do(req)
	if err != nil {
		return Geo{}
	}
	defer resp.Body.Close()
	var r ipApiResp
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Geo{}
	}
	if r.Status != "success" {
		return Geo{}
	}
	g := Geo{
		Country:  strings.TrimSpace(r.Country),
		Province: strings.TrimSpace(r.RegionName),
		City:     strings.TrimSpace(r.City),
		Lng:      r.Lon,
		Lat:      r.Lat,
	}
	parts := make([]string, 0, 3)
	for _, p := range []string{g.Country, g.Province, g.City} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	g.Region = strings.Join(parts, " ")
	// 0,0 视为无效(几内亚湾),避免把失败解析落到大西洋。
	g.HasCoord = !(g.Lng == 0 && g.Lat == 0)
	return g
}
