import { Button, Input, Space, Tooltip } from 'antd'
import { DeleteOutlined, PlusOutlined } from '@ant-design/icons'

export interface KvRow { key: string; value: string }

interface Props {
  value?: KvRow[]
  onChange?: (rows: KvRow[]) => void
  emptyText?: string
  password?: boolean
}

/** 参照站 K8sKeyValueEditor：逐行键值输入 + 添加/删除，替代裸 JSON 文本域。 */
export default function KeyValueEditor({ value, onChange, emptyText = '暂无数据', password = false }: Props) {
  const rows = value ?? []
  const update = (next: KvRow[]) => onChange?.(next)
  return (
    <div style={{ border: '1px solid #e2e8f0', borderRadius: 8, padding: 8, background: '#fff' }}>
      {rows.length === 0 ? <div style={{ color: '#94a3b8', fontSize: 12, padding: '4px 2px' }}>{emptyText}</div> : null}
      {rows.map((row, index) => (
        <Space.Compact key={index} style={{ display: 'flex', marginBottom: 6 }}>
          <Input
            value={row.key}
            placeholder="key"
            onChange={(e) => update(rows.map((r, i) => i === index ? { ...r, key: e.target.value } : r))}
            style={{ flex: 1 }}
          />
          {password
            ? <Input.Password value={row.value} placeholder="value"
                onChange={(e) => update(rows.map((r, i) => i === index ? { ...r, value: e.target.value } : r))}
                style={{ flex: 1.4 }} />
            : <Input value={row.value} placeholder="value"
                onChange={(e) => update(rows.map((r, i) => i === index ? { ...r, value: e.target.value } : r))}
                style={{ flex: 1.4 }} />}
          <Tooltip title="删除此行">
            <Button danger type="text" icon={<DeleteOutlined />}
              onClick={() => update(rows.filter((_, i) => i !== index))} />
          </Tooltip>
        </Space.Compact>
      ))}
      <Button type="dashed" block size="small" icon={<PlusOutlined />}
        onClick={() => update([...rows, { key: '', value: '' }])}>
        添加
      </Button>
    </div>
  )
}
