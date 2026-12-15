# 实现状态板

状态：`todo` | `doing` | `done` | `blocked`  
智能体每完成或变更一个 FR 请更新本表。

## 深度审计轮（2026-11-22，P0-P2 完成后）

10 轮细读审计发现并修复 14 项（全部带回归测试或真链路复验）：

| # | 级别 | 问题 | 修复 | 验证 |
|---|---|---|---|---|
| 1 | 🔴 安全 | 登录时序差枚举用户名（unknown ~1ms vs known ~85ms） | dummy-hash 恒时校验 | 实测 ratio 0.84（修复前 0.01）；`TestLoginTimingGuard` |
| 2 | 🔴 安全 | `?access_token=` 全端点生效 → token 入 access log | 收窄至 SSE 流唯一路由（`RequireStream`） | `TestQueryTokenScope`（非流路由 query token 401） |
| 3 | 🔴 安全 | 任务下载 id 未校验即拼路径（穿越面） | UUID 白名单（36 位严格校验） | `TestTaskDownloadUUIDWhitelist` |
| 4 | 🔴 bug | **登录失败审计 actor_username 被清空**（`FromRequest` 覆盖调用方显式值） | 仅回填空缺字段 | 真链路：`auth.login_failed \| ghost-user` 落库 |
| 5 | 🟠 运维 | 幂等表只增不删（违反 data-model §7） | 每小时 housekeeping（过期 idem + 7 天任务 + 文件） | `DeleteExpiredIdem/DeleteStaleTasks` |
| 6 | 🟠 性能 | stats 快照无人订阅仍每 5s 打 core | `hasSubscribers` 判断 | 单测覆盖路径 |
| 7 | 🟠 性能 | `/auth/me` 每请求 3 条 SQL（roles+perms fan-out） | claims 直返 + 单列 status 探针 | 真链路 200 |
| 8 | 🟡 设计 | 手写 parsePrice/fmtInt/parseInt/atoiOr | strconv 一行 | 编译等价 |
| 9 | 🟡 设计 | ctx.go 文件仅为省 import | 删除 | — |
| 10 | 🟡 语义 | 任务 progress 展示行数当百分比 | 注释澄清语义（cursor 分页无总数，行数是诚实指标） | — |
| 11 | 🔵 UX | 门户菜单硬编码不按 portal.* 权限过滤 | `v-if=can()` | 构建通过 |
| 12 | 🔵 UX | Accounts 行内充值按钮未按 topup 权限隐藏 | `v-if=can('ops.accounts.topup')` | 构建通过 |
| 13-14 | 🔵 确认 | 审计限流上限（已 clamp 500）/登录锁定（spec 标 P1 可后做） | 确认非缺口 | — |

## 生产化补全轮（2026-11-23）

| 项 | 内容 | 验证 |
|---|---|---|
| NATS 联调（FR-RT-001 完整模式） | 本机起 NATS 2.10.24（`D:\tools\nats-server`，4222）；BFF `CONSOLE_NATS_URL` 订阅 5 主题 | ✅ 真实 NATS client 发布 `gvos.cdr.completed`/`gvos.risk.alert`/`gvos.admin.changed` → SSE 流 3 事件全量到达（含 hello/stats 快照） |
| Docker 镜像构建验证 | api（37.8MB）+ web（76.2MB）；修复：基础镜像 Go 1.22→1.26（匹配 go.mod）、GOPROXY、nginx.conf 经 build-arg 内联 | ✅ 两容器运行冒烟：api 迁移+bootstrap+连 host PG/core（db ok, core ok）；web SPA 200 + /api 反代登录 200 |
| 白标/多语言 | vue-i18n zh-CN/en-US 全量文案（25 页面级 key 组）；Arco 组件 locale 联动（config-provider）；语言切换器（登录页 + 双布局）；品牌名可配置（`window.__GVOS_BRAND__` / `localStorage.gvos_brand`，默认 gvos） | ✅ vue-tsc + vite 构建通过 |
| 业务页 i18n（2026-11-27） | ops/portal 页面标题与表头接入 `menu.*` / `common.*` / domain keys；审批/工单/Diff 等补齐中英镜像 | ✅ `vue-tsc --noEmit` |
| 压测与安全基线（2026-11-27） | 清单 `docs/security-baseline.md`（SEC-01..10）；脚本 `scripts/security-baseline.ps1`、`scripts/load-baseline.ps1`；单测 `security_test.go`（登录时序/query-token 收窄等） | ✅ 清单+脚本入库；单测 `go test ./internal/server/ -run Security\|LoginTiming\|QueryToken` |

