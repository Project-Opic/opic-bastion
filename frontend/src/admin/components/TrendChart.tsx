// 轻量趋势图(零依赖 SVG 折线/面积):用于监控指标趋势,避免引入图表库。
// 颜色走 CSS 变量,自动适配亮/暗主题。
import { useMemo } from 'react'

export interface TrendPointLike {
  bucket?: string
  date?: string
  value?: number
  n?: number
  tokens?: number
  calls?: number
}

interface TrendChartProps {
  points: TrendPointLike[]
  height?: number
  /** 取值字段 */
  valueKey?: 'value' | 'n' | 'tokens' | 'calls'
  color?: string
  fill?: string
  emptyText?: string
  formatLabel?: (label: string) => string
  formatValue?: (v: number) => string
}

export default function TrendChart({
  points,
  height = 180,
  valueKey = 'value',
  color = '#6366f1',
  fill = 'rgba(99,102,241,0.16)',
  emptyText = '暂无数据',
  formatLabel,
  formatValue,
}: TrendChartProps) {
  const data = useMemo(
    () =>
      (points ?? []).map((p) => ({
        label: String(p.bucket ?? p.date ?? ''),
        value: Number(p[valueKey] ?? 0) || 0,
      })),
    [points, valueKey],
  )

  const W = 720
  const H = height
  const padX = 8
  const padY = 16

  if (data.length === 0) {
    return (
      <div style={{ height: H, display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--og-text-secondary)' }}>
        {emptyText}
      </div>
    )
  }

  const max = Math.max(1, ...data.map((d) => d.value))
  const stepX = data.length > 1 ? (W - padX * 2) / (data.length - 1) : 0
  const y = (v: number) => H - padY - (v / max) * (H - padY * 2)
  const pts = data.map((d, i) => `${padX + i * stepX},${y(d.value)}`)
  const line = pts.join(' ')
  const area = `${padX},${H - padY} ${line} ${padX + (data.length - 1) * stepX},${H - padY}`

  return (
    <div>
      <svg viewBox={`0 0 ${W} ${H}`} width="100%" height={H} role="img" aria-label="趋势图" preserveAspectRatio="none">
        {[0.25, 0.5, 0.75].map((r) => (
          <line key={r} x1={padX} x2={W - padX} y1={padY + (H - padY * 2) * r} y2={padY + (H - padY * 2) * r}
            stroke="currentColor" strokeOpacity="0.08" strokeDasharray="4 4" />
        ))}
        <polygon points={area} fill={fill} />
        <polyline points={line} fill="none" stroke={color} strokeWidth="2" strokeLinejoin="round" strokeLinecap="round" />
        {data.length <= 40 &&
          data.map((d, i) => (
            <circle key={`${d.label}-${i}`} cx={padX + i * stepX} cy={y(d.value)} r={2.5} fill={color}>
              <title>{`${formatLabel ? formatLabel(d.label) : d.label}: ${formatValue ? formatValue(d.value) : d.value}`}</title>
            </circle>
          ))}
      </svg>
      <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 12, opacity: 0.6, marginTop: 4 }}>
        <span>{formatLabel ? formatLabel(data[0].label) : data[0].label}</span>
        <span>{`峰值 ${formatValue ? formatValue(max) : max}`}</span>
        <span>{formatLabel ? formatLabel(data[data.length - 1].label) : data[data.length - 1].label}</span>
      </div>
    </div>
  )
}
