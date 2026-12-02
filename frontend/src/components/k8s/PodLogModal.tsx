import { useCallback, useEffect, useState } from 'react'
import { Button, Checkbox, Input, InputNumber, Modal, Select, Space, Spin } from 'antd'
import { resourceApi } from '../../api/k8s/resource'

export interface PodLogTarget {
  cluster?: number
  namespace: string
  pod: string
  containers: string[]
}

interface Props {
  target: PodLogTarget | null
  onClose: () => void
}

/** 参照站「查看日志」弹窗：行数 / 容器 / 关键词 / 上次运行日志 + 刷新。 */
export default function PodLogModal({ target, onClose }: Props) {
  const [tail, setTail] = useState(300)
  const [container, setContainer] = useState<string | undefined>()
  const [keyword, setKeyword] = useState('')
  const [previous, setPrevious] = useState(false)
  const [logs, setLogs] = useState('')
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (target) {
      setTail(300)
      setContainer(target.containers.length === 1 ? target.containers[0] : undefined)
      setKeyword('')
      setPrevious(false)
    }
  }, [target])

  const query = useCallback(async () => {
    if (!target) return
    setLoading(true)
    try {
      const result = await resourceApi.podLogs({
        cluster: target.cluster, namespace: target.namespace, pod: target.pod,
        container, tail, previous,
      })
      setLogs(result.logs || '暂无日志')
    } catch (error) {
      setLogs(error instanceof Error ? error.message : String(error))
    } finally {
      setLoading(false)
    }
  }, [target, container, tail, previous])

  useEffect(() => { if (target) void query() }, [target, query])

  const visibleLogs = keyword
    ? logs.split('\n').filter((line) => line.toLowerCase().includes(keyword.toLowerCase())).join('\n')
    : logs

  return (
    <Modal
      title={target ? `查看日志 / ${target.namespace}/${target.pod}` : '查看日志'}
      open={!!target} onCancel={onClose} width={980}
      footer={<Space>
        <Button onClick={onClose}>关闭</Button>
        <Button type="primary" loading={loading} onClick={() => void query()}>刷新日志</Button>
      </Space>}
    >
      <div className="k8s-filter-bar">
        <label>行数 <InputNumber min={1} max={2000} value={tail} onChange={(v) => setTail(Number(v ?? 300))} style={{ width: 100 }} /></label>
        <label>容器 <Select allowClear style={{ width: 220 }} value={container} onChange={setContainer}
          placeholder="全部容器" options={target?.containers.map((c) => ({ value: c, label: c })) ?? []} /></label>
        <label>关键词 <Input allowClear placeholder="可选" value={keyword} onChange={(e) => setKeyword(e.target.value)} style={{ width: 180 }}
          onPressEnter={() => void query()} /></label>
        <label><Checkbox checked={previous} onChange={(e) => setPrevious(e.target.checked)}>上次运行日志</Checkbox></label>
        <Button type="primary" loading={loading} onClick={() => void query()}>查询</Button>
      </div>
      <div style={{ marginBottom: 8 }}>
        <span className="k8s-pill">命名空间：<b>{target?.namespace || '-'}</b></span>
        <span className="k8s-pill">Pod：<b>{target?.pod || '-'}</b></span>
      </div>
      <Spin spinning={loading}>
        <pre className="k8s-log-viewer" style={{ maxHeight: 480 }}>{visibleLogs}</pre>
      </Spin>
    </Modal>
  )
}
