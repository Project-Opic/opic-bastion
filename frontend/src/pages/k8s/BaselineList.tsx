import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  Button, Checkbox, ConfigProvider, Input, InputNumber, Modal, Pagination, Select, Tooltip, message,
} from 'antd'
import {
  DeleteOutlined, EditOutlined, MenuFoldOutlined, MenuUnfoldOutlined, PlusOutlined,
  ReloadOutlined, SearchOutlined, ToolOutlined,
} from '@ant-design/icons'
import { baselineApi, type K8sOS, type K8sVersion, type OSBody, type VersionBody } from '../../api/k8s/baseline'
import '../../styles/k8s-ux.css'
import '../../styles/k8s-baseline.css'

/** 左侧配置分类：与参照站 k8s_config 的两个分区一一对应。 */
type Category = 'versions' | 'systems'

const CATEGORIES: Array<{ code: Category; name: string; description: string }> = [
  {
    code: 'versions',
    name: '版本对应关系',
    description: '维护 Kubernetes 与 kubeasz 的配套版本，部署向导按此处配置展示可选版本。',
  },
  {
    code: 'systems',
    name: '支持的操作系统',
    description: '维护部署集群时支持的操作系统清单，部署向导按此处配置展示可选系统。',
  },
]

const PAGE_SIZE = 10

type FormState = {
  kubernetes_version: string
  kubeasz_version: string
  supported_system_ids: number[]
  os_type: string
  version: string
  notes_url: string
  sort_order: number
  is_active: boolean
  remark: string
}

const EMPTY_FORM: FormState = {
  kubernetes_version: '',
  kubeasz_version: '',
  supported_system_ids: [],
  os_type: '',
  version: '',
  notes_url: '',
  sort_order: 0,
  is_active: true,
  remark: '',
}

type ConfirmState = {
  open: boolean
  title: string
  message: string
  confirmText: string
  loading: boolean
  run: null | (() => Promise<void>)
}

const EMPTY_CONFIRM: ConfirmState = {
  open: false, title: '', message: '', confirmText: '确认', loading: false, run: null,
}

