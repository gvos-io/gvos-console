# gvos-console

**中文** · [English](README.en.md)

gvos 的管理与运营平台（Web 控制台）。

## 概览

![gvos-console 架构边界](docs/images/console-boundary.svg)

| | |
|---|---|
| 运营台 `/ops` | 账户/充值、费率、网关、CDR、录音、风控、黑名单、IP 准入、报表、Webhook、AXB、API Key、操作员、审计 |
| 租户台 `/portal` | 概览、子账户、话单、Webhook 自助（租户数据严格隔离） |
| 实时 | NATS 只读订阅 → SSE 看板；Alertmanager 告警入库 |

- **架构**：Vue 3 + TS + Arco Design 前端 · Go `net/http` 单进程 BFF · 自有 PostgreSQL
- **边界**：只消费 gvos-core 的 HTTP/NATS；不复制计费语义、不直连 core 数据库（详见 [ADR-0002](docs/adr/0002-console-core-domain-boundary.md)）
- **形态**：一套 Console（`/ops` 员工 + `/portal` 租户）；不拆独立管理/运营双后台
- **状态**：P0/P1/P2 全部完成（40 FR），仅 FR-TEAR-001 待 core 提供拆线 API

## 快速开始

```bash
# 1. BFF（需 PG 与 gvos-core 可达）
cd api && cp ../deploy/.env.example .env   # 填 GVOS_CORE_* 与 CONSOLE_DB_DSN
export $(cat .env | xargs) && go run ./cmd/console-api

# 2. 前端
cd web && npm install && npm run dev       # http://localhost:5173
```

首装 `admin` 密码：`CONSOLE_BOOTSTRAP_PASSWORD`，未设置则随机生成并仅打印一次到日志。

## 测试

```bash
cd api && go test ./...            # 单测 + 冒烟（无需 PG）
cd web && npm run build            # 类型检查 + 构建
python test/loop_tests.py          # 17 域 × 10 轮回归（需本地栈在运行）
```

## 部署

`deploy/`：docker-compose（PG + api + web/nginx）、Dockerfile ×2、nginx 反代。中文/English 界面右上角切换；品牌名可经 `window.__GVOS_BRAND__` 覆盖。

## 文档

[ADR（领域边界）](docs/adr/0002-console-core-domain-boundary.md) · [PRD](docs/PRD.md) · [功能规格](docs/functional-spec.md) · [技术方案](docs/tech-design.md) · [数据模型](docs/data-model.md) · [数据结构](docs/data-structures.md) · [时序图](docs/sequences.md) · [实现状态](docs/implementation-status.md) · [缺口](docs/gaps.md) · [AGENTS.md](AGENTS.md)