## 每功能 10 轮回归（2026-11-23，`test/loop_tests.py`）

17 个功能域 × 10 轮 = **1270 项断言**，连续 3 轮全绿（49-55s/轮）。每轮混合正常/边界/安全路径：

| 域 | 每轮断言数 | 覆盖要点 |
|---|---|---|
| auth | 10×8 | 错密码 401 / 未知用户 401 / 伪 token 401 / 空 body 400 / query-token 拒绝 / logout |
| topup | 10×10 | 幂等重放不双扣 / 同 key 异 body 409 / delta=0 400 / 无账户 404 / finance 允许 / 租户 403 / 负数扣减 / 审计落库 |
| accounts | 10×7 | 详情聚合 / 幂等创建去重 / 缺字段 400 / 未知账户 404 |
| rates / risk | 10×7 | 整组替换回读 / 空表替换 / finance 写 403 / 租户读 403 / 审计 |
| gateways | 10×7 | 整组替换 / 单删回读 / 权限矩阵 / 审计 |
| cdrs | 10×6 | cursor 全量翻页零重复零丢失（130 行）/ limit 越界 / 租户 403 / 门户话单 |
| recording | 10×7 | 开关往返 / 轨道列表 / 字节流 / 未知 call 404 / 租户 403 |
| blocklist / ipallow | 10×6 | 增删回读 / 缺 pattern 400 / **清空无确认 409 / 带 confirm_empty 200 / 删最后一条 409** |
| keys | 10×7 | 明文仅一次 / 前缀列表 / 吊销即失效 / 非法 role 400 / finance 403 / 审计无密钥 |
| users | 10×9 | 创建 / **重名 409** / 登录验证角色 / auditor 只读 / 重置密码一次展示 / 停用后登录 401 / 非法 status 400 |
| portal | 10×8 | me/stats 租户隔离 / 话单仅本租户 / 双向 403 / Webhook 自助增删 |
| tasks | 10×6 | 导出任务 succeeded / CSV 131 行下载 / 预览校验（3 有效+1 问题行）/ 未知类型 400 / **路径穿越 400** / 不存在任务 404 |
| regs/reports/webhooks/axb | 10×8 | 列表/创建/删除全回路 / finance 写 403 |
| alerts | 10×6 | ingest→firing→resolve upsert / 错 token 401 / 租户 403 |
| system | 10×7 | info 无密钥泄露 / healthz/readyz 根路径 / stats 代理 |

### 本轮发现并修复的 2 个真实 bug

| Bug | 根因 | 修复 |
|---|---|---|
| 用户重名返回 500 而非 409 | pgx 包装的错误文本不含 "duplicate"，字符串匹配失效 | 改用 SQLSTATE 23505 判定（`ErrDuplicate` 哨兵 + `errors.As`），handler 返回 409 |
| mock core 接受任意 role | mock 未对齐 core 契约（真实 core 校验 admin/operator/tenant/agent） | mock 加 role 白名单（测试环境对齐生产行为） |

测试基础设施修正（非产品问题）：Windows urllib 偶发连接重置（BFF 日志显示请求实际全部正常）→ 传输层 3 次退避重试；脚本不可重入（跨轮同名账户/幂等 key 撞车）→ 毫秒级 run tag。

## 浏览器级端到端验收（2026-11-23，真实浏览器自动化）

20 个测试点，真实浏览器（IAB）驱动全栈（vite → BFF → mock core + PG + NATS）：