export default function BaselineList() {
  const [category, setCategory] = useState<Category>('versions')
  const [collapsed, setCollapsed] = useState(false)
  const [rows, setRows] = useState<Array<K8sVersion | K8sOS>>([])
  const [catalog, setCatalog] = useState<K8sOS[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [keyword, setKeyword] = useState('')
  const [loading, setLoading] = useState(false)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [feedback, setFeedback] = useState('')
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Array<K8sVersion | K8sOS>[number] | null>(null)
  const [form, setForm] = useState<FormState>(EMPTY_FORM)
  const [confirm, setConfirm] = useState<ConfirmState>(EMPTY_CONFIRM)
  const [messageApi, contextHolder] = message.useMessage()

  const currentCategory = useMemo(
    () => CATEGORIES.find((item) => item.code === category) ?? CATEGORIES[0],
    [category],
  )

  const activeCount = useMemo(() => rows.filter((item) => item.is_active).length, [rows])

  const systemGroups = useMemo(() => {
    const groups: Array<{ type: string; systems: K8sOS[] }> = []
    for (const system of catalog) {
      let group = groups.find((item) => item.type === system.os_type)
      if (!group) {
        group = { type: system.os_type, systems: [] }
        groups.push(group)
      }
      group.systems.push(system)
    }
    return groups
  }, [catalog])

  const activeSystemIds = useMemo(
    () => catalog.filter((item) => item.is_active).map((item) => item.id),
    [catalog],
  )
  const selectedActiveCount = useMemo(
    () => form.supported_system_ids.filter((id) => activeSystemIds.includes(id)).length,
    [form.supported_system_ids, activeSystemIds],
  )

  /// 短暂展示操作反馈，与参照站的 1.6s 顶部提示一致。
  const flash = useCallback((text: string) => {
    setFeedback(text)
    window.setTimeout(() => setFeedback((cur) => (cur === text ? '' : cur)), 1600)
  }, [])

  const load = useCallback(async (targetCategory: Category, targetPage: number, targetKeyword: string) => {
    setLoading(true)
    setError('')
    try {
      const params = { page: targetPage, size: PAGE_SIZE, q: targetKeyword.trim() || undefined }
      const payload = targetCategory === 'versions'
        ? await baselineApi.versions(params)
        : await baselineApi.systems(params)
      setRows(payload.list ?? [])
      setTotal(payload.total ?? 0)
    } catch (reason) {
      setRows([])
      setTotal(0)
      setError(reason instanceof Error ? reason.message.replace(/^\[[A-Z0-9]+\]\s*/, '') : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [])

  /// 版本编辑需要完整的操作系统目录（含已停用项），单独读取一次。
  const loadCatalog = useCallback(async () => {
    try {
      const payload = await baselineApi.systems({ page: 1, size: 200 })
      setCatalog(payload.list ?? [])
    } catch {
      setCatalog([])
    }
  }, [])

  useEffect(() => {
    void load('versions', 1, '')
    void loadCatalog()
  }, [load, loadCatalog])

  const switchCategory = (code: Category) => {
    if (code === category) return
    setCategory(code)
    setKeyword('')
    setPage(1)
    setRows([])
    setTotal(0)
    void load(code, 1, '')
  }

  const search = () => {
    setPage(1)
    void load(category, 1, keyword)
  }

  const openCreate = () => {
    setEditing(null)
    setForm({ ...EMPTY_FORM })
    setError('')
    setModalOpen(true)
  }

  const openEdit = (row: K8sVersion | K8sOS) => {
    const isOS = category === 'systems'
    setEditing(row)
    setForm({
      kubernetes_version: isOS ? '' : (row as K8sVersion).kubernetes_version,
      kubeasz_version: isOS ? '' : (row as K8sVersion).kubeasz_version,
      supported_system_ids: isOS ? [] : [...((row as K8sVersion).supported_system_ids ?? [])],
      os_type: isOS ? (row as K8sOS).os_type : '',
      version: isOS ? (row as K8sOS).version : '',
      notes_url: isOS ? ((row as K8sOS).notes_url ?? '') : '',
      sort_order: row.sort_order ?? 0,
      is_active: !!row.is_active,
      remark: row.remark ?? '',
    })
    setError('')
    setModalOpen(true)
  }

  const closeModal = () => {
    if (saving) return
    setModalOpen(false)
    setEditing(null)
  }

  const toggleSystem = (id: number, checked: boolean) => {
    setForm((cur) => ({
      ...cur,
      supported_system_ids: checked
        ? Array.from(new Set([...cur.supported_system_ids, id]))
        : cur.supported_system_ids.filter((item) => item !== id),
    }))
  }

  /// 保存前做与参照站一致的必填校验；失败时给出顶部反馈而非静默。
  const submit = async () => {
    if (category === 'versions') {
      if (!form.kubernetes_version.trim() || !form.kubeasz_version.trim()) {
        flash('请填写 Kubernetes 版本和 kubeasz 版本')
        return
      }
    } else if (!form.os_type.trim() || !form.version.trim()) {
      flash('请填写操作系统类型和版本')
      return
    }
    setSaving(true)
    setError('')
    try {
      const common = {
        is_active: form.is_active,
        sort_order: Number(form.sort_order) || 0,
        remark: form.remark.trim(),
      }
      if (category === 'versions') {
        const payload: VersionBody = {
          ...common,
          kubernetes_version: form.kubernetes_version.trim(),
          kubeasz_version: form.kubeasz_version.trim(),
          supported_system_ids: [...form.supported_system_ids],
        }
        if (editing) await baselineApi.updateVersion(editing.id, payload)
        else await baselineApi.createVersion(payload)
      } else {
        const payload: OSBody = {
          ...common,
          os_type: form.os_type.trim(),
          version: form.version.trim(),
          notes_url: form.notes_url.trim(),
        }
        if (editing) await baselineApi.updateOS(editing.id, payload)
        else await baselineApi.createOS(payload)
      }
      setModalOpen(false)
      setEditing(null)
      flash(editing ? '配置已更新' : '配置已新增')
      messageApi.success(editing ? '配置已更新' : '配置已新增')
      await load(category, page, keyword)
      await loadCatalog()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message.replace(/^\[[A-Z0-9]+\]\s*/, '') : '保存失败')
    } finally {
      setSaving(false)
    }
  }

  const askDelete = (row: K8sVersion | K8sOS) => {
    const label = category === 'versions'
      ? `${(row as K8sVersion).kubernetes_version} / ${(row as K8sVersion).kubeasz_version}`
      : (row as K8sOS).name
    setConfirm({
      open: true,
      title: '删除配置',
      message: `确认删除「${label}」？删除后部署向导将不再展示该配置。`,
      confirmText: '确认删除',
      loading: false,
      run: async () => {
        if (category === 'versions') await baselineApi.deleteVersion(row.id)
        else await baselineApi.deleteOS(row.id)
        flash('配置已删除')
        await load(category, page, keyword)
        await loadCatalog()
      },
    })
  }

  const runConfirm = async () => {
    if (!confirm.run) return
    setConfirm((cur) => ({ ...cur, loading: true }))
    try {
      await confirm.run()
      setConfirm(EMPTY_CONFIRM)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message.replace(/^\[[A-Z0-9]+\]\s*/, '') : '操作失败')
      setConfirm((cur) => ({ ...cur, loading: false }))
    }
  }

  const rowTitle = (row: K8sVersion | K8sOS) =>
    category === 'versions' ? `Kubernetes ${(row as K8sVersion).kubernetes_version}` : (row as K8sOS).os_type
  const rowSubtitle = (row: K8sVersion | K8sOS) =>
    category === 'versions' ? `kubeasz ${(row as K8sVersion).kubeasz_version}` : (row as K8sOS).version
  const rowUpdatedAt = (row: K8sVersion | K8sOS) => row.updated_at || '—'

  return (
    <ConfigProvider button={{ autoInsertSpace: false }}>
      <div className="k8s-baseline k8s-ux">
      {contextHolder}
      <div className={`k8s-baseline-workspace${collapsed ? ' is-collapsed' : ''}`}>
        <aside className="k8s-baseline-aside">
          <header className="k8s-baseline-aside-head">
            {!collapsed ? (
              <div>
                <span>配置分类</span>
                <small>共 {CATEGORIES.length} 类</small>
              </div>
            ) : null}
            <Tooltip title={collapsed ? '展开配置分类' : '折叠配置分类'}>
              <button
                type="button"
                className="k8s-baseline-collapse"
                aria-label={collapsed ? '展开配置分类' : '折叠配置分类'}
                aria-expanded={!collapsed}
                onClick={() => setCollapsed((cur) => !cur)}
              >
                {collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
              </button>
            </Tooltip>
          </header>
          {!collapsed ? (
            <div className="k8s-baseline-tree">
              {CATEGORIES.map((item) => (
                <button
                  key={item.code}
                  type="button"
                  className={`k8s-baseline-cat${category === item.code ? ' active' : ''}`}
                  onClick={() => switchCategory(item.code)}
                >
                  <span className="name" title={item.name}>{item.name}</span>
                  {category === item.code ? <b>{total}</b> : null}
                </button>
              ))}
            </div>
          ) : null}
        </aside>

        <section className="k8s-baseline-pane">
          <header className="k8s-baseline-head">
            <div className="k8s-baseline-head-main">
              <span className="k8s-baseline-head-icon"><ToolOutlined /></span>
              <div>
                <h2>{currentCategory.name}</h2>
                <p>{currentCategory.description}</p>
              </div>
            </div>
            <div className="k8s-baseline-head-stats">
              <span>共 <b>{total}</b> 项</span>
              <span>本页启用 <b>{activeCount}</b> 项</span>
            </div>
          </header>

          {error ? (
            <div className="k8s-baseline-alert" role="alert">
              <strong>操作失败</strong>
              <span>{error}</span>
              <button type="button" onClick={() => setError('')}>关闭</button>
            </div>
          ) : null}

          <div className="k8s-baseline-toolbar">
            <Button type="primary" onClick={openCreate}>
              <PlusOutlined />新增配置
            </Button>
            <label className="k8s-baseline-search">
              <SearchOutlined />
              <input
                value={keyword}
                placeholder={category === 'versions' ? '搜索 Kubernetes 版本、kubeasz 版本' : '搜索操作系统类型、版本'}
                onChange={(event) => setKeyword(event.target.value)}
                onKeyDown={(event) => { if (event.key === 'Enter') search() }}
              />
            </label>
            <div className="k8s-baseline-toolbar-actions">
              <Button type="primary" disabled={loading} onClick={search}>查询</Button>
              <Button loading={loading} onClick={() => void load(category, page, keyword)}>
                <ReloadOutlined />刷新
              </Button>
              {feedback ? <span className="k8s-baseline-feedback">{feedback}</span> : null}
            </div>
          </div>

          <div className="k8s-baseline-table">
            <div className="k8s-baseline-row head">
              <span className="seq">序号</span>
              <span>{category === 'versions' ? 'Kubernetes 版本' : '操作系统类型'}</span>
              <span>{category === 'versions' ? 'kubeasz 版本' : '版本'}</span>
              <span>排序</span>
              <span>状态</span>
              <span>更新时间</span>
              <span>操作</span>
            </div>
            {loading ? (
              <p className="k8s-baseline-empty">加载中...</p>
            ) : rows.length === 0 ? (
              <p className="k8s-baseline-empty">该分类下暂无配置，请点击「新增配置」添加。</p>
            ) : rows.map((row, index) => (
              <div className="k8s-baseline-row" key={row.id}>
                <span className="seq">{(page - 1) * PAGE_SIZE + index + 1}</span>
                <span title={rowTitle(row)}><strong>{rowTitle(row)}</strong></span>
                <span title={rowSubtitle(row)}>{rowSubtitle(row)}</span>
                <span>{row.sort_order}</span>
                <span>
                  <b className={`k8s-baseline-badge ${row.is_active ? 'healthy' : 'offline'}`}>
                    {row.is_active ? '启用' : '停用'}
                  </b>
                </span>
                <span className="muted">{rowUpdatedAt(row)}</span>
                <span className="row-actions">
                  <button type="button" className="k8s-baseline-action" title="编辑" onClick={() => openEdit(row)}>
                    <EditOutlined />编辑
                  </button>
                  <button type="button" className="k8s-baseline-action danger" title="删除" onClick={() => askDelete(row)}>
                    <DeleteOutlined />删除
                  </button>
                </span>
              </div>
            ))}
          </div>

          <div className="k8s-baseline-pager">
            <span>
              每页 {PAGE_SIZE} 条，显示 {total === 0 ? '0-0' : `${(page - 1) * PAGE_SIZE + 1}-${Math.min(page * PAGE_SIZE, total)}`} / 共 {total} 条
            </span>
            <Pagination
              current={page}
              pageSize={PAGE_SIZE}
              total={total}
              showSizeChanger={false}
              showQuickJumper
              size="small"
              onChange={(target) => { setPage(target); void load(category, target, keyword) }}
            />
          </div>
        </section>
      </div>

      <Modal
        open={modalOpen}
        title={editing ? '编辑配置' : '新增配置'}
        width={860}
        onCancel={closeModal}
        maskClosable={false}
        className="k8s-baseline-editor"
        footer={[
          <Button key="cancel" onClick={closeModal}>取消</Button>,
          <Button key="ok" type="primary" loading={saving} onClick={() => void submit()}>
            {saving ? '保存中...' : '保存'}
          </Button>,
        ]}
      >
        <p className="k8s-baseline-editor-desc">
          {category === 'versions'
            ? '维护 Kubernetes、kubeasz 与节点操作系统的兼容关系。'
            : '维护可用于集群部署的节点操作系统。'}
        </p>
        <div className="k8s-baseline-form">
          {category === 'versions' ? (
            <>
              <label>
                <span>Kubernetes 版本</span>
                <Input
                  value={form.kubernetes_version}
                  placeholder="例如 1.36"
                  onChange={(event) => setForm((cur) => ({ ...cur, kubernetes_version: event.target.value }))}
                />
              </label>
              <label>
                <span>kubeasz 版本</span>
                <Input
                  value={form.kubeasz_version}
                  placeholder="例如 3.7.0"
                  onChange={(event) => setForm((cur) => ({ ...cur, kubeasz_version: event.target.value }))}
                />
              </label>
              <div className="k8s-baseline-form-full k8s-os-field">
                <header className="k8s-os-head">
                  <div>
                    <strong>支持的操作系统</strong>
                    <span>部署向导会根据此处映射动态过滤操作系统。</span>
                  </div>
                  <div className="k8s-os-summary">
                    <span>已选择 <b>{selectedActiveCount}</b> / {activeSystemIds.length}</span>
                    <button
                      type="button"
                      onClick={() => setForm((cur) => ({ ...cur, supported_system_ids: [...activeSystemIds] }))}
                    >全选可用</button>
                    <button
                      type="button"
                      onClick={() => setForm((cur) => ({ ...cur, supported_system_ids: [] }))}
                    >清空</button>
                  </div>
                </header>
                <div className="k8s-os-groups">
                  {systemGroups.length === 0 ? <p className="k8s-os-empty">暂无操作系统，请先在「支持的操作系统」中新增。</p> : null}
                  {systemGroups.map((group) => (
                    <section className="k8s-os-card" key={group.type}>
                      <header>
                        <b>{group.type}</b>
                        <small>{group.systems.filter((item) => item.is_active).length} 个版本</small>
                      </header>
                      <div>
                        {group.systems.map((system) => {
                          const selected = form.supported_system_ids.includes(system.id)
                          return (
                            <label
                              key={system.id}
                              className={`k8s-os-chip${selected ? ' selected' : ''}${system.is_active ? '' : ' disabled'}`}
                            >
                              <Checkbox
                                checked={selected}
                                disabled={!system.is_active}
                                onChange={(event) => toggleSystem(system.id, event.target.checked)}
                              />
                              <span>{system.version}</span>
                              {system.is_active ? null : <em>已停用</em>}
                            </label>
                          )
                        })}
                      </div>
                    </section>
                  ))}
                </div>
              </div>
            </>
          ) : (
            <>
              <label>
                <span>操作系统类型</span>
                <Input
                  value={form.os_type}
                  placeholder="例如 Ubuntu"
                  onChange={(event) => setForm((cur) => ({ ...cur, os_type: event.target.value }))}
                />
              </label>
              <label>
                <span>版本</span>
                <Input
                  value={form.version}
                  placeholder="例如 24.04"
                  onChange={(event) => setForm((cur) => ({ ...cur, version: event.target.value }))}
                />
              </label>
              <label className="k8s-baseline-form-full">
                <span>说明链接</span>
                <Input
                  value={form.notes_url}
                  placeholder="安装注意事项文档地址，可留空"
                  onChange={(event) => setForm((cur) => ({ ...cur, notes_url: event.target.value }))}
                />
              </label>
            </>
          )}
          <label>
            <span>状态</span>
            <Select
              value={form.is_active ? 'true' : 'false'}
              options={[{ value: 'true', label: '启用' }, { value: 'false', label: '停用' }]}
              onChange={(value) => setForm((cur) => ({ ...cur, is_active: value === 'true' }))}
            />
          </label>
          <label>
            <span>排序</span>
            <InputNumber
              style={{ width: '100%' }}
              value={form.sort_order}
              placeholder="数值越小越靠前"
              onChange={(value) => setForm((cur) => ({ ...cur, sort_order: Number(value) || 0 }))}
            />
          </label>
          <label className="k8s-baseline-form-full">
            <span>备注</span>
            <Input.TextArea
              rows={3}
              value={form.remark}
              placeholder="版本适配说明或升级注意事项，可留空。"
              onChange={(event) => setForm((cur) => ({ ...cur, remark: event.target.value }))}
            />
          </label>
        </div>
      </Modal>

      <Modal
        open={confirm.open}
        title={confirm.title}
        width={460}
        onCancel={() => { if (!confirm.loading) setConfirm(EMPTY_CONFIRM) }}
        maskClosable={false}
        footer={[
          <Button key="cancel" onClick={() => setConfirm(EMPTY_CONFIRM)} disabled={confirm.loading}>取消</Button>,
          <Button key="ok" danger type="primary" loading={confirm.loading} onClick={() => void runConfirm()}>
            {confirm.confirmText}
          </Button>,
        ]}
      >
        <p className="k8s-baseline-confirm-text">{confirm.message}</p>
      </Modal>
      </div>
    </ConfigProvider>
  )
}
