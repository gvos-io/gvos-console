// Mock gvos-core for local integration testing (memory state).
// Implements the subset the console M0/M1 consumes: healthz, stats,
// accounts CRUD + topup (idempotent), rates, gateways, cdrs, policies,
// keys. NOT a billing engine — canned responses only.
const http = require('http')
const crypto = require('crypto')

const API_KEY = 'gvos_mock_core_key_000000000001'
const state = {
  accounts: [
    { id: '1000', name: 'demo-tenant', username: '1000', parent_id: null, rate_group: 'default', postpaid: false, credit: 42.5 },
  ],
  rates: [
    { prefix: '86', price: 0.06, init_dur: 60, step_dur: 6 },
    { prefix: '1', price: 0.03, init_dur: 60, step_dur: 6 },
  ],
  gateways: [{ id: 'gw1', addr: 'sip:1.2.3.4:5060', priority: 10, enabled: true }],
  cdrs: Array.from({ length: 130 }, (_, i) => ({
    call_id: 'call-' + String(1000 + i),
    account_id: '1000',
    dest: '8613' + String(900000000 + i).slice(0, 8),
    duration: 30 + (i % 60),
    billed_secs: 36 + (i % 60),
    cost: +(0.03 + (i % 10) / 100).toFixed(4),
    start_time: new Date(Date.now() - i * 60000).toISOString(),
  })),
  recording: { enabled: false },
  riskRules: [],
  blocklist: [],
  ipallow: [{ id: 'r1', cidr: '10.0.0.0/8', action: 'allow' }],
  keys: {},
  idem: {}, // Idempotency-Key -> response
  recordingFiles: {
    'call-1000': { in: Buffer.from([82, 73, 70, 70, 1, 2, 3, 4]), out: Buffer.from([82, 73, 70, 70, 5, 6, 7, 8]) },
  },
  webhooks: [],
  deliveries: [],
  dids: [],
  axb: [],
  reports: { items: [], views: [] },
  tenantWebhooks: {},
  tenantStats: { calls: 0, cost: 0 },
}
let idCounter = 1001

function err(res, status, code, message) {
  res.writeHead(status, { 'Content-Type': 'application/json' })
  res.end(JSON.stringify({ error: { code, message } }))
}

function json(res, status, body) {
  res.writeHead(status, { 'Content-Type': 'application/json' })
  res.end(JSON.stringify(body))
}

function readBody(req) {
  return new Promise((resolve) => {
    let data = ''
    req.on('data', (c) => (data += c))
    req.on('end', () => resolve(data))
  })
}

function authorized(req) {
  const h = req.headers['authorization'] || ''
  return h === 'Bearer ' + API_KEY
}

