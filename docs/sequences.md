# gvos-console 功能时序图

| 字段 | 值 |
|---|---|
| 版本 | v1.0 |
| 状态 | 已定稿 |
| 日期 | 2026-11-22 |
| 格式 | Mermaid `sequenceDiagram`（GitHub / 多数 Markdown 预览可渲染） |
| 关联 FR | 见各节标题 |

---

## 1. 登录与鉴权（FR-PLAT-003 / 004）

```mermaid
sequenceDiagram
    actor U as 操作员
    participant W as console-web
    participant A as console-api
    participant PG as console PostgreSQL

    U->>W: 输入用户名/密码
    W->>A: POST /api/v1/auth/login
    A->>PG: 查 console_users + roles + permissions
    alt 密码错误或 disabled
        A-->>W: 401 UNAUTHORIZED
        A->>PG: 写 audit auth.login_failed
        W-->>U: 错误提示
    else 成功
        A->>A: 签发 JWT(claims: sub,roles,perms,tenant_id)
        A->>PG: 更新 last_login_at + audit auth.login
        A-->>W: access_token + user
        W->>W: 存储 token；按 perms 生成菜单
        W-->>U: 进入 /ops 或 /portal
    end
```

---

## 2. 带 RBAC 的 BFF 读路径（示例：工作台 FR-DASH-001）

```mermaid
sequenceDiagram
    actor U as 操作员
    participant W as console-web
    participant A as console-api
    participant R as Redis(可选)
    participant C as gvos-core

    U->>W: 打开工作台
    W->>A: GET /api/v1/ops/dashboard/stats<br/>Authorization: Bearer JWT
    A->>A: 校验 JWT + permission ops.dashboard.read
    opt Redis 命中
        A->>R: GET gvos:console:core:stats
        R-->>A: cached JSON
        A-->>W: 200 stats
    end
    A->>C: GET /v1/stats<br/>Authorization: Bearer CORE_API_KEY
    alt core 可达
        C-->>A: 200 stats
        A->>R: SET stats TTL=10s
        A-->>W: 200 stats
        W-->>U: 渲染卡片
    else core 失败
        C-->>A: timeout/5xx
        A-->>W: 503 CORE_UNAVAILABLE
        W-->>U: 不可用态
    end
```

---

## 3. 充值 / 调账（FR-ACCT-003）— 核心写路径

```mermaid
sequenceDiagram
    actor U as 财务
    participant W as console-web
    participant A as console-api
    participant PG as console PostgreSQL
    participant C as gvos-core

    U->>W: 填写金额并确认
    W->>A: POST /api/v1/ops/accounts/{id}/topup<br/>Idempotency-Key: K<br/>JWT
    A->>A: 校验 JWT + ops.accounts.topup
    A->>PG: 查 idem(user,K,route)
    alt 已有相同 request_hash 记录
        PG-->>A: 首次响应
        A-->>W: 原样返回（不重复调 core）
    else 无记录或首次
        A->>C: POST /v1/admin/accounts/{id}/topup<br/>Idempotency-Key: K<br/>Bearer CORE_KEY
        C-->>A: 200/4xx 业务结果
        A->>PG: 写入 idempotency + audit account.topup
        A-->>W: 转发结果
        W-->>U: 成功/失败提示
    end
```

**不变式**：浏览器永不持有 `CORE_API_KEY`；双击确认若 Idempotency-Key 相同则不会双充。

---

## 4. 账户创建（FR-ACCT-002）

```mermaid
sequenceDiagram
    actor U as 运营员
    participant W as console-web
    participant A as console-api
    participant PG as console PG
    participant C as gvos-core

    U->>W: 提交开户表单
    W->>A: POST /api/v1/ops/accounts + JWT
    A->>A: RBAC ops.accounts.write
    A->>C: POST /v1/admin/accounts + CORE_KEY
    C-->>A: 201/200 + account
    A->>PG: audit account.create
    A-->>W: 账户 DTO
    W-->>U: 列表刷新
```

---

## 5. CDR 查询与翻页（FR-CDR-001）

```mermaid
sequenceDiagram
    actor U as 用户
    participant W as console-web
    participant A as console-api
    participant C as gvos-core

    U->>W: 打开话单 / 下一页
    W->>A: GET /api/v1/ops/cdrs?cursor=&limit=50
    A->>A: RBAC ops.cdr.read
    A->>C: GET /v1/admin/cdrs?cursor=&limit=50
    C-->>A: items + next_cursor
    A-->>W: CursorPage
    W-->>U: 表格；若有 next_cursor 显示「更多」
```

---

## 6. 录音回放代理（FR-REC-002）

```mermaid
sequenceDiagram
    actor U as 用户
    participant W as console-web
    participant A as console-api
    participant C as gvos-core

    U->>W: 点击播放 call_id
    W->>A: GET /api/v1/ops/recording/{call_id} + JWT
    A->>C: GET /v1/recording/{call_id} + CORE_KEY
    C-->>A: tracks 列表
    A-->>W: tracks
    U->>W: 选择 track
    W->>A: GET /api/v1/ops/recording/{call_id}/{track} + JWT
    A->>C: GET /v1/recording/.../{track}（流式）
    C-->>A: audio bytes
    A-->>W: 代理流（Content-Type 透传）
    W-->>U: 播放器
```

