# gvos-console 库表设计与 Redis / 缓存设计

| 字段 | 值 |
|---|---|
| 版本 | v1.0 |
| 状态 | 已定稿 |
| 日期 | 2026-11-22 |
| 库名建议 | `gvos_console` |
| 关联 | [tech-design.md](tech-design.md) · [data-structures.md](data-structures.md) |

---

## 1. 原则

> 跨仓权威判定见 [ADR-0002](adr/0002-console-core-domain-boundary.md)（三问 + 归属表）。

1. **本库只存 console 域**：用户、角色权限、审计、异步任务、UI 偏好、动钱幂等键、运维告警入库等。  
2. **不存**账户余额、费率、CDR、网关、风控规则、DID、Webhook 投递权威等（权威在 gvos-core）。  
3. 可对 core 只读结果做**短 TTL 缓存**（可选），缓存失效不影响正确性。  
4. 金额、通话状态**禁止**以 console 缓存为权威。  
5. 迁移：`api/migrations/00N_*.sql`，只增不改语义。

---

## 2. ER 关系（逻辑）

```
console_users ──< console_user_roles >── console_roles
                      │
                      └── console_role_permissions >── console_permissions

console_users ──< console_audit_logs
console_users ──< console_tasks
console_users ──< console_idempotency_keys   (可选，动钱幂等落库)
```

---

## 3. PostgreSQL 表设计

> 类型以 PostgreSQL 16 为准。时间一律 `timestamptz`。主键 `uuid`（应用生成 UUIDv7/v4）或 `bigserial`；下文统一 `uuid`。

### 3.1 `console_users`

| 列 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | uuid | PK | |
| username | varchar(64) | UNIQUE NOT NULL | 登录名 |
| password_hash | text | NOT NULL | argon2id 编码串 |
| display_name | varchar(128) | NOT NULL DEFAULT '' | |
| email | varchar(256) | NULL | 可选 |
| tenant_id | varchar(64) | NULL | 非空=租户门户用户；对应 core 租户 ID |
| status | varchar(16) | NOT NULL DEFAULT 'active' | `active`/`disabled` |
| last_login_at | timestamptz | NULL | |
| created_at | timestamptz | NOT NULL DEFAULT now() | |
| updated_at | timestamptz | NOT NULL DEFAULT now() | |

索引：`UNIQUE(username)`；`INDEX(tenant_id)`；`INDEX(status)`。

### 3.2 `console_roles`

| 列 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | uuid | PK | |
| code | varchar(64) | UNIQUE NOT NULL | 如 `super_admin`、`finance` |
| name | varchar(128) | NOT NULL | 展示名 |
| description | text | NOT NULL DEFAULT '' | |
| is_system | boolean | NOT NULL DEFAULT false | 系统预置不可删 |
| created_at | timestamptz | NOT NULL DEFAULT now() | |

### 3.3 `console_permissions`

| 列 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | uuid | PK | |
| code | varchar(128) | UNIQUE NOT NULL | 如 `ops.accounts.topup` |
| name | varchar(128) | NOT NULL | |
| module | varchar(64) | NOT NULL | 分组：accounts/cdr/... |

种子数据与 [functional-spec.md](functional-spec.md) §0.1 权限码表一致。

### 3.4 `console_user_roles`

| 列 | 类型 | 约束 |
|---|---|---|
| user_id | uuid | PK, FK → users ON DELETE CASCADE |
| role_id | uuid | PK, FK → roles ON DELETE CASCADE |

### 3.5 `console_role_permissions`

| 列 | 类型 | 约束 |
|---|---|---|
| role_id | uuid | PK, FK → roles ON DELETE CASCADE |
| permission_id | uuid | PK, FK → permissions ON DELETE CASCADE |

### 3.6 `console_audit_logs`