const server = http.createServer(async (req, res) => {
  const url = new URL(req.url, 'http://x')
  const p = url.pathname

  if (p === '/healthz') return json(res, 200, { ok: true })
  if (p === '/v1/stats') {
    return json(res, 200, {
      live_calls: 3, cdrs: state.cdrs.length, uptime_s: process.uptime() | 0,
      mode: 'memory', nats: 'off',
    })
  }
  if (!authorized(req)) return err(res, 401, 'UNAUTHORIZED', 'admin token required')

  // ---- accounts ----
  // (list handled below with filters)
  if (p === '/v1/admin/accounts' && req.method === 'GET') {
    let list = state.accounts.slice()
    const parent = url.searchParams.get('parent_id')
    const roots = url.searchParams.get('roots')
    const q = (url.searchParams.get('q') || '').toLowerCase()
    if (parent) list = list.filter((a) => String(a.parent_id || '') === parent)
    if (roots === '1' || roots === 'true') list = list.filter((a) => !a.parent_id)
    if (q) list = list.filter((a) => (a.name || '').toLowerCase().includes(q) || String(a.id).includes(q))
    return json(res, 200, { items: list, accounts: list, count: list.length })
  }
  if (p === '/v1/admin/accounts' && req.method === 'POST') {
    const key = req.headers['idempotency-key']
    if (key && state.idem[key]) return json(res, state.idem[key].status, state.idem[key].body)
    const body = JSON.parse((await readBody(req)) || '{}')
    if (!body.name || !body.username) return err(res, 400, 'BAD_REQUEST', 'name and username required')
    const account = { id: String(idCounter++), ...body }
    state.accounts.push(account)
    const payload = account
    if (key) state.idem[key] = { status: 201, body: payload }
    return json(res, 201, payload)
  }
  const topup = p.match(/^\/v1\/admin\/accounts\/(\d+)\/topup$/)
  if (topup && req.method === 'POST') {
    const key = req.headers['idempotency-key']
    if (key && state.idem[key]) return json(res, state.idem[key].status, state.idem[key].body)
    const body = JSON.parse((await readBody(req)) || '{}')
    if (!body.delta) return err(res, 400, 'BAD_REQUEST', 'non-zero delta required')
    const account = state.accounts.find((a) => a.id === topup[1])
    if (!account) return err(res, 404, 'NOT_FOUND', 'no account ' + topup[1])
    account.credit += body.delta
    const payload = { account_id: account.id, credit: account.credit, reason: body.reason || 'topup' }
    if (key) state.idem[key] = { status: 200, body: payload }
    return json(res, 200, payload)
  }

  // ---- rates / gateways / packages ----
  if (p === '/v1/admin/rates' && req.method === 'GET') return json(res, 200, { items: state.rates })
  if (p === '/v1/admin/rates' && req.method === 'PUT') {
    const body = JSON.parse((await readBody(req)) || '[]')
    state.rates = Array.isArray(body) ? body : body.rates || []
    return json(res, 200, { items: state.rates, count: state.rates.length })
  }
  if (p === '/v1/admin/gateways' && req.method === 'GET') return json(res, 200, { items: state.gateways })
  if (p === '/v1/admin/gateways' && req.method === 'PUT') {
    const body = JSON.parse((await readBody(req)) || '[]')
    state.gateways = Array.isArray(body) ? body : body.gateways || []
    return json(res, 200, { items: state.gateways, count: state.gateways.length })
  }
  const gwDel = p.match(/^\/v1\/admin\/gateways\/(.+)$/)
  if (gwDel && req.method === 'DELETE') {
    state.gateways = state.gateways.filter((g) => g.id !== gwDel[1])
    return json(res, 200, { ok: true })
  }
  if (p === '/v1/admin/packages' && req.method === 'GET') return json(res, 200, { items: [] })
  if (p === '/v1/admin/packages/usage') return json(res, 200, { items: [] })

  // ---- cdrs ----
  if (p === '/v1/admin/cdrs' && req.method === 'GET') {
    const limit = Math.min(parseInt(url.searchParams.get('limit') || '50', 10) || 50, 500)
    const cursor = parseInt(url.searchParams.get('cursor') || '0', 10) || 0
    const page = state.cdrs.slice(cursor, cursor + limit)
    const next = cursor + page.length
    return json(res, 200, { items: page, next_cursor: next < state.cdrs.length ? String(next) : '' })
  }

  // ---- recording ----
  if (p === '/v1/admin/recording' && req.method === 'GET') return json(res, 200, state.recording)
  if (p === '/v1/admin/recording' && req.method === 'POST') {
    const body = JSON.parse((await readBody(req)) || '{}')
    state.recording.enabled = !!body.enabled
    return json(res, 200, state.recording)
  }
  const recList = p.match(/^\/v1\/recording\/([^/]+)$/)
  if (recList) {
    const file = state.recordingFiles[recList[1]]
    if (!file) return err(res, 404, 'NOT_FOUND', 'no recording for ' + recList[1])
    return json(res, 200, { call_id: recList[1], tracks: Object.keys(file) })
  }
  const recPlay = p.match(/^\/v1\/recording\/([^/]+)\/([^/]+)$/)
  if (recPlay) {
    const file = state.recordingFiles[recPlay[1]]
    const track = file && file[recPlay[2]]
    if (!track) return err(res, 404, 'NOT_FOUND', 'no such track')
    res.writeHead(200, { 'Content-Type': 'audio/wav' })
    return res.end(track)
  }

  // ---- policies ----
  if (p === '/v1/admin/risk-rules' && req.method === 'GET') return json(res, 200, { items: state.riskRules })
  if (p === '/v1/admin/risk-rules' && req.method === 'PUT') {
    const body = JSON.parse((await readBody(req)) || '[]')
    state.riskRules = Array.isArray(body) ? body : body.rules || []
    return json(res, 200, { items: state.riskRules })
  }
  if (p === '/v1/admin/blocklist-entries' && req.method === 'GET') return json(res, 200, { items: state.blocklist })
  if (p === '/v1/admin/blocklist-entries' && req.method === 'POST') {
    const body = JSON.parse((await readBody(req)) || '{}')
    if (!body.pattern) return err(res, 400, 'BAD_REQUEST', 'pattern required')
    state.blocklist.push({ id: `${body.scope || 'dest'}:${body.pattern}`, ...body })
    return json(res, 201, { id: `${body.scope || 'dest'}:${body.pattern}` })
  }
  const blDel = p.match(/^\/v1\/admin\/blocklist-entries\/(.+)$/)
  if (blDel && req.method === 'DELETE') {
    state.blocklist = state.blocklist.filter((b) => b.id !== decodeURIComponent(blDel[1]))
    return json(res, 200, { ok: true })
  }
  if (p === '/v1/admin/ipallow/rules' && req.method === 'GET') return json(res, 200, { items: state.ipallow })
  if (p === '/v1/admin/ipallow/rules' && req.method === 'POST') {
    const body = JSON.parse((await readBody(req)) || '{}')
    const rules = Array.isArray(body.rules) ? body.rules : [body]
    if (rules.length === 0 && state.ipallow.length > 0 && !body.confirm_empty) {
      return err(res, 409, 'CONFIRM_REQUIRED', 'empty ruleset default-denies every SIP source; retry with confirm_empty:true')
    }
    state.ipallow = rules
    return json(res, 200, { items: state.ipallow })
  }
  const ipDel = p.match(/^\/v1\/admin\/ipallow\/rules\/(.+)$/)
  if (ipDel && req.method === 'DELETE') {
    if (state.ipallow.length === 1) {
      return err(res, 409, 'CONFIRM_REQUIRED', 'removing the last rule empties the allowlist; re-POST empty with confirm_empty:true')
    }
    state.ipallow = state.ipallow.filter((r) => r.id !== ipDel[1])
    return json(res, 200, { ok: true })
  }

  // ---- registrations / keys ----
  if (p === '/v1/admin/registrations') return json(res, 200, { items: [] })
  if (p === '/v1/admin/keys' && req.method === 'POST') {
    const body = JSON.parse((await readBody(req)) || '{}')
    const validRoles = ['admin', 'operator', 'tenant', 'agent']
    if (!validRoles.includes(body.role)) {
      return err(res, 400, 'BAD_REQUEST', 'role must be admin|operator|tenant|agent')
    }
    const prefix = 'gvos_' + crypto.randomBytes(4).toString('hex')
    state.keys[prefix] = { role: body.role, tenant_id: body.tenant_id || '' }
    // Plaintext key exactly once.
    return json(res, 201, { key: prefix + crypto.randomBytes(20).toString('hex'), prefix, role: body.role })
  }
  if (p === '/v1/admin/webhooks' && req.method === 'GET') return json(res, 200, { items: state.webhooks, webhooks: state.webhooks })
  if (p === '/v1/admin/webhooks' && req.method === 'POST') {
    const body = JSON.parse((await readBody(req)) || '{}')
    const hook = { id: 'wh' + (state.webhooks.length + 1), secret: 'whsec_' + crypto.randomBytes(8).toString('hex'), ...body }
    state.webhooks.push(hook)
    return json(res, 201, hook) // secret shown once, like real core
  }
  const whDeliv = p.match(/^\/v1\/admin\/webhooks\/([^/]+)\/deliveries$/)
  if (whDeliv && req.method === 'GET') {
    const items = state.deliveries.filter((d) => d.sub_id === whDeliv[1])
    return json(res, 200, { items, deliveries: items, count: items.length })
  }
  const whReplay = p.match(/^\/v1\/admin\/webhooks\/deliveries\/(\d+)\/replay$/)
  if (whReplay && req.method === 'POST') {
    return json(res, 200, { replayed: Number(whReplay[1]), status: 'delivered', attempts: 1 })
  }
  const whDel = p.match(/^\/v1\/admin\/webhooks\/([^/]+)$/)
  if (whDel && req.method === 'DELETE') {
    state.webhooks = state.webhooks.filter((h) => h.id !== whDel[1])
    return json(res, 200, { ok: true })
  }
  if (p === '/v1/admin/dids' && req.method === 'GET') return json(res, 200, { dids: state.dids, count: state.dids.length })
  if (p === '/v1/admin/dids' && req.method === 'POST') {
    const body = JSON.parse((await readBody(req)) || '{}')
    const row = { id: 'did-' + (state.dids.length + 1), enabled: true, ...body }
    state.dids = state.dids.filter((d) => d.did_number !== row.did_number)
    state.dids.push(row)
    return json(res, 200, row)
  }
  const didDel = p.match(/^\/v1\/admin\/dids\/(.+)$/)
  if (didDel && req.method === 'DELETE') {
    state.dids = state.dids.filter((d) => d.did_number !== decodeURIComponent(didDel[1]))
    return json(res, 200, { deleted: didDel[1] })
  }
  const tear = p.match(/^\/v1\/admin\/calls\/([^/]+)\/teardown$/)
  if (tear && req.method === 'POST') {
    const body = JSON.parse((await readBody(req)) || '{}')
    return json(res, 202, { call_id: tear[1], reason: body.reason || 'admin-teardown', status: 'accepted' })
  }
  if (p === '/v1/admin/axb/bindings' && req.method === 'POST') {
    const body = JSON.parse((await readBody(req)) || '{}')
    const bind = { id: 'axb' + (state.axb.length + 1), ...body }
    state.axb.push(bind)
    return json(res, 201, bind)
  }
  if (p === '/v1/admin/axb/bindings' && req.method === 'GET') return json(res, 200, { items: state.axb })
  const axbDel = p.match(/^\/v1\/admin\/axb\/bindings\/(.+)$/)
  if (axbDel && req.method === 'DELETE') {
    state.axb = state.axb.filter((b) => b.id !== axbDel[1])
    return json(res, 200, { ok: true })
  }
  if (p === '/v1/admin/axb/stats') return json(res, 200, { active: state.axb.length })
  if (p === '/v1/admin/reports') return json(res, 200, state.reports)
  if (p === '/v1/admin/reports/views') return json(res, 200, state.reports.views)
  if (p === '/v1/admin/reports/rollup' && req.method === 'POST') {
    return json(res, 200, { rolled: state.cdrs.length })
  }

  // ---- tenant plane (role tenant|agent only; we accept any valid
  //      bearer and scope by tenant_id query/header if provided) ----
  if (p.startsWith('/v1/tenant/')) {
    // note: mock does not differentiate roles; real core does.
    if (p === '/v1/tenant/me') {
      return json(res, 200, { tenant_id: '1000', name: 'demo-tenant', credit: state.accounts[0].credit })
    }
    if (p === '/v1/tenant/stats') {
      const own = state.cdrs.filter((c) => c.account_id === '1000')
      return json(res, 200, { calls: own.length, cost: +(own.reduce((s, c) => s + c.cost, 0)).toFixed(4) })
    }
    if (p === '/v1/tenant/accounts') {
      return json(res, 200, { items: state.accounts.filter((a) => a.id === '1000') })
    }
    if (p === '/v1/tenant/cdrs') {
      const limit = Math.min(parseInt(url.searchParams.get('limit') || '50', 10) || 50, 500)
      const cursor = parseInt(url.searchParams.get('cursor') || '0', 10) || 0
      const own = state.cdrs.filter((c) => c.account_id === '1000')
      const page = own.slice(cursor, cursor + limit)
      const next = cursor + page.length
      return json(res, 200, { items: page, next_cursor: next < own.length ? String(next) : '' })
    }
    if (p === '/v1/tenant/packages/usage') return json(res, 200, { items: [] })
    if (p === '/v1/tenant/webhooks' && req.method === 'GET') {
      return json(res, 200, { items: state.tenantWebhooks['1000'] || [] })
    }
    if (p === '/v1/tenant/webhooks' && req.method === 'POST') {
      const body = JSON.parse((await readBody(req)) || '{}')
      const list = state.tenantWebhooks['1000'] || (state.tenantWebhooks['1000'] = [])
      const hook = { id: 'twh' + (list.length + 1), ...body }
      list.push(hook)
      return json(res, 201, hook)
    }
    const twhDel = p.match(/^\/v1\/tenant\/webhooks\/(.+)$/)
    if (twhDel && req.method === 'DELETE') {
      state.tenantWebhooks['1000'] = (state.tenantWebhooks['1000'] || []).filter((h) => h.id !== twhDel[1])
      return json(res, 200, { ok: true })
    }
  }

  if (p === '/v1/admin/keys' && req.method === 'GET') {
    return json(res, 200, { items: Object.entries(state.keys).map(([prefix, k]) => ({ prefix, ...k })) })
  }
  const keyDel = p.match(/^\/v1\/admin\/keys\/(.+)$/)
  if (keyDel && req.method === 'DELETE') {
    delete state.keys[keyDel[1]]
    return json(res, 200, { ok: true })
  }

  return err(res, 404, 'NOT_FOUND', 'no route ' + p)
})

server.listen(8080, '127.0.0.1', () => console.log('mock core on :8080'))
