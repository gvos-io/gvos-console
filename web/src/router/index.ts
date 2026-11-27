// Router with permission guards (FR-PLAT-004). meta.permission maps
// 1:1 to the BFF permission codes; unpermitted deep links → /403.
// Tenant users are structurally routed to /portal only.
import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useSession } from '@/store/session'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/Login.vue'),
    meta: { public: true },
  },
  {
    path: '/ops',
    component: () => import('@/views/ops/OpsLayout.vue'),
    redirect: '/ops/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'ops-dashboard',
        component: () => import('@/views/ops/Dashboard.vue'),
        meta: { permission: 'ops.dashboard.read', title: '工作台' },
      },
      {
        path: 'accounts',
        name: 'ops-accounts',
        component: () => import('@/views/ops/Accounts.vue'),
        meta: { permission: 'ops.accounts.read', title: '账户' },
      },
      {
        path: 'accounts/:id',
        name: 'ops-account-detail',
        component: () => import('@/views/ops/AccountDetail.vue'),
        meta: { permission: 'ops.accounts.read', title: '账户详情' },
      },
      {
        path: 'rates',
        name: 'ops-rates',
        component: () => import('@/views/ops/Rates.vue'),
        meta: { permission: 'ops.rates.read', title: '费率表' },
      },
      {
        path: 'rates-editor',
        name: 'ops-rates-editor',
        component: () => import('@/views/ops/RatesEditor.vue'),
        meta: { permission: 'ops.rates.write', title: '费率编辑' },
      },
      {
        path: 'gateways',
        name: 'ops-gateways',
        component: () => import('@/views/ops/Gateways.vue'),
        meta: { permission: 'ops.gateways.read', title: '网关 / LCR' },
      },
      {
        path: 'gateways-editor',
        name: 'ops-gateways-editor',
        component: () => import('@/views/ops/GatewaysEditor.vue'),
        meta: { permission: 'ops.gateways.write', title: '网关编辑' },
      },
      {
        path: 'dids',
        name: 'ops-dids',
        component: () => import('@/views/ops/Dids.vue'),
        meta: { permission: 'ops.dids.read', title: 'DID' },
      },
      {
        path: 'cdrs',
        name: 'ops-cdrs',
        component: () => import('@/views/ops/Cdrs.vue'),
        meta: { permission: 'ops.cdr.read', title: 'CDR 查询' },
      },
      {
        path: 'recording',
        name: 'ops-recording',
        component: () => import('@/views/ops/Recording.vue'),
        meta: { permission: 'ops.recording.read', title: '录音' },
      },
      // Legacy flat paths → risk hub tabs.
      { path: 'risk-rules', redirect: '/ops/risk/rules' },
      { path: 'blocklist', redirect: '/ops/risk/blocklist' },
      { path: 'ipallow', redirect: '/ops/risk/ipallow' },
      {
        path: 'risk',
        component: () => import('@/views/ops/RiskHub.vue'),
        redirect: () => {
          // Prefer first tab the current user can open (guard runs after redirect).
          const raw = localStorage.getItem('gvos_console_user')
          let perms: string[] = []
          try {
            perms = (JSON.parse(raw || '{}') as { perms?: string[] }).perms ?? []
          } catch {
            /* ignore */
          }
          const has = (p: string) => perms.includes('*') || perms.includes(p)
          if (has('ops.risk.read')) return '/ops/risk/rules'
          if (has('ops.blocklist.read')) return '/ops/risk/blocklist'
          if (has('ops.ipallow.read')) return '/ops/risk/ipallow'
          return '/ops/risk/rules'
        },
        meta: { title: '风控与准入' },
        children: [
          {
            path: 'rules',
            name: 'ops-risk',
            component: () => import('@/views/ops/RiskRules.vue'),
            meta: { permission: 'ops.risk.read', title: '风控规则' },
          },
          {
            path: 'blocklist',
            name: 'ops-blocklist',
            component: () => import('@/views/ops/Blocklist.vue'),
            meta: { permission: 'ops.blocklist.read', title: '黑名单' },
          },
          {
            path: 'ipallow',
            name: 'ops-ipallow',
            component: () => import('@/views/ops/IpAllow.vue'),
            meta: { permission: 'ops.ipallow.read', title: 'IP 准入' },
          },
        ],
      },
      {
        path: 'registrations',
        name: 'ops-regs',
        component: () => import('@/views/ops/Registrations.vue'),
        meta: { permission: 'ops.registrations.read', title: '注册镜像' },
      },
      {
        path: 'reports',
        name: 'ops-reports',
        component: () => import('@/views/ops/Reports.vue'),
        meta: { permission: 'ops.reports.read', title: '报表' },
      },
      {
        path: 'webhooks',
        name: 'ops-webhooks',
        component: () => import('@/views/ops/Webhooks.vue'),
        meta: { permission: 'ops.webhooks.read', title: 'Webhook' },
      },
      {
        path: 'axb',
        name: 'ops-axb',
        component: () => import('@/views/ops/Axb.vue'),
        meta: { permission: 'ops.axb.read', title: 'AXB 隐私号' },
      },
      {
        path: 'teardown',
        name: 'ops-teardown',
        component: () => import('@/views/ops/Teardown.vue'),
        meta: { permission: 'ops.teardown.write', title: '强制拆线' },
      },
      {
        path: 'tasks',
        name: 'ops-tasks',
        component: () => import('@/views/ops/Tasks.vue'),
        meta: { permission: 'ops.cdr.read', title: '任务中心' },
      },
      {
        path: 'realtime',
        name: 'ops-realtime',
        component: () => import('@/views/ops/Realtime.vue'),
        meta: { permission: 'ops.dashboard.read', title: '实时看板' },
      },
      {
        path: 'alerts',
        name: 'ops-alerts',
        component: () => import('@/views/ops/Alerts.vue'),
        meta: { permission: 'ops.dashboard.read', title: '告警中心' },
      },
      {
        path: 'keys',
        name: 'ops-keys',
        component: () => import('@/views/ops/Keys.vue'),
        meta: { permission: 'ops.system.read', title: 'API Key' },
      },
      {
        path: 'users',
        name: 'ops-users',
        component: () => import('@/views/ops/Users.vue'),
        meta: { permission: 'ops.users.admin', title: '操作员与角色' },
      },
      {
        path: 'system',
        name: 'ops-system',
        component: () => import('@/views/ops/System.vue'),
        meta: { permission: 'ops.system.read', title: '系统信息' },
      },
      {
        path: 'approvals',
        name: 'ops-approvals',
        component: () => import('@/views/ops/Approvals.vue'),
        meta: { permission: 'ops.accounts.topup', title: '审批 / 工单' },
      },
      {
        path: 'audit',
        name: 'ops-audit',
        component: () => import('@/views/ops/Audit.vue'),
        meta: { permission: 'ops.audit.read', title: '操作审计' },
      },
    ],
  },
  {
    path: '/portal',
    component: () => import('@/views/portal/PortalLayout.vue'),
    redirect: '/portal/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'portal-dashboard',
        component: () => import('@/views/portal/Dashboard.vue'),
        meta: { permission: 'portal.dashboard.read', title: '概览' },
      },
      {
        path: 'accounts',
        name: 'portal-accounts',
        component: () => import('@/views/portal/Accounts.vue'),
        meta: { permission: 'portal.accounts.read', title: '子账户' },
      },
      {
        path: 'cdrs',
        name: 'portal-cdrs',
        component: () => import('@/views/portal/Cdrs.vue'),
        meta: { permission: 'portal.cdr.read', title: '话单' },
      },
      {
        path: 'webhooks',
        name: 'portal-webhooks',
        component: () => import('@/views/portal/Webhooks.vue'),
        meta: { permission: 'portal.webhooks.read', title: 'Webhook' },
      },
      {
        path: 'usage',
        name: 'portal-usage',
        component: () => import('@/views/portal/Usage.vue'),
        meta: { permission: 'portal.packages.read', title: '套餐用量' },
      },
      {
        path: 'settings',
        name: 'portal-settings',
        component: () => import('@/views/portal/Settings.vue'),
        meta: { permission: 'portal.dashboard.read', title: '个人设置' },
      },
    ],
  },
  // Root entry: send "/" to login (guard redirects onward when
  // already signed in) instead of falling into the 404 catch-all.
  { path: '/', redirect: '/login' },
  { path: '/403', name: 'forbidden', component: () => import('@/views/Forbidden.vue'), meta: { public: true } },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('@/views/NotFound.vue'), meta: { public: true } },
]

const router = createRouter({ history: createWebHistory(), routes })

router.beforeEach((to) => {
  const session = useSession()

  if (to.meta.public) return true

  if (!session.isLoggedIn) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }

  // Tenant users can never enter /ops (FR-PORTAL-001 client side;
  // the BFF enforces the same rule server-side).
  if (to.path.startsWith('/ops') && session.isTenant) {
    return { path: '/portal/dashboard' }
  }
  if (to.path.startsWith('/portal') && !session.isTenant) {
    return { path: '/ops/dashboard' }
  }

  const permission = to.meta.permission as string | undefined
  if (permission && !session.can(permission)) {
    return { path: '/403' }
  }
  return true
})

export default router
