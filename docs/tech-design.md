# gvos-console 详细技术方案

| 字段 | 值 |
|---|---|
| 版本 | v1.0 |
| 状态 | 已定稿，可供开发 |
| 日期 | 2026-11-22 |
| 隶属 | [PRD.md](PRD.md) · [functional-spec.md](functional-spec.md) |
| 关联 | [data-model.md](data-model.md) · [data-structures.md](data-structures.md) · [sequences.md](sequences.md) |

---

## 1. 设计目标

1. **边界清晰**：console 只消费 gvos-core 的 HTTP（及可选 NATS 只读），不拥有计费权威数据。
2. **可交接**：模块、接口、表结构、时序均可被其他智能体按 FR 实现。
3. **轻量可运维**：单进程 BFF，无微服务框架；与 core 同网部署即可。
4. **安全默认**：密钥不出浏览器；RBAC 前后端双检；写操作全审计。

---

## 2. 总体架构

```
┌─────────────────────────────────────────────────────────┐
│  Browser                                                 │
│  web/  Vue3 + TS + Vite + Arco Design Pro                │
│   · /ops/*   运营台                                      │
│   · /portal/* 租户台                                     │
└───────────────────────┬─────────────────────────────────┘
                        │ HTTPS + JWT (Authorization: Bearer)
                        ▼
┌─────────────────────────────────────────────────────────┐
│  api/  console-api  (Go 1.22+, net/http 推荐或 Gin)      │
│  ┌─────────┐ ┌──────┐ ┌───────┐ ┌─────────────────────┐ │
│  │ auth    │ │ rbac │ │ audit │ │ bff (core client)   │ │
│  └────┬────┘ └──┬───┘ └───┬───┘ └──────────┬──────────┘ │
│       │         │         │                │            │
│  ┌────▼─────────▼─────────▼────┐           │            │
│  │ store (PG) + cache (Redis*) │           │            │
│  └─────────────────────────────┘           │            │
└───────────┬────────────────────────────────┼────────────┘
            │                                │
            │ console 自有库                  │ Bearer API Key
            ▼                                ▼
     PostgreSQL (console)              gvos-core :8080
                                       /v1/admin|tenant|stats
                                       /openapi.json
                                       /v1/recording/...
                            (P2 可选) NATS 只读订阅 gvos.>
```

\* Redis：**MVP 可选**；P1 异步任务/会话热数据建议启用。见 [data-model.md](data-model.md)。

---

## 3. 进程与部署拓扑

| 组件 | 镜像/产物 | 端口 | 依赖 |
|---|---|---|---|
| `console-web` | 静态资源 + nginx | 80/443 | → console-api |
| `console-api` | Go 二进制 | 8000 | → PG；→ gvos-core；→ Redis(可选) |
| `console-postgres` | postgres:16 | 5432 | 卷持久化 |
| `console-redis` | redis:7（可选） | 6379 | 无持久或 AOF |

部署原则：

- console **不得**挂载 core 的数据库 DSN 做业务写。
- 与 core 建议同一 Docker network / K8s namespace，或经内网 LB。
- 生产：TLS 终止在 Ingress/nginx；api 仅集群内可达亦可。

---

## 4. 后端模块设计（api/）

### 4.1 目录

```
api/
  cmd/console-api/main.go      # 装配：conf → store → services → mux → serve
  internal/
    conf/                      # 环境变量/文件配置
    auth/                      # 登录、JWT、密码哈希
    rbac/                      # 权限解析、中间件
    audit/                     # 写审计
    bff/
      coreclient/              # HTTP client 到 gvos-core
      ops/                     # /api/v1/ops/** 处理器
      portal/                  # /api/v1/portal/** 处理器
    store/                     # PG 访问（users/roles/audit/tasks）
    cache/                     # Redis 封装（可 no-op）
    httpx/                     # 统一 JSON、错误、request_id
    worker/                    # P1：导出/导入异步任务
  configs/
  migrations/                  # console 库 SQL
```

### 4.2 HTTP 路由约定

| 前缀 | 用途 |
|---|---|
| `GET /healthz` | 存活 |
| `GET /readyz` | 就绪（PG ping；可选 core health） |
| `/api/v1/auth/*` | 登录域 |
| `/api/v1/ops/**` | 运营 BFF → core admin |
| `/api/v1/portal/**` | 租户 BFF → core tenant |
| `/api/v1/users` `/api/v1/roles` | console 用户角色 |
| `/api/v1/audit` | 审计查询 |
| `/api/v1/tasks` | P1 异步任务 |

路由库：**Go 1.22+ `http.ServeMux` 方法模式（推荐）** 或 Gin；二者勿混用。

### 4.3 中间件链（顺序）

```
RequestID → AccessLog → Recover → CORS(若需要) → AuthJWT(除 login/healthz)
  → RBAC(permission) → Handler → Audit(写操作 after success)
```

### 4.4 对 core 的客户端

