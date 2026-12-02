import { Button, Dropdown, Tooltip, type MenuProps } from 'antd'
import { EllipsisOutlined } from '@ant-design/icons'
import type { ReactNode } from 'react'

export interface K8sActionItem {
  key: string
  label: string
  icon?: ReactNode
  danger?: boolean
}

interface Props {
  items: K8sActionItem[]
  onAction: (key: string) => void
  title?: string
}

/** 参照站操作列：34x34 图标按钮 + 带图标的浮动子菜单（危险项红色）。 */
export default function K8sActionMenu({ items, onAction, title = '更多操作' }: Props) {
  const menu: MenuProps = {
    items: items.map((item) => ({
      key: item.key,
      label: item.label,
      icon: item.icon,
      danger: item.danger,
    })),
    onClick: ({ key }) => onAction(String(key)),
  }
  return (
    <Dropdown menu={menu} trigger={['click']} placement="bottomRight" arrow={false}>
      <Tooltip title={title}>
        <Button className="k8s-more-btn" type="text" size="small" icon={<EllipsisOutlined />}
          aria-label={title} onClick={(e) => e.stopPropagation()} />
      </Tooltip>
    </Dropdown>
  )
}