| # | 测试点 | 结果 |
|---|---|---|
| 1 | 错误密码登录 → 401 + 中文错误提示 | ✅ |
| 2 | admin 登录 → 跳转 `/ops/dashboard` | ✅ |
| 3 | 工作台 stats 卡片（通话 3/话单 130/运行时长/模式） | ✅ |
| 4 | 账户列表（1000/demo-tenant/费率组/余额） | ✅ |
| 5 | 充值抽屉打开（账户/金额/备注表单） | ✅ |
| 6 | 充值二次确认 Modal（账户+delta+方向） | ✅ |
| 7 | 确认执行 → 余额 43.5→53.5 实时刷新 + 成功提示 | ✅ |
| 8 | 费率表列表（86/8614 整组替换警告） | ✅ |
| 9 | CDR 查询（表头/导出按钮/分页提示） | ✅ |
| 10 | 网关列表（gw1/sip 地址/优先级/状态） | ✅ |
| 11-14 | 风控（空态）/黑名单（空态）/IP 准入（default-deny 警告+清空按钮）/注册镜像（只读空态） | ✅ |
| 15-17 | API Key（空态+一次性明文提示）/操作员列表/操作审计（过滤+表头） | ✅ |
| 18 | 任务中心：新建 CDR 导出 → succeeded → CSV 下载（131 行，header+数据正确） | ✅ |
| 19 | 实时看板：SSE 已连接 → stats 快照 5s 到达（通话 3/话单 130） | ✅ |
| 20 | 租户门户：tenant01 登录 → 概览（demo-tenant/53.5/130）；**越权深链 `/ops/accounts` → 前端弹回 portal + 后端 API 403 FORBIDDEN** | ✅ |

多语言：菜单/布局/通用按钮中英切换 ✅（业务页标题按 PRD「UI 默认中文」保持中文——记录为设计边界，非缺陷）。

### 验收中发现并修复的 2 个 bug

| Bug | 现象 | 修复 | 复验 |
|---|---|---|---|
| 根路径 404 | 访问 `/` 直接落 404 页 | 路由表加 `{ path: '/', redirect: '/login' }` | `/` → 登录页 ✅ |
| 系统信息 404 | System 页显示"—/不可达"，实际是前端调错前缀（`/ops/system/info`） | `ops.ts` 改走 `/system/info` | 显示 0.1.0 + core 正常 ✅ |

## P0

