// Package service —— 在线会话与登录地域统计。
//
// 在线用户口径:sys_online_session 在登录后首次鉴权即落一笔(session_id 唯一),此后每次
// 鉴权心跳刷新 last_active_at(节流 1 分钟)。在线 = 近 15 分钟有活跃心跳的会话。
// 该表与 audit_logs 的登录日志互补:前者看「此刻谁在线」,后者看「历史登录地域分布」。
package service

import (
	"fmt"

	"gitcode.com/opic-ontology/opic-techbase/internal/store"
)

// TouchSession 心跳:确保当前会话在 sys_online_session 中且刷新 last_active_at。
// session_id 唯一,重复调用走 ON CONFLICT 更新;仅当 last_active_at 超过 1 分钟才落库,避免每请求写盘。
// region 仅在插入新行时生效(更新路径只动 last_active_at),调用方传入已解析地域即可。
// 时间一律取 DB now():与 login_at 列默认值及在线窗口比较共用同一时区,避免应用本地时区混入。
func TouchSession(jti string, userID int64, username, ip, region, ua string) {
	if jti == "" {
		return
	}
	_, _ = store.Exec(store.DB, `
		INSERT INTO sys_online_session (user_id, username, session_id, ip, region, user_agent, last_active_at)
		VALUES (?, ?, ?, ?, ?, ?, to_char(now(), 'YYYY-MM-DD HH24:MI:SS'))
		ON CONFLICT (session_id) DO UPDATE SET last_active_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
		WHERE sys_online_session.last_active_at < to_char(now() - interval '1 minute', 'YYYY-MM-DD HH24:MI:SS')`,
		userID, username, jti, nip(ip), nip(region), nip(ua))
}

// EndSession 退出时删除会话行(按 jti)。
func EndSession(jti string) {
	if jti == "" {
		return
	}
	_, _ = store.Exec(store.DB, `DELETE FROM sys_online_session WHERE session_id = ?`, jti)
}

// AdminOnlineUsers 在线用户列表(近 15 分钟活跃)。
func AdminOnlineUsers() ([]map[string]any, error) {
	return qList(`SELECT session_id, username, ip, region, user_agent, login_at, last_active_at
		FROM sys_online_session
		WHERE last_active_at >= to_char(now() - interval '15 minutes', 'YYYY-MM-DD HH24:MI:SS')
		ORDER BY last_active_at DESC`)
}

// AdminLoginRegionStats 登录地域分布(按 region 展示串聚合,兼容旧接口)。
func AdminLoginRegionStats() ([]map[string]any, error) {
	return qList(`SELECT COALESCE(region, '未知') AS region, COUNT(*) AS cnt
		FROM audit_logs
		WHERE action = 'LOGIN' AND region IS NOT NULL AND region <> ''
		GROUP BY region ORDER BY cnt DESC`)
}

// AdminLoginGeoStats 登录地域分布(近 days 天):概览 + 城市级落点 + 省级热度 + 未定位来源。
//
// 时间窗口一律用 DB now() 计算:created_at 由 DB 写入,混入应用本地时区会让窗口偏移。
// days 由调用方夹取(1..90),此处仅做兜底,直接拼进 interval 是安全的整数。
func AdminLoginGeoStats(days int) (map[string]any, error) {
	if days < 1 || days > 90 {
		days = 7
	}
	since := fmt.Sprintf("to_char(now() - interval '%d days', 'YYYY-MM-DD HH24:MI:SS')", days)

	// 概览:固定近 7 天(与页面顶部指标口径一致);今日活跃按 DB 当日切分。
	ov, err := qOne(`
		SELECT count(*) FILTER (WHERE action = 'LOGIN') AS success,
		       count(*) FILTER (WHERE action = 'LOGIN_FAIL') AS failed,
		       count(DISTINCT user_id) FILTER (
		           WHERE action = 'LOGIN' AND left(created_at, 10) = to_char(now(), 'YYYY-MM-DD')
		       ) AS today_users
		FROM audit_logs
		WHERE action IN ('LOGIN', 'LOGIN_FAIL')
		  AND created_at >= to_char(now() - interval '7 days', 'YYYY-MM-DD HH24:MI:SS')`)
	if err != nil {
		return nil, err
	}

	// 城市级落点:同一省市可能对应多个 ISP 的微差坐标,按坐标聚合后由前端合并同名点。
	points, err := qList(fmt.Sprintf(`
		SELECT COALESCE(country, '') AS country,
		       COALESCE(province, '') AS province,
		       COALESCE(city, '') AS city,
		       COALESCE(lng, 0) AS lng,
		       COALESCE(lat, 0) AS lat,
		       count(*) AS total,
		       count(*) FILTER (WHERE action = 'LOGIN_FAIL') AS failed
		FROM audit_logs
		WHERE action IN ('LOGIN', 'LOGIN_FAIL') AND lng IS NOT NULL AND created_at >= %s
		GROUP BY 1, 2, 3, 4, 5
		ORDER BY total DESC`, since))
	if err != nil {
		return nil, err
	}

	// 省级热度:仅国内(供版图染色),key 为省名原文(前端归一化后缀)。
	prows, err := qList(fmt.Sprintf(`
		SELECT province, count(*) AS total
		FROM audit_logs
		WHERE action IN ('LOGIN', 'LOGIN_FAIL') AND lng IS NOT NULL
		  AND COALESCE(country, '') = '中国' AND COALESCE(province, '') <> ''
		  AND created_at >= %s
		GROUP BY province`, since))
	if err != nil {
		return nil, err
	}
	provinces := make(map[string]int64, len(prows))
	for _, r := range prows {
		provinces[Str(r["province"])] = Int(r["total"])
	}

	// 未定位来源(内网/私有、解析失败):进榜单不落图。
	unlocated, err := qList(fmt.Sprintf(`
		SELECT COALESCE(NULLIF(region, ''), '未知') AS name,
		       count(*) AS total,
		       count(*) FILTER (WHERE action = 'LOGIN_FAIL') AS failed
		FROM audit_logs
		WHERE action IN ('LOGIN', 'LOGIN_FAIL') AND lng IS NULL AND created_at >= %s
		GROUP BY 1 ORDER BY total DESC`, since))
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"days": days,
		"overview": map[string]any{
			"total":       Int(ov["success"]) + Int(ov["failed"]),
			"success":     Int(ov["success"]),
			"failed":      Int(ov["failed"]),
			"today_users": Int(ov["today_users"]),
		},
		"points":     points,
		"provinces":  provinces,
		"unlocated":  unlocated,
	}, nil
}
