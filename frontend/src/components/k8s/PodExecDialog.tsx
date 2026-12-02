import { useEffect, useState } from 'react'
import { Alert, Button, Modal, Select } from 'antd'
import { resourceApi } from '../../api/k8s/resource'
import PodTerminal from '../../pages/k8s/PodTerminal'

export interface PodExecTarget {
  cluster?: number
  namespace: string
  pod: string
  containers: string[]
}

interface Props {
  target: PodExecTarget | null
  onClose: () => void
}

/** 参照站「进入容器」：先确认（交互写入审计），再打开带容器选择的终端弹窗。 */
export default function PodExecDialog({ target, onClose }: Props) {
  const [confirmed, setConfirmed] = useState(false)
  const [container, setContainer] = useState<string | undefined>()
  const [reason, setReason] = useState('')
  const [checking, setChecking] = useState(false)

  useEffect(() => {
    setConfirmed(false)
    setReason('')
    setContainer(target?.containers.length === 1 ? target.containers[0] : undefined)
  }, [target])

  const close = () => { setConfirmed(false); onClose() }

  const confirm = async () => {
    if (!target) return
    setChecking(true)
    try {
      const result = await resourceApi.podExecPreflight(target.cluster)
      if (!result.available) { setReason(result.reason || '当前集群不具备进入容器的条件'); return }
      setConfirmed(true)
    } catch (error) {
      setReason(error instanceof Error ? error.message : String(error))
    } finally {
      setChecking(false)
    }
  }

  return (
    <>
      <Modal title="进入 Pod 容器" open={!!target && !confirmed} onCancel={close} okText="确认进入" cancelText="取消"
        confirmLoading={checking} onOk={() => void confirm()}>
        <p>确认进入 {target?.namespace}/{target?.pod}？交互式命令会写入 K8s 审计。</p>
        {reason ? <Alert type="warning" showIcon message="无法进入容器" description={reason} /> : null}
      </Modal>
      <Modal title={target ? `进入容器 / ${target.namespace}/${target.pod}` : '进入容器'}
        open={!!target && confirmed} onCancel={close} width={980}
        footer={<Button onClick={close}>关闭</Button>}>
        {target ? (
          <div>
            <div className="k8s-filter-bar">
              <span className="k8s-pill">命名空间：<b>{target.namespace}</b></span>
              <span className="k8s-pill">Pod：<b>{target.pod}</b></span>
              <label>容器 <Select allowClear style={{ width: 240 }} value={container} onChange={setContainer}
                placeholder="默认容器" options={target.containers.map((c) => ({ value: c, label: c }))} /></label>
            </div>
            <PodTerminal embedded target={{ cluster: target.cluster, namespace: target.namespace,
              pod: target.pod, container }} onClose={close} />
          </div>
        ) : null}
      </Modal>
    </>
  )
}