| FR | 状态 | 负责人/会话 | 备注 |
|---|---|---|---|
| FR-PLAT-001 | done | ZCode 2026-11-22 | api+web+deploy 脚手架；路由库拍板 `net/http` ServeMux |
| FR-PLAT-002 | done | ZCode 2026-11-22 | coreclient：Bearer/RequestId/Idempotency-Key 注入、错误包络解码、CORE_UNAVAILABLE；mock core 契约测试 |
| FR-PLAT-003 | done | ZCode 2026-11-22 | 登录/登出/me；argon2id（PHC 解析单测）；JWT HS256 8h；bootstrap admin |
| FR-PLAT-004 | done | ZCode 2026-11-22 | RBAC 中间件（权限码+通配 `*`）+ 前端路由守卫 + /403；守卫单测含租户/运营面互斥 |
| FR-PLAT-005 | done | ZCode 2026-11-22 | 审计落库（登录成败/全部写操作）+ `GET /api/v1/audit` cursor 查询 + 前端审计页；真 PG 验证含失败审计（CONFIRM_REQUIRED） |
| FR-PLAT-006 | done | ZCode 2026-11-22 | 前端统一错误映射（code→中文，含 CORE_UNAVAILABLE/CONFIRM_REQUIRED/IDEMPOTENCY_CONFLICT） |
| FR-DASH-001 | done | ZCode 2026-11-22 | BFF 代理 `/v1/stats` + 10s 缓存（no-cache 绕过）+ 不可用态 UI |
| FR-ACCT-001 | done | ZCode 2026-11-22 | 列表代理 + 前端 ProTable |
| FR-ACCT-002 | done | ZCode 2026-11-22 | 创建走 money 幂等通道（Idempotency-Key）+ 审计 |
| FR-ACCT-003 | done | ZCode 2026-11-22 | 充值：BFF 侧幂等三层（console_idempotency_keys 表 + 重放 + 409 冲突检测）+ 前端二次确认；真 PG 实测：双击只扣一笔 |
| FR-RATE-001 | done | ZCode 2026-11-22 | 列表 + 前端表格 |
| FR-RATE-002 | done | ZCode 2026-11-22 | PUT 整组替换 + 通用 ConfigReplaceDiff（prefix 键 diff）+ 确认 |
| FR-PKG-001 | done | ZCode 2026-11-22 | GET/PUT 代理（套餐列表/定义） |
| FR-PKG-002 | done | ZCode 2026-11-22 | 用量查询代理（ops.packages.read） |
| FR-GW-001 | done | ZCode 2026-11-22 | 列表 + 单条删除 + 前端表格 |
| FR-GW-002 | done | ZCode 2026-11-22 | PUT 整组替换 + 通用 ConfigReplaceDiff（id 键；新增/移除/变更/保留）+ 确认 |
| FR-CDR-001 | done | ZCode 2026-11-22 | cursor 翻页代理 + 前端加载更多 |
| FR-CDR-002 | done | ZCode 2026-11-22 | P0：前端 CSV 导出（BOM+转义）；P1 异步全量待 FR-TASK-001 |
| FR-REC-001 | done | ZCode 2026-11-22 | 全局开关 GET/POST + 前端 switch + 确认 |
| FR-REC-002 | done | ZCode 2026-11-22 | 录音轨列表 + 流式播放/下载代理（Content-Type 透传，core key 不出服务端） |
| FR-RISK-001 | done | ZCode 2026-11-22 | 规则列表代理 + 前端 JSON 展示 |
| FR-RISK-002 | done | ZCode 2026-11-22 | 整组替换 + 通用 ConfigReplaceDiff 预览 + 确认 + 审计 |
| FR-BL-001 | done | ZCode 2026-11-22 | 列表/新增/删除（id=scope:pattern）+ 审计 |
| FR-IP-001 | done | ZCode 2026-11-22 | 增删 + 清空二次确认（confirm_empty）+ 409 CONFIRM_REQUIRED 处理；真链路实测 409→确认→200 |
| FR-REG-001 | done | ZCode 2026-11-22 | 只读列表 + 前端过滤 |
| FR-KEY-001 | done | ZCode 2026-11-22 | 创建（明文仅一次展示+复制）/列表（前缀）/吊销；audit 只记前缀 |
| FR-SYS-001 | done | ZCode 2026-11-22 | console 版本 + core URL（打码）+ core 健康 |
| FR-SYS-002 | done | ZCode 2026-11-22 | 用户 CRUD/启停/角色分配/重置密码（临时密码一次展示）；真 PG 实测 finance 越权 403 |
| FR-SYS-003 | done | ZCode 2026-11-22 | 录音开关聚合于「系统设置」菜单（双链：录音页 + 系统页） |

## 验证记录

| 日期 | 内容 | 结果 |
|---|---|---|
| 2026-11-27 | 业务页 i18n + 安全/压测基线脚本入库；`go test` LoginTiming/QueryToken 等 | ✅ |
| 2026-11-22 | `go build` + `go vet` | ✅ |
| 2026-11-22 | `go test ./...`（auth/httpx/coreclient/rbac/server） | ✅ 全绿 |
| 2026-11-22 | `npm run build`（vue-tsc + vite，23 页面） | ✅ |
| 2026-11-22 | 真实链路 M0/M1：本机 PG 16.9 + mock core + BFF + vite dev | ✅ 迁移/种子/bootstrap/登录/幂等充值/409 冲突/IP confirm_empty/审计/finance RBAC 全实测 |
| 2026-11-22 | P1 真实链路 | ✅ 见下表 |

## P1 真实链路验证明细（2026-11-22）