---

## 7. 危险配置：IP 准入清空（FR-IP-001）

```mermaid
sequenceDiagram
    actor U as 运维
    participant W as console-web
    participant A as console-api
    participant PG as console PG
    participant C as gvos-core

    U->>W: 选择清空白名单
    W-->>U: Modal 二次确认
    U->>W: 确认
    W->>A: POST .../ipallow/rules<br/>body: {rules:[], confirm_empty:true}
    A->>A: RBAC ops.ipallow.write
    A->>C: POST /v1/admin/ipallow/rules + confirm_empty
    alt core 拒绝（缺确认等）
        C-->>A: 4xx
        A->>PG: audit success=false
        A-->>W: 错误码展示
    else 成功
        C-->>A: 200
        A->>PG: audit ipallow.replace
        A-->>W: 200
    end
```

---

## 8. 网关整组替换（FR-GW-002）

```mermaid
sequenceDiagram
    actor U as 运维
    participant W as console-web
    participant A as console-api
    participant C as gvos-core
    participant PG as console PG

    U->>W: 编辑网关集
    W-->>U: Diff/摘要 + 警告「整组替换」
    U->>W: 确认提交
    W->>A: PUT /api/v1/ops/gateways
    A->>A: RBAC ops.gateways.write
    A->>C: PUT /v1/admin/gateways
    C-->>A: 200
    A->>PG: audit gateway.put
    A-->>W: 最新列表
```

---

## 9. 租户门户隔离（FR-PORTAL-001）

```mermaid
sequenceDiagram
    actor T as 租户管理员
    participant W as console-web
    participant A as console-api
    participant C as gvos-core

    T->>W: 登录（用户 tenant_id=T1）
    W->>A: GET /api/v1/portal/me
    A->>A: JWT.tenant_id 非空；拒绝 /ops/**
    A->>C: GET /v1/tenant/me + CORE_KEY<br/>（tenant 范围由 core key 或约定保证）
    C-->>A: 仅 T1 数据
    A-->>W: me

    T->>W: 篡改请求尝试 /api/v1/ops/accounts
    W->>A: GET /api/v1/ops/accounts
    A-->>W: 403 FORBIDDEN
```

---

## 10. 异步 CDR 导出（FR-TASK-001，P1）

```mermaid
sequenceDiagram
    actor U as 用户
    participant W as console-web
    participant A as console-api
    participant PG as console PG
    participant Q as Redis/队列(可选)
    participant Wk as worker(同进程)
    participant C as gvos-core
    participant S as 对象存储/本地盘

    U->>W: 导出 CDR
    W->>A: POST /api/v1/tasks {type:cdr_export, query...}
    A->>PG: INSERT task pending
    A->>Q: LPUSH task queue
    A-->>W: task_id
    Wk->>Q: BRPOP / 或 PG SKIP LOCKED
    Wk->>PG: status=running
    loop 分页
        Wk->>C: GET /v1/admin/cdrs?cursor
        C-->>Wk: page
        Wk->>S: append CSV
        Wk->>PG/Q: progress++
    end
    Wk->>PG: succeeded + result_uri
    U->>W: 轮询/刷新任务
    W->>A: GET /api/v1/tasks/{id}
    A-->>W: download url
```

---

## 11. API Key 创建（FR-KEY-001）

```mermaid
sequenceDiagram
    actor U as 超管
    participant W as console-web
    participant A as console-api
    participant C as gvos-core
    participant PG as console PG

    U->>W: 创建 core API Key
    W->>A: POST /api/v1/ops/keys
    A->>A: RBAC ops.keys.write
    A->>C: POST /v1/admin/keys
    C-->>A: 明文 key（仅此一次）+ 前缀
    A->>PG: audit key.create（只记前缀）
    A-->>W: 明文（响应一次）
    W-->>U: 强制复制提示；列表稍后仅前缀
```

---

## 12. 系统上下文总览（部署期）

```mermaid
sequenceDiagram
    participant Web as console-web
    participant API as console-api
    participant PG as console-PG
    participant Redis as Redis
    participant Core as gvos-core
    participant NATS as NATS(P2)

    Web->>API: 业务 HTTPS
    API->>PG: 用户/RBAC/审计/任务
    API->>Redis: 可选缓存/队列
    API->>Core: Admin/Tenant/Stats/Recording HTTP
    Note over API,NATS: P2 仅订阅 gvos.* 做看板<br/>默认不发布计费命令
```

---

## 13. 实现时注意

1. 时序中的路径为逻辑路径；物理路由以实现为准，但**角色与密钥流向不可变**。  
2. 新增写操作必须补：RBAC → core 调用 → audit 三段。  
3. 若 core 增加 teardown admin API，在本文件追加「强制拆线」时序，并关闭 gaps.md 对应项。

---

## 14. 修订记录

| 版本 | 日期 | 说明 |
|---|---|---|
| v1.0 | 2026-11-22 | 首版：登录、BFF、充值、CDR、录音、IP、网关、门户、导出、Key |
