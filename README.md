# gvos-console

gvos 的**管理与运营平台**（Web 控制台）。

实现状态：**P0 + P1 + P2 + 生产化补全全部完成**（含 NATS 真实联调、Docker 镜像构建验证、白标/多语言）。唯一例外 FR-TEAR-001（强制拆线）等待 core 提供 `POST /v1/admin/calls/{id}/teardown`（见 gaps.md）。

## 多语言与白标

- 登录页/布局右上角可切换 **中文 / English**（Arco 组件文案随动，选择持久化）
- 品牌名默认 `gvos`；部署方可通过页面 `window.__GVOS_BRAND__ = "你的品牌"` 或用户 `localStorage.gvos_brand` 覆盖

## 文档包（开发必读）

| # | 交付物 | 文档 |
|---|---|---|
| 1 | 需求 PRD | [docs/PRD.md](docs/PRD.md) |
| 1b | 功能规格（FR 验收） | [docs/functional-spec.md](docs/functional-spec.md) |
| 2 | 详细技术方案 | [docs/tech-design.md](docs/tech-design.md) |
| 3 | 库表设计与 Redis/缓存 | [docs/data-model.md](docs/data-model.md) |
| 4 | 核心数据结构 | [docs/data-structures.md](docs/data-structures.md) |
| 5 | 功能时序图 | [docs/sequences.md](docs/sequences.md) |
| — | 智能体交接 | [AGENTS.md](AGENTS.md) |
| — | 实现状态 / 缺口 | [docs/implementation-status.md](docs/implementation-status.md) · [docs/gaps.md](docs/gaps.md) |

## 边界（硬约束）

| 系统 | 职责 |
|---|---|
| **gvos-core** | 话务/计费控制面：只对外提供 **HTTP API** 与 **NATS/MQ** |
| **gvos-console** | 运营管理台 + 租户自助台：只**消费** core，不复制计费语义，不直连写 core 账务库 |

## 技术选型（已定并落地）

| 层 | 选型 |
|---|---|
| 前端 | Vue 3 + TypeScript + Vite + Arco Design（`web/`） |
| 后端 | Go 1.22+，**`net/http` ServeMux**（已拍板，勿引入 Gin），单进程 BFF（`api/`） |
| 对 core | HTTP（`/v1/admin/*`、`/v1/tenant/*`）+ 可选 NATS 只读订阅 |
| console 数据 | 自有 PostgreSQL；Redis 可选（见 data-model） |

## 本地开发

```bash
# 1. 后端（需要 PG 与 gvos-core 可达）
cd api
cp ../deploy/.env.example .env        # 填 GVOS_CORE_* 与 CONSOLE_DB_DSN
set -a; source .env; set +a           # Windows: 逐个 set 或用 PowerShell $env:
go run ./cmd/console-api

# 2. 前端（dev 代理已指向 127.0.0.1:8000）
cd web
npm install
npm run dev                            # http://localhost:5173
```

首装：`admin` 密码来自 `CONSOLE_BOOTSTRAP_PASSWORD`，未设置则随机生成并**仅打印一次**到 api 日志。

## 测试

```bash
cd api && go test ./...     # 单测 + mock core 冒烟（无需 PG）
cd web && npm run build     # vue-tsc 类型检查 + 构建
```

## 部署

见 [deploy/docker-compose.yml](deploy/docker-compose.yml)（PG + api + web/nginx）与 [deploy/.env.example](deploy/.env.example)。
