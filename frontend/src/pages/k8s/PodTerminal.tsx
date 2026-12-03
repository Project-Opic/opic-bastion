import { Alert, Button, Modal, Space } from 'antd'
import { useEffect } from 'react'
import { getToken } from '../../api/request'
import { useXtermTerminal } from '../../components/k8s/useXtermTerminal'
import '../../styles/k8s-terminal.css'

interface Props {
  target: { cluster?: number; namespace: string; pod: string; container?: string } | null
  onClose: () => void
  /** 嵌入外层弹窗时只渲染终端区域，由外层负责 Modal 外壳与容器选择。 */
  embedded?: boolean
}

/** Pod 真终端：xterm.js ↔ WebSocket ↔ kubeconfig 直连的 K8s exec 字节流。 */
export default function PodTerminal({ target, onClose, embedded = false }: Props) {
  const { hostRef, connected, connect, disconnect, reset } = useXtermTerminal()
  // 依赖拆成基本字段：外层每次渲染都会构造新的 target 对象，直接依赖它会反复重连。
  const cluster = target?.cluster
  const namespace = target?.namespace
  const pod = target?.pod
  const container = target?.container

  useEffect(() => {
    if (!cluster || !namespace || !pod) {
      disconnect(true)
      return
    }
    reset()
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const params = new URLSearchParams({
      token: getToken() ?? '',
      cluster: String(cluster),
      namespace,
      pod,
      ...(container ? { container } : {}),
    })
    const url = `${protocol}//${window.location.host}/api/v1/k8s/pods/exec?${params.toString()}`
    let cancelled = false
    // 等 Modal 内容排版落地再量尺寸，否则第一屏折行位置是错的。
    const raf = requestAnimationFrame(() => {
      if (!cancelled) connect(url)
    })
    return () => {
      cancelled = true
      cancelAnimationFrame(raf)
      disconnect(true)
    }
  }, [cluster, namespace, pod, container, connect, disconnect, reset])

  const content = (
    <>
      {!connected ? (
        <Alert type="info" showIcon message="终端连接中，或会话已结束" style={{ marginBottom: 8 }} />
      ) : null}
      <div className="k8s-xterm-wrap">
        <div ref={hostRef} className="k8s-xterm-host" />
      </div>
    </>
  )

  if (embedded) return content
  return (
    <Modal
      title={`Pod 终端：${target ? `${target.namespace}/${target.pod}` : ''}`}
      open={!!target}
      onCancel={onClose}
      width={980}
      footer={
        <Space>
          <Button onClick={onClose}>关闭</Button>
          <Button danger onClick={() => disconnect()}>断开连接</Button>
        </Space>
      }
    >
      {content}
    </Modal>
  )
}