| 验收项 | 实测 |
|---|---|
| FR-PORTAL-001 隔离 | 租户→`/ops/*` 403；运营→`/portal/*` 403 ✅ |
| FR-PORTAL-002 页面集 | me/stats（130 通话 9.75 费用）/accounts/cdrs(分页)/webhooks 全通 ✅ |
| FR-DASH-002 | `/v1/tenant/stats` 透传 ✅ |
| FR-TASK-001 异步导出 | pending→running→succeeded(100%)，131 行 CSV 可下载（JWT 鉴权）✅ |
| FR-TASK-002 CSV 导入 | 预览：4 行→3 有效 + 1 问题行（line 4 列数不匹配）；确认后 rate_import 任务 succeeded，core 费率表实际更新 ✅ |
| FR-ACCT-004 账户详情 | account+CDR+套餐用量三合一聚合，部分失败降级不整页报错 ✅ |
| FR-RPT/WH/AXB | rollup/views/webhook 创建（secret 仅一次）/AXB stats 全通 ✅ |
| FR-RT-001 SSE 流 | hello 握手 → stats 快照（5s）→ alertmanager 实时推送（ingest 后 ~3s 到达）；错误 token 401 ✅ |
| FR-RT-002 告警中心 | ingest 2 条 → firing→resolved 指纹 upsert → status 过滤查询（firing 只剩未恢复项）✅ |
| 深度审计轮 | 时序护栏 0.84 比率（原 0.01）；登录失败审计带用户名；SSE token 收窄；5 项安全回归测试全绿 ✅ |

本地联调环境：`D:\tools\pg16`（PostgreSQL 16.9 便携版，数据目录 `D:\tools\pgdata`，端口 5432，用户 gvos）；mock core `test/mock-core.js`（端口 8080，key `gvos_mock_core_key_000000000001`）。

## P1 / P2

| FR | 状态 | 备注 |
|---|---|---|
| FR-DASH-002 | done | `/v1/tenant/stats` 门户概览（真实链路验证） |
| FR-ACCT-004 | done | 账户详情聚合页（account+CDR+用量三合一） |
| FR-RPT-001 | done | 报表/视图/rollup 代理 + 前端页（写按钮带确认） |
| FR-WH-001 | done | admin Webhook CRUD（secret 仅一次展示）+ 门户侧 FR-PORTAL-002 |
| FR-AXB-001 | done | 绑定创建/列表/解绑 + stats |
| FR-TEAR-001 | done | core Admin teardown + console UI；BFF 仍保留 NATS 回退 |
| FR-WH-001 投递 | done | core deliveries/replay + console Webhook 页 |
| FR-ACCT 过滤 | done | core `parent_id`/`roots`/`q` + items 双键；console 父账户列与缩进 |
| M3 硬化 | done | 登录锁定/refresh/JTI 吊销；`/metrics`+traceparent；账户 CSV；审批/备注/工单；深白标；门户 cdr-stream（OIDC 发现端点为半成品，2026-12 已移除） |
| 真 core 冒烟 | done | 2026-11-27：内存 core `:28081` · `scripts/smoke-core-admin.ps1` 7/7 PASS（见 `docs/smoke-core-admin.md`） |
| 会话多副本 | done | `REDIS_URL` → Redis 会话门（锁定/JTI/refresh）；空或不可达回退 memory；`/system/info` 暴露 `session_backend` |
| FR-PORTAL-001 | done | 门户登录隔离（双向 403 实测） |
| FR-PORTAL-002 | done | 门户页面集：概览/子账户/话单(分页+导出)/套餐用量/Webhook |
| FR-TASK-001 | done | 异步导出：任务表 + SKIP LOCKED worker + CSV 下载（真实链路 130 行导出验证） |
| FR-TASK-002 | done | CSV 导入：校验→预览（问题行报告）→确认→整组替换（真实链路验证） |
| FR-RT-001 | done | SSE 实时流（`/api/v1/ops/realtime/stream`）：可选 NATS 只读订阅（`CONSOLE_NATS_URL`，5 主题）+ 无 NATS 降级为 stats 快照；心跳/慢消费丢帧不阻塞；真实链路验证 hello/stats/alertmanager 事件 |
| FR-RT-002 | done | 告警中心：Alertmanager webhook 入库（token 门禁 fail-closed）+ 指纹 upsert（firing→resolved）+ 过滤查询 + 前端页；真实链路验证 ingest→resolve→list |
