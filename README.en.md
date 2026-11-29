# gvos-console

**English** · [中文](README.md)

The management & operations platform (web console) for gvos.

## Overview

![gvos-console architecture boundary](docs/images/console-boundary.svg)

| | |
|---|---|
| Ops console `/ops` | Accounts/top-up, rates, gateways, CDRs, recording, risk rules, blocklist, IP allowlist, reports, webhooks, AXB, API keys, operators, audit |
| Tenant portal `/portal` | Overview, sub-accounts, CDRs, self-service webhooks (strict tenant isolation) |
| Realtime | Read-only NATS subscription → SSE dashboard; Alertmanager alert ingestion |

- **Architecture**: Vue 3 + TS + Arco Design frontend · Go `net/http` single-process BFF · own PostgreSQL
- **Boundary**: consumes gvos-core over HTTP/NATS only; never duplicates billing semantics or touches core's database
- **Status**: P0/P1/P2 complete (40 FRs); only FR-TEAR-001 awaits a teardown admin API in core

## Quick start

```bash
# 1. BFF (requires PG and gvos-core reachable)
cd api && cp ../deploy/.env.example .env   # fill GVOS_CORE_* and CONSOLE_DB_DSN
export $(cat .env | xargs) && go run ./cmd/console-api

# 2. Frontend
cd web && npm install && npm run dev       # http://localhost:5173
```

First-boot `admin` password: `CONSOLE_BOOTSTRAP_PASSWORD`, or randomly generated and printed to the log exactly once.

## Testing

```bash
cd api && go test ./...            # unit + smoke (no PG needed)
cd web && npm run build            # type check + build
python test/loop_tests.py          # 17 domains × 10 rounds (needs the local stack running)
```

## Deployment

`deploy/`: docker-compose (PG + api + web/nginx), two Dockerfiles, nginx reverse proxy. Switch 中文/English from the top-right corner; brand name overridable via `window.__GVOS_BRAND__`.

## Docs

[ADR (domain boundary)](docs/adr/0002-console-core-domain-boundary.md) · [PRD](docs/PRD.md) · [Functional spec](docs/functional-spec.md) · [Tech design](docs/tech-design.md) · [Data model](docs/data-model.md) · [Data structures](docs/data-structures.md) · [Sequences](docs/sequences.md) · [Implementation status](docs/implementation-status.md) · [Gaps](docs/gaps.md) · [AGENTS.md](AGENTS.md)