- BaseURL：`GVOS_CORE_BASE_URL`
- 默认头：`Authorization: Bearer ${GVOS_CORE_API_KEY}`、`X-Request-Id`、`User-Agent: gvos-console-api/<ver>`
- 超时：`GVOS_CORE_TIMEOUT`（默认 10s）
- 动钱：自动附加 `Idempotency-Key`（见数据结构）
- 错误：解析 core `{"error":{code,message}}`，映射为 BFF 错误包络（可原样透传 code）
- **禁止**把 API Key 写入响应体或日志明文（日志可打 key 前缀）

录音流：BFF 反向代理 `GET /v1/recording/...`，浏览器只带 console JWT。

### 4.5 租户隔离

- JWT 含 `tenant_id`：
  - `NULL`/空 → 运营员，可访问 `/api/v1/ops/**`（受 RBAC）
  - 非空 → 仅 `/api/v1/portal/**`；BFF 调 core tenant API，**不得**用 admin API + 客户端传入的 tenant 覆盖
- 越权：直接 403 `FORBIDDEN`

---

## 5. 前端模块设计（web/）

### 5.1 技术基座

- Vue 3 + TypeScript + Vite
- **Arco Design Pro Vue**（布局、权限路由、ProTable/ProForm）
- 状态：Pinia
- 请求：axios/fetch 封装，统一挂 JWT、处理 401→登录页

### 5.2 路由分区

```
/login
/ops/dashboard
/ops/accounts ...
/portal/dashboard
/portal/cdrs ...
/403 /404
```

权限：路由 `meta.permission` ↔ 用户 `perms[]`；与 BFF 权限码一致（见 functional-spec §0.1）。

### 5.3 与 BFF 契约

- 前端 **只**请求 console-api，不直连 gvos-core。
- 列表分页：透传 `cursor`/`limit`/`next_cursor`。
- 危险操作：`Modal.confirm` + 后端再鉴权。

---

## 6. 安全方案

| 项 | 方案 |
|---|---|
| 密码 | argon2id（memory/time/threads 写入 conf） |
| Token | JWT HS256（或 RS256）；`exp` 短（如 8h）+ 可选 refresh（P1） |
| 传输 | 生产 HTTPS；Cookie 方案则 SameSite=Lax + CSRF |
| 密钥 | `JWT_SECRET`、`GVOS_CORE_API_KEY` 仅环境变量 |
| 审计 | 所有写操作 + 登录成败 |
| 限流 | P1：登录接口按 IP 限流（Redis） |

---

## 7. 配置清单

| 变量 | 必填 | 说明 |
|---|---|---|
| `CONSOLE_HTTP_ADDR` | 是 | 如 `:8000` |
| `CONSOLE_DB_DSN` | 是 | console PG |
| `JWT_SECRET` | 是 | ≥32 字节随机 |
| `CONSOLE_BOOTSTRAP_PASSWORD` | 首装 | admin 初始密码 |
| `GVOS_CORE_BASE_URL` | 是 | core 根 URL |
| `GVOS_CORE_API_KEY` | 是 | 服务账号 |
| `GVOS_CORE_TIMEOUT` | 否 | 默认 10s |
| `REDIS_URL` | 否 | 空=禁用缓存/用内存退化 |
| `CORS_ORIGINS` | 否 | 逗号分隔；同源反代可空 |
| `LOG_LEVEL` | 否 | info/debug |

---

## 8. 可观测性

- 结构化日志：`request_id`、`user_id`、`path`、`status`、`latency_ms`、`core_status`
- Metrics（P1）：HTTP QPS、core 调用延迟/错误率、登录失败数
- Tracing（P2）：可选 OTel，向 core 传 `traceparent`

---

## 9. 测试策略

| 层 | 内容 |
|---|---|
| 单元 | JWT、RBAC、幂等 key、错误映射 |
| 集成 | testcontainers 或 compose：PG + mock core HTTP |
| 契约 | 对 core 路径的 fixture（stats/accounts/topup/cdrs） |
| E2E | P1：登录→充值→CDR |

---

## 10. 演进路线（技术）

| 阶段 | 技术动作 |
|---|---|
| M0 | 脚手架、认证、BFF 打通 stats |
| M1 | P0 业务代理全开、审计、种子角色 |
| M2 | Redis 任务队列、门户、导出 worker（可同进程 goroutine） |
| M3 | NATS 只读订阅、SSE/WS 推送；若 worker 需独立扩容再拆进程（仍不必上微服务框架） |

---

## 11. 明确拒绝的技术方案

- Kratos / go-zero / 服务网格作为 MVP 依赖
- console 写 core 的 Postgres
- 前端直连 core OpenAPI
- 在 BFF 内实现计费/步长/进一算法
- 双路由框架并存

---

## 12. 修订记录

| 版本 | 日期 | 说明 |
|---|---|---|
| v1.0 | 2026-11-22 | 首版；对齐 PRD v1.1 轻量 BFF |
