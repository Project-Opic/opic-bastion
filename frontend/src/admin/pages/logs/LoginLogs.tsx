/** 登录日志：概览指标 + 登录地域分布（地图 + 榜单）+ 明细列表 */
import { useEffect, useMemo, useState, type CSSProperties } from 'react'
import { Card, Col, Row, Segmented, Spin, Typography } from 'antd'
import LogView from '../../components/LogView'
import GeoMap, { type GeoMapPoint } from '../../components/GeoMap'
import { adminConsoleApi, type LoginGeoStats } from '../../../api/adminconsole'

/** 概览指标 */
function StatCell({ label, value, tone }: { label: string; value: number; tone?: 'success' | 'danger' | 'accent' }) {
  const color =
    tone === 'success' ? '#34d399' : tone === 'danger' ? '#f87171' : tone === 'accent' ? '#60a5fa' : undefined
  return (
    <Col xs={12} sm={6}>
      <div>
        <Typography.Text type="secondary" style={{ fontSize: 12.5 }}>
          {label}
        </Typography.Text>
        <div style={{ fontSize: 24, fontWeight: 600, lineHeight: 1.3, color }}>{Number.isFinite(value) ? value : 0}</div>
      </div>
    </Col>
  )
}

export default function LoginLogs() {
  const [days, setDays] = useState(7)
  const [data, setData] = useState<LoginGeoStats | null>(null)
  const [loading, setLoading] = useState(true)
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    adminConsoleApi
      .loginGeoStats(days)
      .then((d) => {
        if (!cancelled) {
          setData(d)
          setFailed(false)
        }
      })
      .catch(() => {
        if (!cancelled) setFailed(true)
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [days])

  // 落点合并：同坐标累加（同市不同 ISP、省/市同名锚点）；无法定位的只进榜单不落图
  const view = useMemo(() => {
    if (!data) return null
    const pointMap = new Map<string, GeoMapPoint>()
    for (const p of data.points ?? []) {
      if (!p.lng && !p.lat) continue
      const name = p.city || p.province || p.country || '未知'
      const key = `${p.lng},${p.lat}`
      const prev = pointMap.get(key)
      const abroad = (p.country || '') !== '' && p.country !== '中国'
      if (prev) {
        prev.total += Number(p.total) || 0
        prev.failed += Number(p.failed) || 0
      } else {
        pointMap.set(key, {
          name,
          lng: Number(p.lng),
          lat: Number(p.lat),
          total: Number(p.total) || 0,
          failed: Number(p.failed) || 0,
          abroad,
        })
      }
    }
    const points = [...pointMap.values()]
    const ranking = [
      ...points.map((p) => ({ name: p.name, total: p.total, failed: p.failed, located: true })),
      ...(data.unlocated ?? []).map((u) => ({ name: u.name, total: Number(u.total) || 0, failed: Number(u.failed) || 0, located: false })),
    ]
      .sort((a, b) => b.total - a.total)
      .slice(0, 12)
    return { points, ranking, max: ranking[0]?.total ?? 0, provinceTotals: data.provinces ?? {} }
  }, [data])

  const ov = data?.overview

  return (
    <div>
      <div style={{ padding: '20px 20px 0' }}>
        <Card size="small" style={{ marginBottom: 16 }}>
          <Row gutter={[12, 12]}>
            <StatCell label="近 7 天登录" value={ov?.total ?? 0} />
            <StatCell label="成功" value={ov?.success ?? 0} tone="success" />
            <StatCell label="失败" value={ov?.failed ?? 0} tone="danger" />
            <StatCell label="今日活跃用户" value={ov?.today_users ?? 0} tone="accent" />
          </Row>
        </Card>

        <Card
          size="small"
          style={{ marginBottom: 16 }}
          title="登录地域分布"
          extra={
            <Segmented
              size="small"
              options={[
                { label: '近 7 天', value: 7 },
                { label: '近 14 天', value: 14 },
                { label: '近 30 天', value: 30 },
              ]}
              value={days}
              onChange={(v) => setDays(v as number)}
            />
          }
        >
          {loading && !data ? (
            <div style={{ padding: 48, textAlign: 'center' }}>
              <Spin />
            </div>
          ) : failed && !data ? (
            <Typography.Text type="secondary">分布数据加载失败，可切换天数重试</Typography.Text>
          ) : (
            <div className="geo-dist-body">
              <div className="geo-dist-map" style={{ position: 'relative' }}>
                <GeoMap points={view?.points ?? []} provinceTotals={view?.provinceTotals} height={400} />
                {view && view.points.length === 0 && (
                  <div
                    style={{
                      position: 'absolute',
                      inset: 0,
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      pointerEvents: 'none',
                    }}
                  >
                    <Typography.Text
                      style={{
                        background: 'rgba(2, 6, 23, 0.55)',
                        color: 'rgba(226, 232, 240, 0.9)',
                        padding: '6px 14px',
                        borderRadius: 8,
                        fontSize: 13,
                      }}
                    >
                      该时段暂无公网地理落点（当前登录多来自内网/私有地址）
                    </Typography.Text>
                  </div>
                )}
              </div>
              <div className="geo-dist-side">
                {view?.ranking.length ? (
                  view.ranking.map((r) => (
                    <div key={`${r.located ? 'p' : 'u'}-${r.name}`} className="geo-rank-item">
                      <div className="geo-rank-meta">
                        <span className={`geo-rank-name${r.located ? '' : ' geo-rank-name-muted'}`}>{r.name}</span>
                        <span className="geo-rank-count">
                          {r.total}
                          {r.failed > 0 && (
                            <em>
                              失败 {r.failed}
                            </em>
                          )}
                        </span>
                      </div>
                      <div className="geo-rank-bar">
                        <i
                          className={r.total > 0 && r.failed / r.total > 0.5 ? 'geo-rank-bar-alarm' : ''}
                          style={{ '--ratio': view.max > 0 ? r.total / view.max : 0 } as CSSProperties}
                        />
                      </div>
                    </div>
                  ))
                ) : (
                  <Typography.Text type="secondary" style={{ fontSize: 12.5 }}>
                    该时段暂无登录记录
                  </Typography.Text>
                )}
              </div>
            </div>
          )}
        </Card>
      </div>
      <LogView kind="login" title="登录明细" />
    </div>
  )
}
