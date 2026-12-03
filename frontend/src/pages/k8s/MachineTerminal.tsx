import { Alert, Button, Modal, Space } from 'antd'
import { useEffect } from 'react'
import { getToken } from '../../api/request'
import { useXtermTerminal } from '../../components/k8s/useXtermTerminal'
import '../../styles/k8s-terminal.css'

interface Props {
  machineId: number | null
  machineName?: string
  onClose: () => void
}

/** 机器 SSH 真终端：xterm.js ↔ WebSocket ↔ x/crypto/ssh 的 PTY 字节流。 */
export default function MachineTerminal({ machineId, machineName, onClose }: Props) {
  const { hostRef, connected, dimensions, connect, disconnect, reset } = useXtermTerminal()

  useEffect(() => {
    if (!machineId) {
      disconnect(true)
      return
    }
    reset()
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    // 首屏按当前终端尺寸建 PTY（未初始化时用兜底值），连上后再 syncSizeNow 校正。
    const { cols, rows } = dimensions()
    const params = new URLSearchParams({
      token: getToken() ?? '',
      cols: String(cols),
      rows: String(rows),
    })
    const url = `${protocol}//${window.location.host}/api/v1/machines/servers/${machineId}/ssh?${params.toString()}`
    let cancelled = false
    const raf = requestAnimationFrame(() => {
      if (!cancelled) connect(url)
    })
    return () => {
      cancelled = true
      cancelAnimationFrame(raf)
      disconnect(true)
    }
  }, [machineId, dimensions, connect, disconnect, reset])

  return (
    <Modal
      title={`SSH 终端：${machineName ?? machineId}`}
      open={!!machineId}
      onCancel={onClose}
      width={980}
      footer={
        <Space>
          <Button onClick={onClose}>关闭</Button>
          <Button danger onClick={() => disconnect()}>断开连接</Button>
        </Space>
      }
    >
      {!connected ? (
        <Alert type="info" showIcon message="终端连接中，或会话已结束" style={{ marginBottom: 8 }} />
      ) : null}
      <div className="k8s-xterm-wrap">
        <div ref={hostRef} className="k8s-xterm-host" />
      </div>
    </Modal>
  )
}
