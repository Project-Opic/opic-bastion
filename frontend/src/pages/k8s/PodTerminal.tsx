import { useEffect, useRef, useState } from 'react'
import { Alert, Button, Input, Modal, Space } from 'antd'
import { getToken } from '../../api/request'

interface Props {
  target: { cluster?: number; namespace: string; pod: string; container?: string } | null
  onClose: () => void
  /** 嵌入外层弹窗时只渲染终端区域，由外层负责 Modal 外壳与容器选择。 */
  embedded?: boolean
}

export default function PodTerminal({ target, onClose, embedded = false }: Props) {
  const [output, setOutput] = useState('')
  const [command, setCommand] = useState('')
  const [connected, setConnected] = useState(false)
  const wsRef = useRef<WebSocket | null>(null)
  const outputRef = useRef<HTMLDivElement | null>(null)

  useEffect(() => {
    if (!target) return
    setOutput('正在连接…')
    setConnected(false)
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const params = new URLSearchParams({
      token: getToken() ?? '',
      cluster: String(target.cluster ?? ''),
      namespace: target.namespace,
      pod: target.pod,
      ...(target.container ? { container: target.container } : {}),
    })
    const socket = new WebSocket(`${protocol}//${window.location.host}/api/v1/k8s/pods/exec?${params.toString()}`)
    wsRef.current = socket
    socket.onopen = () => setConnected(true)
    socket.onmessage = (event) => setOutput((prev) => (prev + String(event.data)).slice(-200000))
    socket.onerror = () => setOutput((prev) => prev + '\r\n[WebSocket 错误]')
    socket.onclose = () => {
      setConnected(false)
      setOutput((prev) => prev + '\r\n[连接已关闭]\r\n')
    }
    return () => { socket.close(); wsRef.current = null }
  }, [target])

  useEffect(() => {
    if (outputRef.current) outputRef.current.scrollTop = outputRef.current.scrollHeight
  }, [output])

  const content = (
    <>
      {!connected ? <Alert type="warning" showIcon message="连接中或未找到集群节点" style={{ marginBottom: 8 }} /> : null}
      <div ref={outputRef} style={{
        background: '#0f172a', color: '#dbeafe', padding: 12, height: 420, overflow: 'auto',
        fontFamily: 'Consolas, monospace', fontSize: 13, whiteSpace: 'pre-wrap', wordBreak: 'break-all',
      }}>{output}</div>
      <Input
        value={command}
        onChange={(e) => setCommand(e.target.value)}
        onPressEnter={() => {
          if (wsRef.current?.readyState === WebSocket.OPEN) wsRef.current.send(command + '\n')
          setCommand('')
        }}
        placeholder="输入命令后回车（通过集群节点的 kubectl exec 执行）"
        disabled={!connected}
        style={{ marginTop: 8, fontFamily: 'monospace' }}
      />
    </>
  )
  if (embedded) return content
  return (
    <Modal
      title={`Pod 终端：${target ? `${target.namespace}/${target.pod}` : ''}`}
      open={!!target}
      onCancel={onClose}
      width={860}
      footer={<Space>
        <Button onClick={onClose}>关闭</Button>
        <Button danger onClick={() => wsRef.current?.close()}>断开连接</Button>
      </Space>}
    >
      {content}
    </Modal>
  )
}
