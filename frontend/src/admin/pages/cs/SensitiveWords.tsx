// 敏感词(gopherforge 智能客服:词库 + 级别/动作 + 文本检测)。
import { useState } from 'react'
import { Alert, Button, Card, Input, Space, Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { SafetyOutlined } from '@ant-design/icons'
import CrudPage from '../../components/CrudPage'
import { csApi, type SensitiveWordRow } from '../../../api/cs'

const LEVEL: Record<string, { color: string; label: string }> = {
  warn: { color: 'orange', label: '提醒' },
  block: { color: 'red', label: '拦截' },
}
const ACTION: Record<string, string> = { replace: '替换为 *', block: '拒绝发送', review: '转人工复核' }

const columns: ColumnsType<SensitiveWordRow> = [
  { title: '敏感词', dataIndex: 'word', width: 200 },
  { title: '分类', dataIndex: 'category', width: 140, render: (v: string) => v || '-' },
  { title: '级别', dataIndex: 'level', width: 100, render: (v: string) => <Tag color={LEVEL[v]?.color}>{LEVEL[v]?.label ?? v}</Tag> },
  { title: '命中动作', dataIndex: 'action', width: 130, render: (v: string) => ACTION[v] ?? v },
  { title: '状态', dataIndex: 'status', width: 90, render: (v: number) => (v === 1 ? <Tag color="green">启用</Tag> : <Tag>停用</Tag>) },
  { title: '创建时间', dataIndex: 'created_at', width: 180 },
]

export default function SensitiveWords() {
  const [text, setText] = useState('')
  const [result, setResult] = useState<{ masked: string; hits: string[]; hit_count: number } | null>(null)
  const [checking, setChecking] = useState(false)

  const check = async () => {
    if (!text.trim()) return
    setChecking(true)
    try {
      setResult(await csApi.checkSensitive(text))
    } finally {
      setChecking(false)
    }
  }

  return (
    <CrudPage<SensitiveWordRow>
      title="敏感词"
      description="坐席回复与访客消息的敏感词规则;启用后命中即按动作处理(当前实现:替换为 *)"
      icon={<SafetyOutlined />}
      api={{
        list: (page, size) => csApi.sensitiveWords(page, size),
        save: (id, values) => csApi.saveSensitiveWord(id, values as Partial<SensitiveWordRow>),
        remove: (id) => csApi.removeSensitiveWord(id),
      }}
      columns={columns}
      createLabel="新增敏感词"
      fields={[
        { name: 'word', label: '敏感词', required: true },
        { name: 'category', label: '分类', placeholder: '如:合规/文明' },
        {
          name: 'level',
          label: '级别',
          type: 'select',
          initial: 'warn',
          options: Object.entries(LEVEL).map(([value, v]) => ({ value, label: v.label })),
        },
        {
          name: 'action',
          label: '命中动作',
          type: 'select',
          initial: 'replace',
          options: Object.entries(ACTION).map(([value, label]) => ({ value, label })),
        },
        { name: 'status', label: '状态', type: 'select', initial: 1, options: [{ label: '启用', value: 1 }, { label: '停用', value: 0 }] },
      ]}
    >
      <Card size="small" title="文本检测" style={{ marginTop: 12 }}>
        <Space.Compact style={{ width: '100%' }}>
          <Input
            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder="粘贴一段文本,检测是否命中已启用敏感词"
            onPressEnter={check}
          />
          <Button type="primary" loading={checking} onClick={check}>检测</Button>
        </Space.Compact>
        {result && (
          <Alert
            style={{ marginTop: 10 }}
            type={result.hit_count > 0 ? 'warning' : 'success'}
            showIcon
            message={result.hit_count > 0 ? `命中 ${result.hit_count} 个敏感词:${result.hits.join('、')}` : '未命中敏感词'}
            description={result.hit_count > 0 ? <div style={{ whiteSpace: 'pre-wrap' }}>脱敏结果:{result.masked}</div> : undefined}
          />
        )}
      </Card>
    </CrudPage>
  )
}
