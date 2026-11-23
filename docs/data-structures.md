# gvos-console 核心数据结构

| 字段 | 值 |
|---|---|
| 版本 | v1.0 |
| 状态 | 已定稿 |
| 日期 | 2026-11-22 |
| 说明 | Go 后端为主；前端 TypeScript 对应类型并列。字段名 JSON 用 snake_case 或与实现统一（下文 JSON 示例用 snake_case）。 |

---

## 1. 约定

- 金额、通话字段：**透传 core**，console 不重新定义计费语义；下列 `Core*` 为 BFF 侧 DTO 形状示意，以 core OpenAPI/实响应为准。  
- ID：console 域用 UUID 字符串；core 账户 ID 等按 core 原样（常为字符串）。  
- 时间：RFC3339 / timestamptz。

---

## 2. 认证与主体

### 2.1 JWT Claims（Go）

```go
type Claims struct {
    Sub       string   `json:"sub"`        // user id
    Username  string   `json:"username"`
    TenantID  string   `json:"tenant_id"`  // empty = ops user
    Roles     []string `json:"roles"`      // role codes
    Perms     []string `json:"perms"`      // permission codes
    JTI       string   `json:"jti"`
    // standard: exp, iat, iss="gvos-console"
}
```

### 2.2 Login

```go
type LoginRequest struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

type LoginResponse struct {
    AccessToken string   `json:"access_token"`
    TokenType   string   `json:"token_type"` // "Bearer"
    ExpiresIn   int64    `json:"expires_in"` // seconds
    User        UserDTO  `json:"user"`
}

type UserDTO struct {
    ID          string   `json:"id"`
    Username    string   `json:"username"`
    DisplayName string   `json:"display_name"`
    TenantID    string   `json:"tenant_id,omitempty"`
    Roles       []string `json:"roles"`
    Perms       []string `json:"perms"`
}
```

### 2.3 TypeScript（web）

```ts
export interface UserInfo {
  id: string
  username: string
  display_name: string
  tenant_id?: string
  roles: string[]
  perms: string[]
}

export interface LoginResult {
  access_token: string
  token_type: 'Bearer'
  expires_in: number
  user: UserInfo
}
```

---

## 3. 统一 API 包络

### 3.1 错误（与 core 对齐）

```go
type ErrorBody struct {
    Error struct {
        Code    string         `json:"code"`
        Message string         `json:"message"`
        Details map[string]any `json:"details,omitempty"`
    } `json:"error"`
}
```

常见 code：`UNAUTHORIZED`、`FORBIDDEN`、`BAD_REQUEST`、`NOT_FOUND`、`CONFLICT`、`CORE_UNAVAILABLE`、`IDEMPOTENCY_CONFLICT`、以及透传的 `INSUFFICIENT_CREDIT` 等。

### 3.2 分页

```go
type CursorPage[T any] struct {
    Items      []T    `json:"items"`
    NextCursor string `json:"next_cursor"` // empty = end
}

// query: ?cursor=&limit=50
```

---

## 4. RBAC

```go
type Role struct {
    ID          string `json:"id"`
    Code        string `json:"code"`
    Name        string `json:"name"`
    Description string `json:"description"`
    IsSystem    bool   `json:"is_system"`
}

type Permission struct {
    ID     string `json:"id"`
    Code   string `json:"code"` // ops.accounts.topup
    Name   string `json:"name"`
    Module string `json:"module"`
}
```

路由元数据（前端）：

```ts
meta: { permission: 'ops.accounts.topup', title: '充值' }
```

---

## 5. 审计

```go
type AuditLog struct {
    ID             string         `json:"id"`
    ActorUserID    string         `json:"actor_user_id,omitempty"`
    ActorUsername  string         `json:"actor_username"`
    Action         string         `json:"action"`
    ResourceType   string         `json:"resource_type"`
    ResourceID     string         `json:"resource_id"`
    RequestID      string         `json:"request_id"`
    IP             string         `json:"ip,omitempty"`
    Success        bool           `json:"success"`
    ErrorCode      string         `json:"error_code,omitempty"`
    PayloadDigest  string         `json:"payload_digest,omitempty"`
    Detail         map[string]any `json:"detail,omitempty"`
    CreatedAt      time.Time      `json:"created_at"`
}
```

**Action 枚举（最低集）**

| action | 场景 |
|---|---|
| `auth.login` / `auth.login_failed` | 登录 |
| `auth.logout` | 登出 |
| `account.create` / `account.topup` | 账户 |
| `rate.upsert` | 费率 |
| `gateway.put` / `gateway.delete` | 网关 |
| `risk.replace` | 风控 |
| `blocklist.create` / `blocklist.delete` | 黑名单 |
| `ipallow.*` | IP 准入 |
| `recording.toggle` | 录音开关 |
| `key.create` / `key.revoke` | API Key |
| `user.create` / `user.update` / `role.assign` | 系统用户 |

---

## 6. 幂等