| 列 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | uuid | PK | |
| actor_user_id | uuid | NULL, FK | 系统任务可空 |
| actor_username | varchar(64) | NOT NULL DEFAULT '' | 冗余防用户删除丢上下文 |
| action | varchar(64) | NOT NULL | 如 `account.topup`、`auth.login` |
| resource_type | varchar(64) | NOT NULL DEFAULT '' | `account`/`gateway`/... |
| resource_id | varchar(128) | NOT NULL DEFAULT '' | |
| request_id | varchar(64) | NOT NULL DEFAULT '' | |
| ip | inet | NULL | |
| user_agent | varchar(512) | NOT NULL DEFAULT '' | |
| success | boolean | NOT NULL | |
| error_code | varchar(64) | NOT NULL DEFAULT '' | |
| payload_digest | varchar(128) | NOT NULL DEFAULT '' | 请求体哈希或摘要，忌存密钥明文 |
| detail | jsonb | NOT NULL DEFAULT '{}' | 非敏感上下文 |
| created_at | timestamptz | NOT NULL DEFAULT now() | |

索引：`(created_at DESC)`；`(actor_user_id, created_at DESC)`；`(action, created_at DESC)`。  
保留策略：建议 ≥180 天；可按月分区（P1）。

### 3.7 `console_idempotency_keys`（推荐 P0 动钱）

用于 BFF 在**重复提交**时返回首次结果（即使 core 也做幂等，console 侧可减少重复打 core）。

| 列 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | uuid | PK | |
| user_id | uuid | NOT NULL | |
| idem_key | varchar(128) | NOT NULL | 客户端或 BFF 生成 |
| route | varchar(128) | NOT NULL | 如 `POST /ops/accounts/{id}/topup` |
| request_hash | varchar(64) | NOT NULL | 规范化 body 哈希；冲突且 hash 不同 → 409 |
| response_status | int | NOT NULL | |
| response_body | jsonb | NOT NULL | 首次成功/业务失败响应 |
| created_at | timestamptz | NOT NULL DEFAULT now() | |
| expires_at | timestamptz | NOT NULL | 默认 now()+24h |

约束：`UNIQUE(user_id, idem_key, route)`。  
索引：`expires_at`（定时清理）。

### 3.8 `console_tasks`（P1）

| 列 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | uuid | PK | |
| type | varchar(32) | NOT NULL | `cdr_export`/`rate_import`/... |
| status | varchar(16) | NOT NULL | `pending`/`running`/`succeeded`/`failed`/`cancelled` |
| created_by | uuid | NOT NULL, FK | |
| tenant_scope | varchar(64) | NULL | 门户任务限定租户 |
| request | jsonb | NOT NULL | 查询条件/文件元数据 |
| progress | int | NOT NULL DEFAULT 0 | 0–100 |
| result_uri | text | NOT NULL DEFAULT '' | 下载地址或对象键 |
| error_message | text | NOT NULL DEFAULT '' | |
| created_at | timestamptz | NOT NULL DEFAULT now() | |
| started_at | timestamptz | NULL | |
| finished_at | timestamptz | NULL | |

索引：`(created_by, created_at DESC)`；`(status)` WHERE status IN ('pending','running')。

### 3.9 `console_user_preferences`（可选 P1）

| 列 | 类型 | 约束 | 说明 |
|---|---|---|---|
| user_id | uuid | PK, FK | |
| locale | varchar(16) | NOT NULL DEFAULT 'zh-CN' | |
| prefs | jsonb | NOT NULL DEFAULT '{}' | 表格列显隐等 |

---

## 4. 种子数据（迁移内）

1. 权限码：functional-spec §0.1 全量插入 `console_permissions`。  
2. 角色：`super_admin`、`finance`、`ops_network`、`risk`、`auditor`、`tenant_admin` + 角色-权限映射（§0.2）。  
3. 用户：`admin` + `CONSOLE_BOOTSTRAP_PASSWORD` 哈希；绑 `super_admin`。

---

## 5. Redis / 缓存设计

### 5.1 总则

| 项 | 约定 |
|---|---|
| 启用 | `REDIS_URL` 非空时启用；否则功能降级（会话仅 JWT、任务靠 PG 轮询） |
| Key 前缀 | `gvos:console:` |
| 序列化 | JSON（UTF-8）或原始字符串 |
| 禁止 | 缓存余额/费率作为写路径依据；禁止缓存 core API Key |

### 5.2 Key 一览

