# AGENTS.md — gvos-console 开发交接

本文件给**人类开发者与编码智能体**。实现前必读（完整交接包）：

1. [docs/adr/0002-console-core-domain-boundary.md](docs/adr/0002-console-core-domain-boundary.md) — **与 core 的领域边界 / 产品形态（权威）**  
2. [docs/PRD.md](docs/PRD.md) — 产品目标、边界、里程碑  
3. [docs/functional-spec.md](docs/functional-spec.md) — **按 FR-ID 实现与验收**  
4. [docs/tech-design.md](docs/tech-design.md) — 详细技术方案  
5. [docs/data-model.md](docs/data-model.md) — 库表与 Redis/缓存  
6. [docs/data-structures.md](docs/data-structures.md) — 核心数据结构  
7. [docs/sequences.md](docs/sequences.md) — 功能时序图  

上游控制面仓库（只读依赖契约）：`../gvos-core` 或 https://github.com/gvos-io/gvos-core  

重点阅读 core：

- `docs/api-conventions.md`
- `internal/api/openapi.go` / 运行时 `GET /openapi.json`
- **不要**把 `internal/api/ui.go` 当产品 UI 规范，它将被替代

---

## 硬约束（违反即不合格）

1. **gvos-core 只通过 HTTP / NATS 对外**；console 是消费者。  
2. **禁止** console 直连 core 业务库写账务/CDR/费率。  
3. **禁止** 浏览器持有 `GVOS_CORE_API_KEY` 或 `X-GVOS-Internal`。  
4. **禁止** UI 暴露或调用 `/v1/call/*`、`/v1/internal/*`。  
5. **禁止** 在 console 复刻计费步长、锁定、进位；金额进位以 core 为准。  
6. 产品名 **gvos**（无横杠），禁止文案「G-VOS」；人机产品名 **gvos-console**（不要改成 gvos-admin，见 ADR-0002）。  
7. 每个功能 PR 必须引用 **FR-ID**（如 `FR-ACCT-003`）；触及数据归属时对照 **ADR-0002 三问**。  
8. 技术栈锁定：前端 **Vue3 + Arco Design Pro**；后端 **Go 1.22+ + `net/http`（推荐）或 Gin**，单进程 BFF。**禁止**引入 Kratos/go-zero 等微服务框架（改动须先改 PRD）。  
9. **禁止** 在 console 建 accounts/CDR/rates/gateways 等业务权威或长期镜像表；**禁止** 现阶段拆「管理后台 / 运营后台」两个仓库（员工侧用 `/ops` + RBAC 视图）。

---

## 推荐实现顺序（智能体按此推进）

```
M0  FR-PLAT-001 脚手架
    FR-PLAT-002 BFF client
    FR-PLAT-003 登录
    FR-PLAT-004 RBAC
    FR-DASH-001 工作台（打通 core）
M1  FR-ACCT-* → FR-RATE-* → FR-CDR-* → FR-GW-* 
    → FR-RISK/BL/IP → FR-PKG → FR-REC → FR-REG → FR-KEY
    FR-PLAT-005 审计贯穿写操作
    FR-SYS-*
M2  FR-PORTAL-* → FR-RPT/WH/AXB → FR-TASK-* → FR-TEAR（若 core 就绪）
M3  FR-RT-*
```

每完成一个 FR：更新（可选）`docs/implementation-status.md` 中状态：`todo|doing|done|blocked`。

---

## 仓库结构（创建时按此落地）

```
gvos-console/
  AGENTS.md
  README.md
  api/                 # Go BFF（net/http 或 Gin，二选一）
    cmd/console-api/
    internal/
      auth/
      rbac/
      audit/
      bff/             # core client + ops/portal handlers
      conf/
      store/           # console DB
    configs/
    openapi/           # console 自身 OpenAPI（可选）
  web/                 # Arco Design Pro
    src/
      views/ops/
      views/portal/
      api/
      router/
      store/
  deploy/
    docker-compose.yml
    Dockerfile.api
    Dockerfile.web
  docs/
    PRD.md
    functional-spec.md
    gaps.md            # 实现期维护
```

---

## 环境变量（最低集）

| 变量 | 说明 |
|---|---|
| `CONSOLE_HTTP_ADDR` | 如 `:8000` |
| `CONSOLE_DB_DSN` | console 自有 Postgres |
| `JWT_SECRET` | HMAC 密钥 |
| `CONSOLE_BOOTSTRAP_PASSWORD` | 首装 admin 密码 |
| `GVOS_CORE_BASE_URL` | 如 `http://gv-core:8080` |
| `GVOS_CORE_API_KEY` | 服务端调用 admin API |
| `GVOS_CORE_TIMEOUT` | 默认 `10s` |

---

## 验收口令

对任意已声称完成的 FR，检查：

- [ ] functional-spec 中该 FR 的「验收」条目可演示或自动化通过  
- [ ] 写操作有审计（适用时）  
- [ ] 权限码生效（前后端）  
- [ ] 无密钥泄露  
- [ ] 未引入计费逻辑副本  

---

## 与 gvos-core 协作

- 发现 API 不足 → 写入 `docs/gaps.md`，不要在 console 旁路「临时直连数据库」。  
- 品牌/契约变更以 core 的 `api-conventions` 为准；破坏性变更等 core `/v2`。  
- 本地联调：先起 core（compose），再起 console，指向 core 的 API 端口。

---

## 不要做的事

- 不要扩展本 PRD 范围到媒体面/信令源码改造。  
- 不要引入微服务框架（Kratos/go-zero 等），也不要混用 `net/http` 与 Gin；不要替换 Arco Pro 为其它中后台套件（除非修订 PRD）。  
- 不要提交真实密钥、生产 DSN、客户话单样本到 git。
