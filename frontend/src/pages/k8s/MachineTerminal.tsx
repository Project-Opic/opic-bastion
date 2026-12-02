import { useEffect, useRef, useState } from 'react'
import { Alert, Button, Input, Modal, Space } from 'antd'
import { getToken } from '../../api/request'

interface Props {
  machineId: number | null
  machineName?: string
  onClose: () => void
}

/** 机器 SSH Web 终端：浏览器原生 WebSocket ↔ 后端最小 RFC6455 ↔ x/crypto/ssh。 */
export default function MachineTerminal({ machineId, machineName, onClose }: Props) {
  const [output, setOutput] = useState('')
  const [command, setCommand] = useState('')
  const [connected, setConnected] = useState(false)
  const wsRef = useRef<WebSocket | null>(null)
  const outputRef = useRef<HTMLDivElement | null>(null)

  useEffect(() => {
    if (!machineId) return
    setOutput('正在连接…')
    setConnected(false)
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const token = encodeURIComponent(getToken() ?? '')
    const socket = new WebSocket(
      `${protocol}//${window.location.host}/api/v1/machines/servers/${machineId}/ssh?token=${token}`,
    )
    wsRef.current = socket
    socket.onopen = () => setConnected(true)
    socket.onmessage = (event) => {
      setOutput((prev) => (prev + String(event.data)).slice(-200000))
    }
    socket.onerror = () => setOutput((prev) => prev + '\r\n[WebSocket 错误]')
    socket.onclose = () => {
      setConnected(false)
      setOutput((prev) => prev + '\r\n[连接已关闭]\r\n')
    }
    return () => {
      socket.close()
      wsRef.current = null
    }
  }, [machineId])

  useEffect(() => {
    if (outputRef.current) outputRef.current.scrollTop = outputRef.current.scrollHeight
  }, [output])

  const send = () => {
    const value = command
    setCommand('')
    if (!wsRef.current || wsRef.current.readyState !== WebSocket.OPEN) return
    wsRef.current.send(value + '\n')
  }

  return (
    <Modal
      title={`SSH 终端：${machineName ?? machineId}`}
      open={!!machineId}
      onCancel={onClose}
      width={860}
      footer={
        <Space>
          <Button onClick={onClose}>关闭</Button>
          <Button danger onClick={() => wsRef.current?.close()}>断开连接</Button>
        </Space>
      }
    >
      {!connected ? <Alert type="warning" showIcon message="连接中或未托管 SSH 密码" style={{ marginBottom: 8 }} /> : null}
      <div
        ref={outputRef}
        style={{
          background: '#1f1f1f', color: '#d9d9d9', padding: 12, height: 420, overflow: 'auto',
          fontFamily: 'monospace', fontSize: 13, whiteSpace: 'pre-wrap', wordBreak: 'break-all',
        }}
      >
        {output}
      </div>
      <Input
        value={command}
        onChange={(e) => setCommand(e.target.value)}
        onPressEnter={send}
        placeholder="输入命令后回车（例如：hostname; uptime）"
        disabled={!connected}
        style={{ marginTop: 8, fontFamily: 'monospace' }}
      />
    </Modal>
  )
}