| Key 模式 | 类型 | TTL | 用途 |
|---|---|---|---|
| `gvos:console:session:{jti}` | string | 与 JWT 对齐或更短 | 登出黑名单 / JTI 吊销（多副本） |
| `gvos:console:login:fail:{ip}:{user}` | string/counter | 15m | 登录失败计数，≥5 锁定 |
| `gvos:console:refresh:{token}` | string(JSON) | 7d | refresh token（消费即删，旋转） |
| `gvos:console:rbac:user:{user_id}` | string(JSON) | 5m | 用户权限码集合缓存；用户/角色变更时 `DEL` |
| `gvos:console:core:stats` | string(JSON) | 5–15s | 工作台 `/v1/stats` 短缓存，防刷 |
| `gvos:console:core:health` | string | 5s | core `/healthz` |
| `gvos:console:idem:{user}:{key}:{route_hash}` | string | 24h | 幂等热路径（可与 PG 双写；PG 为权威） |
| `gvos:console:task:queue` | list | — | P1 任务队列（也可用 PG `FOR UPDATE SKIP LOCKED` 代替） |
| `gvos:console:task:progress:{id}` | hash | 24h | 进度热更新 |
| `gvos:console:ratelimit:{user}:{route}` | counter | 1m | API 限流（P1） |

### 5.3 缓存一致性

| 数据 | 策略 |
|---|---|
| RBAC | 写角色/用户后主动失效 `rbac:user:*` 相关 key |
| stats | TTL 短；允许轻微延迟；UI 提供「刷新」绕过（`Cache-Control: no-cache` 头） |
| 幂等 | 先查 Redis，miss 再查 PG；写入时双写 |
| 任务进度 | Redis 热读，完成态落 PG |

### 5.4 不用 Redis 时的降级

- 登录限流：进程内 token bucket（多副本不精确，可接受于 MVP）。  
- 权限：每请求查 PG（加本地单飞）。  
- 任务：`SELECT … FOR UPDATE SKIP LOCKED` 轮询。  
- stats：不缓存，直打 core。

---

## 6. 与 gvos-core 数据的边界表

| 数据 | 存储位置 | console 行为 |
|---|---|---|
| 操作员账号 | console PG | CRUD |
| 角色权限 | console PG (+ Redis 缓存) | CRUD |
| 操作审计 | console PG | append-only |
| 导出任务 | console PG (+ Redis) | 状态机 |
| 账户/余额/账本 | **core only** | HTTP 读写代理 |
| 费率/网关/风控/CDR | **core only** | HTTP 代理；stats 可短缓存 |
| SIP 注册 | **core only** | 只读代理 |
| 录音文件 | core/对象存储 | BFF 流式代理 |

---

## 7. 备份与清理

- PG：随部署方备份策略；审计表体积最大，优先分区+归档。  
- Redis：可丢；勿存唯一权威。  
- 幂等表：每日删 `expires_at < now()`。  
- 任务产物：TTL 7 天删除对象与行。

---

## 8. 示例 DDL（摘要）

完整迁移由实现智能体按本章生成；示意：

```sql
CREATE TABLE console_users (
  id uuid PRIMARY KEY,
  username varchar(64) NOT NULL UNIQUE,
  password_hash text NOT NULL,
  display_name varchar(128) NOT NULL DEFAULT '',
  email varchar(256),
  tenant_id varchar(64),
  status varchar(16) NOT NULL DEFAULT 'active',
  last_login_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE console_audit_logs (
  id uuid PRIMARY KEY,
  actor_user_id uuid REFERENCES console_users(id) ON DELETE SET NULL,
  actor_username varchar(64) NOT NULL DEFAULT '',
  action varchar(64) NOT NULL,
  resource_type varchar(64) NOT NULL DEFAULT '',
  resource_id varchar(128) NOT NULL DEFAULT '',
  request_id varchar(64) NOT NULL DEFAULT '',
  ip inet,
  user_agent varchar(512) NOT NULL DEFAULT '',
  success boolean NOT NULL,
  error_code varchar(64) NOT NULL DEFAULT '',
  payload_digest varchar(128) NOT NULL DEFAULT '',
  detail jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX console_audit_logs_created_idx ON console_audit_logs (created_at DESC);
```

---

## 9. 修订记录

| 版本 | 日期 | 说明 |
|---|---|---|
| v1.0 | 2026-11-22 | 首版 |
