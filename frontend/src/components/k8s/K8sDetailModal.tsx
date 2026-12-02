import { Modal } from 'antd'
import type { K8sResourceItem } from '../../api/k8s/resource'

interface Props {
  item: K8sResourceItem | null
  open: boolean
  onClose: () => void
}

const entries = (obj?: Record<string, unknown>): Array<[string, unknown]> => Object.entries(obj ?? {})

function KvList({ data }: { data: Record<string, unknown> | undefined }) {
  const rows = entries(data)
  if (!rows.length) return <div style={{ color: '#94a3b8', fontSize: 12 }}>暂无数据</div>
  return (
    <div className="k8s-kv-list">
      {rows.map(([key, value], index) => (
        <div className="k8s-kv-row" key={key}>
          <span className="idx">{index + 1}</span>
          <span className="key">{key}</span>
          <span className="value">{String(value ?? '')}</span>
        </div>
      ))}
    </div>
  )
}

function ListSection({ title, rows, fields }: {
  title: string
  rows: unknown[]
  fields: Array<{ key: string; label: string; render?: (row: Record<string, unknown>) => string }>
}) {
  return (
    <div className="k8s-detail-section">
      <h4>{title}</h4>
      {rows.length === 0 ? <div style={{ color: '#94a3b8', fontSize: 12 }}>暂无{title}</div> : (
        <div className="k8s-kv-list">
          {rows.map((raw, index) => {
            const row = (raw ?? {}) as Record<string, unknown>
            return (
              <div className="k8s-kv-row" key={index}>
                <span className="idx">{index + 1}</span>
                {fields.map((field) => (
                  <span className={field.key === 'message' ? 'value' : 'key'} key={field.key}>
                    {field.render ? field.render(row) : String(row[field.key] ?? '-')}
                  </span>
                ))}
              </div>
            )
          })}
        </div>
      )}
    </div>
  )
}

/** 参照站 K8sDetailDrawer 的分节详情弹窗。 */
export default function K8sDetailModal({ item, open, onClose }: Props) {
  const detail = (item?.detail ?? {}) as Record<string, unknown>
  const conditions = Array.isArray(detail.conditions) ? detail.conditions as Record<string, unknown>[] : []
  const events = Array.isArray(detail.events) ? detail.events as Record<string, unknown>[] : []
  return (
    <Modal title={item ? `${item.kind} / ${item.name}` : '资源详情'}
      open={open} onCancel={onClose} footer={null} width={920} destroyOnClose>
      {item ? (
        <div>
          <div className="k8s-detail-grid">
            <div><span>资源类型</span><strong>{item.kind}</strong></div>
            <div><span>命名空间</span><strong>{item.namespace || '-'}</strong></div>
            <div><span>状态</span><strong>{item.status_display || item.status || '-'}</strong></div>
            <div><span>创建时间</span><strong>{item.created_at || '-'}</strong></div>
          </div>
          <div className="k8s-detail-section"><h4>Labels</h4><KvList data={item.labels} /></div>
          <div className="k8s-detail-section"><h4>Annotations</h4><KvList data={item.annotations} /></div>
          <ListSection title="Conditions" rows={conditions} fields={[
            { key: 'type', label: '类型' }, { key: 'status', label: '状态' },
            { key: 'reason', label: '原因', render: (r) => String(r.reason ?? r.message ?? '-') },
          ]} />
          <ListSection title="关联事件" rows={events} fields={[
            { key: 'type', label: '类型' }, { key: 'reason', label: '原因' },
            { key: 'message', label: '消息' },
          ]} />
          <div className="k8s-detail-section"><h4>运行详情</h4>
            <pre className="k8s-json-viewer">{JSON.stringify(detail, null, 2)}</pre></div>
          <div className="k8s-detail-section"><h4>YAML 摘要</h4>
            <pre className="k8s-json-viewer">{JSON.stringify(item.yaml_summary ?? {}, null, 2)}</pre></div>
        </div>
      ) : null}
    </Modal>
  )
}