```go
type IdempotencyRecord struct {
    UserID         string          `json:"user_id"`
    IdemKey        string          `json:"idem_key"`
    Route          string          `json:"route"`
    RequestHash    string          `json:"request_hash"`
    ResponseStatus int             `json:"response_status"`
    ResponseBody   json.RawMessage `json:"response_body"`
    ExpiresAt      time.Time       `json:"expires_at"`
}
```

请求头：`Idempotency-Key: <uuid>`（浏览器可省略，由 BFF 对「同会话同表单」生成并回传，或前端生成一次）。

---

## 7. BFF ↔ gvos-core DTO（示意）

> 实现时以 core 实响应为准；此处定义 BFF **不得改写语义** 的透传边界。

### 7.1 Stats（工作台）

```go
// 字段随 core /v1/stats 变化；BFF 原样 JSON 转发亦可
type CoreStats struct {
    LiveCalls   int            `json:"live_calls"`
    // ... 其余字段 map 或具体化
    Raw         map[string]any `json:"-"`
}
```

### 7.2 账户 / 充值

```go
// 与 core POST /v1/admin/accounts/{id}/topup body 一致
// （实测 core admin_accounts.go：delta 正数充值 / 负数扣减，
//   delta=0 → 400；reason 缺省 core 侧补 "topup"）
type TopUpRequest struct {
    Delta  float64 `json:"delta"`
    Reason string  `json:"reason,omitempty"`
}

// 账户创建（core POST /v1/admin/accounts）：
// {"name","username","parent_id","rate_group","postpaid","credit"}
type AccountCreateRequest struct {
    Name      string  `json:"name"`
    Username  string  `json:"username"`
    ParentID  string  `json:"parent_id,omitempty"`
    RateGroup string  `json:"rate_group,omitempty"`
    Postpaid  bool    `json:"postpaid"`
    Credit    float64 `json:"credit"`
}

type TopUpResponse struct {
    // 透传 core
}
```

### 7.3 CDR

```go
type CDRQuery struct {
    Cursor string `json:"cursor"`
    Limit  int    `json:"limit"`
    // 扩展过滤：仅当 core 支持时加入
}

type CDRItem struct {
    CallID     string  `json:"call_id"`
    AccountID  string  `json:"account_id"`
    Dest       string  `json:"dest"`
    Duration   int     `json:"duration"`
    BilledSecs int     `json:"billed_secs"`
    Cost       float64 `json:"cost"` // 展示用；进位规则在 core
    // ...
}
```

### 7.4 网关 / 费率 / 风控

整组替换类：

```go
type GatewayReplaceRequest struct {
    Gateways []map[string]any `json:"gateways"` // 或强类型；提交前 UI diff
}
```

---

## 8. 异步任务（P1）

```go
type TaskStatus string

const (
    TaskPending   TaskStatus = "pending"
    TaskRunning   TaskStatus = "running"
    TaskSucceeded TaskStatus = "succeeded"
    TaskFailed    TaskStatus = "failed"
    TaskCancelled TaskStatus = "cancelled"
)

type Task struct {
    ID           string         `json:"id"`
    Type         string         `json:"type"` // cdr_export, rate_import
    Status       TaskStatus     `json:"status"`
    CreatedBy    string         `json:"created_by"`
    TenantScope  string         `json:"tenant_scope,omitempty"`
    Request      map[string]any `json:"request"`
    Progress     int            `json:"progress"`
    ResultURI    string         `json:"result_uri,omitempty"`
    ErrorMessage string         `json:"error_message,omitempty"`
    CreatedAt    time.Time      `json:"created_at"`
    FinishedAt   *time.Time     `json:"finished_at,omitempty"`
}
```

---

## 9. 配置结构

```go
type Config struct {
    HTTPAddr              string
    DBDSN                 string
    JWTSecret             string
    BootstrapPassword     string
    CoreBaseURL           string
    CoreAPIKey            string
    CoreTimeout           time.Duration
    RedisURL              string // empty = disabled
    CORSOrigins           []string
    IdempotencyTTL        time.Duration // default 24h
    StatsCacheTTL         time.Duration // default 10s
}
```

---

## 10. 前端视图模型（Ops）

```ts
export type PermissionCode =
  | 'ops.dashboard.read'
  | 'ops.accounts.read'
  | 'ops.accounts.write'
  | 'ops.accounts.topup'
  // ... 与 functional-spec §0.1 同步维护

export interface MenuRoute {
  path: string
  name: string
  permission?: PermissionCode
  children?: MenuRoute[]
}
```

---

## 11. 禁止出现的结构

- `BillingEngine` / `StepCharge` / `RoundUp7` 等计费实现拷贝  
- 浏览器侧 `CoreAPIKey`  
- console DB 中的 `balance`、`cdr` 业务镜像表（短缓存 key 除外，见 data-model）

---

## 12. 修订记录

| 版本 | 日期 | 说明 |
|---|---|---|
| v1.0 | 2026-11-22 | 首版 |
| v1.1 | 2026-11-22 | 修正 §7.2：topup 请求体字段按 core 实测为 `delta`（非 `amount`），补账户创建字段 |
