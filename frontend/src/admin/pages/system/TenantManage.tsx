// 租户管理(gopherforge 系统管理:租户 + 套餐绑定 + 用户归属)。
// 有效用户上限 = min(租户 max_users, 套餐 user_limit),0 视为不限(后端计算并回传)。
import { useCallback, useEffect, useState } from 'react'
import {
  Alert, Button, Card, Col, DatePicker, Drawer, Form, Input, InputNumber, Modal, Popconfirm, Row, Select, Space,
  Statistic, Table, Tag, Tooltip, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  ApartmentOutlined, DeleteOutlined, EditOutlined, PlusOutlined, ReloadOutlined, TeamOutlined, UserAddOutlined,
} from '@ant-design/icons'
import dayjs from 'dayjs'
import {
  tenantApi, tenantPackageApi, type TenantPackageRow, type TenantRow, type TenantStats, type TenantUserRow,
} from '../../../api/tenant'
import { userApi } from '../../../api/system'
import TableToolbar from '../../components/TableToolbar'

const PLAN: Record<string, { color: string; label: string }> = {
  free: { color: 'default', label: '基础版' },
  pro: { color: 'blue', label: '专业版' },
  enterprise: { color: 'gold', label: '旗舰版' },
}

export default function TenantManage() {
  const [rows, setRows] = useState<TenantRow[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [keyword, setKeyword] = useState('')
  const [loading, setLoading] = useState(false)
  const [stats, setStats] = useState<TenantStats | null>(null)
  const [packages, setPackages] = useState<TenantPackageRow[]>([])

  const [open, setOpen] = useState(false)
  const [editId, setEditId] = useState(0)
  const [form] = Form.useForm()

  const [userTarget, setUserTarget] = useState<TenantRow | null>(null)
  const [users, setUsers] = useState<TenantUserRow[]>([])
  const [usersLoading, setUsersLoading] = useState(false)
  const [allUsers, setAllUsers] = useState<{ label: string; value: string }[]>([])
  const [bindOpen, setBindOpen] = useState(false)
  const [bindForm] = Form.useForm()

  const load = useCallback((p: number, kw = keyword) => {
    setLoading(true)
    tenantApi
      .list(p, 15, kw)
      .then((r) => {
        setRows(r.list ?? [])
        setTotal(r.total ?? 0)
      })
      .finally(() => setLoading(false))
  }, [keyword])

  const loadStats = useCallback(() => {
    tenantApi.stats().then(setStats).catch(() => setStats(null))
  }, [])

  useEffect(() => {
    load(1)
    loadStats()
    tenantPackageApi.list().then((r) => setPackages(r ?? [])).catch(() => setPackages([]))
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const openForm = (row?: TenantRow) => {
    setEditId(row?.id ?? 0)
    form.setFieldsValue(
      row
        ? { ...row, expire_at: row.expire_at ? dayjs(row.expire_at) : null }
        : { code: '', name: '', plan: 'free', max_users: 0, package_id: undefined, contact: '', phone: '', email: '', expire_at: null, remark: '', status: 1 },
    )
    setOpen(true)
  }

  const submit = async () => {
    const v = await form.validateFields()
    await tenantApi.save(editId, {
      ...v,
      package_id: v.package_id ?? 0,
      expire_at: v.expire_at ? dayjs(v.expire_at).format('YYYY-MM-DD') : '',
    } as Partial<TenantRow>)
    message.success(editId ? '已保存' : '已创建租户')
    setOpen(false)
    load(editId ? page : 1)
    loadStats()
  }

  const openUsers = (row: TenantRow) => {
    setUserTarget(row)
    setUsersLoading(true)
    tenantApi
      .users(row.id, 1, 100)
      .then((r) => setUsers(r.list ?? []))
      .finally(() => setUsersLoading(false))
    if (allUsers.length === 0) {
      userApi
        .list({ page: 1, size: 200 })
        .then((r) => setAllUsers((r.list ?? []).map((u) => ({ label: `${u.real_name || u.username}(${u.username})`, value: u.username }))))
        .catch(() => setAllUsers([]))
    }
  }

  const reloadUsers = () => {
    if (!userTarget) return
    tenantApi.users(userTarget.id, 1, 100).then((r) => setUsers(r.list ?? []))
    load(page)
    loadStats()
  }

  const bind = async () => {
    if (!userTarget) return
    const v = await bindForm.validateFields()
    const res = await tenantApi.bindUsers(userTarget.id, v.usernames)
    message.success(`已迁入 ${res.bound} 个用户${res.skipped ? `,跳过 ${res.skipped} 个` : ''}`)
    setBindOpen(false)
    bindForm.resetFields()
    reloadUsers()
  }

  const columns: ColumnsType<TenantRow> = [
    { title: '租户编码', dataIndex: 'code', width: 130 },
    {
      title: '名称',
      dataIndex: 'name',
      width: 160,
      render: (v: string, row) => (
        <Space size={6}>
          <span>{v}</span>
          {row.code === 'default' && <Tag color="blue">默认</Tag>}
        </Space>
      ),
    },
    {
      title: '计费方案',
      dataIndex: 'plan',
      width: 110,
      render: (v: string) => <Tag color={PLAN[v]?.color}>{PLAN[v]?.label ?? v}</Tag>,
    },
    {
      title: '权限套餐',
      dataIndex: 'package_name',
      width: 140,
      render: (v: string) => v || <span style={{ opacity: 0.5 }}>未绑定</span>,
    },
    {
      title: '用户数 / 上限',
      width: 140,
      render: (_: unknown, row) => (
        <Tooltip title={`租户上限 ${row.max_users || '不限'} · 套餐上限 ${row.package_user_limit || '不限'}`}>
          <span style={{ color: row.effective_user_limit > 0 && row.user_count >= row.effective_user_limit ? '#ef4444' : undefined }}>
            {row.user_count} / {row.effective_user_limit || '不限'}
          </span>
        </Tooltip>
      ),
    },
    { title: '联系人', dataIndex: 'contact', width: 110, render: (v: string) => v || '-' },
    {
      title: '到期日',
      dataIndex: 'expire_at',
      width: 120,
      render: (v: string) => (v ? v : <span style={{ opacity: 0.5 }}>长期</span>),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 90,
      render: (v: number) => (v === 1 ? <Tag color="green">启用</Tag> : <Tag>停用</Tag>),
    },
    {
      title: '操作',
      width: 170,
      fixed: 'right',
      render: (_: unknown, row) => (
        <Space size={2}>
          <Button size="small" type="text" icon={<TeamOutlined />} title="成员" onClick={() => openUsers(row)} />
          <Button size="small" type="text" icon={<EditOutlined />} title="编辑" onClick={() => openForm(row)} />
          <Popconfirm
            title="删除该租户？"
            description="租户下仍有用户时不可删除"
            onConfirm={async () => {
              await tenantApi.remove(row.id)
              message.success('已删除')
              load(page)
              loadStats()
            }}
          >
            <Button size="small" type="text" danger icon={<DeleteOutlined />} title="删除" />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="租户管理"
        total={total}
        icon={<ApartmentOutlined />}
        description="租户 = 独立的账号体系与套餐边界;套餐决定权限范围、用户上限与存储配额"
        extra={
          <Space>
            <Input.Search
              allowClear
              placeholder="编码/名称/联系人"
              style={{ width: 220 }}
              onSearch={(v) => {
                setKeyword(v)
                setPage(1)
                load(1, v)
              }}
            />
            <Button icon={<ReloadOutlined />} onClick={() => { load(page); loadStats() }}>刷新</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => openForm()}>新建租户</Button>
          </Space>
        }
      />

      <Row gutter={[16, 16]} style={{ marginTop: 12 }}>
        <Col xs={12} md={6}><Card size="small"><Statistic title="租户总数" value={stats?.overview.total ?? 0} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="启用中" value={stats?.overview.enabled ?? 0} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="未绑定套餐" value={stats?.overview.without_package ?? 0} /></Card></Col>
        <Col xs={12} md={6}>
          <Card size="small">
            <Statistic title="用户归属" value={stats?.users.total ?? 0} suffix={`/ 未归属 ${stats?.users.unbound ?? 0}`} valueStyle={{ fontSize: 20 }} />
          </Card>
        </Col>
      </Row>

      {stats && stats.expiring.length > 0 && (
        <Alert
          style={{ marginTop: 12 }}
          type="warning"
          showIcon
          message={`有 ${stats.expiring.length} 个租户将在 30 天内到期`}
          description={stats.expiring.map((t) => `${t.name}(${t.expire_at})`).join('、')}
        />
      )}

      <Card styles={{ body: { padding: 0 } }} style={{ marginTop: 12 }}>
        <Table<TenantRow>
          rowKey="id"
          size="middle"
          loading={loading}
          columns={columns}
          dataSource={rows}
          scroll={{ x: 'max-content' }}
          pagination={{
            current: page,
            pageSize: 15,
            total,
            showSizeChanger: false,
            onChange: (p) => {
              setPage(p)
              load(p)
            },
          }}
        />
      </Card>

      <Modal
        title={editId ? '编辑租户' : '新建租户'}
        open={open}
        onCancel={() => setOpen(false)}
        onOk={submit}
        destroyOnHidden
        width={680}
      >
        <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
          <Row gutter={12}>
            <Col span={12}>
              <Form.Item name="code" label="租户编码" rules={[{ required: true }, { pattern: /^[a-z0-9-]{2,64}$/, message: '小写字母/数字/中划线' }]}>
                <Input placeholder="如:ign" disabled={editId !== 0} />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="name" label="租户名称" rules={[{ required: true }]}>
                <Input placeholder="如:IGN 创新中心" />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="plan" label="计费方案" rules={[{ required: true }]}>
                <Select options={Object.entries(PLAN).map(([value, v]) => ({ value, label: v.label }))} />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="package_id" label="权限套餐" extra="不选 = 不限;套餐上限与租户上限取较小值">
                <Select
                  allowClear
                  placeholder="选择套餐"
                  options={packages.filter((p) => p.status === 1).map((p) => ({
                    value: p.id,
                    label: `${p.name}(${p.user_limit ? `${p.user_limit} 人` : '不限'})`,
                  }))}
                />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="max_users" label="用户上限(0=按套餐/不限)">
                <InputNumber min={0} max={100000} style={{ width: '100%' }} />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="expire_at" label="到期日(空=长期)">
                <DatePicker style={{ width: '100%' }} />
              </Form.Item>
            </Col>
            <Col span={8}>
              <Form.Item name="contact" label="联系人"><Input /></Form.Item>
            </Col>
            <Col span={8}>
              <Form.Item name="phone" label="联系电话"><Input /></Form.Item>
            </Col>
            <Col span={8}>
              <Form.Item name="email" label="邮箱"><Input /></Form.Item>
            </Col>
            <Col span={24}>
              <Form.Item name="remark" label="备注"><Input.TextArea rows={2} /></Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="status" label="状态">
                <Select options={[{ label: '启用', value: 1 }, { label: '停用', value: 0 }]} />
              </Form.Item>
            </Col>
          </Row>
        </Form>
      </Modal>

      <Drawer
        title={`租户成员 · ${userTarget?.name ?? ''}`}
        open={!!userTarget}
        onClose={() => setUserTarget(null)}
        width={680}
        extra={
          <Space>
            <Button icon={<UserAddOutlined />} onClick={() => setBindOpen(true)}>迁入用户</Button>
          </Space>
        }
      >
        {userTarget && (
          <Alert
            style={{ marginBottom: 12 }}
            type="info"
            showIcon
            message={`当前 ${userTarget.user_count} 人 · 有效上限 ${userTarget.effective_user_limit || '不限'}`}
            description={`租户上限 ${userTarget.max_users || '不限'} · 套餐上限 ${userTarget.package_user_limit || '不限'}`}
          />
        )}
        <Table<TenantUserRow>
          rowKey="id"
          size="small"
          loading={usersLoading}
          dataSource={users}
          pagination={false}
          columns={[
            { title: '用户名', dataIndex: 'username', width: 140 },
            { title: '姓名', dataIndex: 'real_name', width: 120, render: (v: string) => v || '-' },
            { title: '邮箱', dataIndex: 'email', ellipsis: true, render: (v: string) => v || '-' },
            {
              title: '状态',
              dataIndex: 'status',
              width: 90,
              render: (v: number) => (v === 1 ? <Tag color="green">正常</Tag> : <Tag>停用</Tag>),
            },
            {
              title: '操作',
              width: 90,
              render: (_: unknown, row) => (
                <Popconfirm
                  title="移出租户(回到平台侧)？"
                  onConfirm={async () => {
                    if (!userTarget) return
                    await tenantApi.unbindUser(userTarget.id, row.id)
                    message.success('已移出')
                    reloadUsers()
                  }}
                >
                  <Button size="small" type="text" danger>移出</Button>
                </Popconfirm>
              ),
            },
          ]}
        />
      </Drawer>

      <Modal
        title="迁入用户"
        open={bindOpen}
        onCancel={() => setBindOpen(false)}
        onOk={bind}
        destroyOnHidden
      >
        <Alert
          style={{ marginBottom: 12 }}
          type="warning"
          showIcon
          message="迁入会把用户从原租户移动到当前租户;超出有效上限时整批拒绝。"
        />
        <Form form={bindForm} layout="vertical">
          <Form.Item name="usernames" label="选择用户" rules={[{ required: true, message: '请选择用户' }]}>
            <Select mode="multiple" options={allUsers} showSearch optionFilterProp="label" placeholder="可多选" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
