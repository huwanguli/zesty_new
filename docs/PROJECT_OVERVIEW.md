# Zest Platform — Project Overview

> Auto-generated project document for AI session context.  
> **Goal**: Help any AI quickly understand the full codebase in a new session.

---

## 1. What This Project Is

Zest is an **API testing platform** with three independent components communicating via REST and RabbitMQ:

```
 Vue 3 前端 (web/) ──REST──▶ Go Gin 管理端 (server/) ──RabbitMQ──▶ Go CLI 执行端 (api_test/)
     轮询结果          pub job + sub result             执行 + 回传
```

| 组件 | 技术栈 | 端口 |
|------|--------|------|
| **前端** | Vue 3 + Pinia + Element Plus + Axios | 5173 (dev) |
| **管理端** | Go + Gin + GORM + MySQL + RabbitMQ | 9090 |
| **执行端** | Go CLI (`zest serve`) + runner engine | MQ consumer |

---

## 2. Directory at a Glance

```
zesty/
├── api_test/          # Zest 执行端 (Go module "Zest")
│   ├── cmd/zest/      # main.go (run/serve), serve.go (MQ worker)
│   ├── internal/
│   │   ├── runner/    # 用例执行 + DAG 套件调度
│   │   ├── assertx/   # 断言引擎 (14 种断言)
│   │   ├── executor/  # HTTP 执行器
│   │   ├── model/     # TestCase/Suite/Request
│   │   └── mq/        # MQ 消息协议
│   ├── go.mod
│
├── server/            # API 管理端 (Go module "zest-server")
│   ├── cmd/server/    # main.go 入口
│   ├── config/        # 硬编码配置
│   ├── database/      # GORM + AutoMigrate
│   ├── model/         # GORM 模型: User/TestCase/Suite/Job/Schedule
│   ├── repository/    # 数据访问层
│   ├── service/       # 业务层 (含 import/scheduler/report)
│   ├── handler/       # Gin Controller
│   ├── middleware/     # JWT/CORS/Logger
│   ├── mq/            # RabbitMQ pub/sub
│   ├── router/        # 路由 + 依赖注入
│   └── migrations/    # init.sql (完整 DDL)
│
├── web/               # Vue 3 前端
│   └── src/
│       ├── views/     # 8 个页面 + Layout + ImportDialog
│       ├── api/       # Axios 封装
│       ├── stores/    # Pinia auth
│       └── router/    # 11 条路由 + auth guard
│
└── docs/api.md        # 接口文档
```

---

## 3. Architecture & Data Flow

### 3.1 Job Execution Chain

```
  POST /api/jobs/run {case_ids: [1,2]} 
     │
     ▼
  job_service.RunJob() → mq.PublishJob("test.job.api", JobMsg)
     │
     ▼
  RabbitMQ Exchange "test_jobs" (topic)
     │ routing_key = test.job.api
     ▼
  Zest serve (MQ consumer) → runner.RunSuiteCases() → DAG 并发执行
     │ 每完成一个 case
     ▼
  publish to "test_results" queue (ResultMsg with event_type: "case_done")
     │ 全部完成
     ▼
  publish "job_done" (ResultMsg with total/passed/failed/skipped)
     │
     ▼
  server/mq/consumer.go → job_service.HandleResult()
     │  case_done → upsert job_results
     │  job_done  → update test_jobs + generate HTML report
     ▼
  frontend polling GET /api/jobs/:id every 2s
```

### 3.2 RabbitMQ Topology

| Component | Type | Name | Bind Key |
|-----------|------|------|----------|
| Exchange | topic | `test_jobs` | — |
| Queue | queue | `test.job.api` | `test.job.api` |
| Queue | queue | `test_results` | (direct publish) |

### 3.3 Cron Schedule Flow

```
  Server start → scheduler.Start() → load enabled schedules from DB
     │
  robfig/cron triggers → job_service.RunJob/RunSuite (with scheduleID)
     │
  Normal job execution chain ... 
```

---

## 4. Database (MySQL 8.0, `zest_platform`)

### 4.1 Tables Overview

| Table | Purpose | Key Field | Notes |
|-------|---------|-----------|-------|
| `users` | Auth | `username` (unique) | bcrypt password |
| `test_cases` | Test cases | `case_key` (unique) | One-to-one with Zest model |
| `test_suites` | Test suites | `id` | fail_fast flag |
| `suite_cases` | Suite→Case join | `(suite_id, case_id)` (unique) | many-to-many, sort_order |
| `test_jobs` | Execution jobs | `job_id` (UUID, unique) | status: pending/running/completed |
| `job_results` | Per-case results | `(job_id, case_key)` | UPSERT on conflict |
| `schedules` | Cron schedules | `id` | 6-segment cron (with seconds) |

### 4.2 test_cases Column Reference

```
case_key       VARCHAR(128)  — 唯一标识, 对应 Zest model.TestCase.ID
name           VARCHAR(255)  — 用例名称
base_url       VARCHAR(512)  — 目标服务地址
protocol       VARCHAR(16)   — http (default)
method         VARCHAR(16)   — GET/POST/PUT/DELETE
path           VARCHAR(512)  — 请求路径, 支持 ${var} 变量
headers        JSON          — 请求头
body           JSON          — 请求体
body_type      VARCHAR(16)   — json (default)
variables      JSON          — 请求变量
validate_rules JSON          — 断言规则数组
extract_rules  JSON          — 变量提取规则
needs          JSON          — 依赖的 case_key 列表
user_id        BIGINT        — FK to users
```

### 4.3 Validate Rules Format

```json
[{"equals": ["status_code", 200]}, {"exists": ["body.data"]}]
```

Supported assertions (`api_test/internal/assertx/*.go`):
`equals`, `not_equals`, `contains`, `not_contains`, `exists`, `not_exists`, `in`, `not_in`, `regex_match`, `greater_than`, `greater_or_equals`, `less_than`, `less_or_equals`, `length_equals`

JSON paths: `status_code`, `body`, `body.data.id`, `body.items[0].id`

### 4.4 DB Migration Notes

- No foreign key constraints (GORM AutoMigrate conflicts)
- MySQL 8.0 native JSON type for JSON columns
- Auto-increment BIGINT UNSIGNED PKs
- `ALTER TABLE test_jobs ADD COLUMN schedule_id BIGINT UNSIGNED DEFAULT NULL AFTER suite_id;` (added later)

---

## 5. API Reference (17 endpoints)

**Base**: `http://localhost:9090/api`  
**Auth**: Bearer JWT (except `/auth/*` and `/jobs/:id/report`)  
**Response**: `{ "code": 0, "data": {...}, "msg": "success" }`

| # | Method | Path | Auth | Description |
|---|--------|------|------|-------------|
| 1 | POST | `/auth/register` | No | Register user |
| 2 | POST | `/auth/login` | No | Login, returns JWT |
| 3 | GET | `/cases?page=1&page_size=20&search=` | Yes | List cases (with latest run) |
| 4 | GET | `/cases/:id` | Yes | Get case |
| 5 | POST | `/cases` | Yes | Create case |
| 6 | PUT | `/cases/:id` | Yes | Update case |
| 7 | DELETE | `/cases/:id` | Yes | Delete case |
| 8 | POST | `/cases/import` | Yes | Import (Swagger/Postman/URL list) |
| 9 | GET | `/suites` | Yes | List suites (with latest run) |
| 10 | GET | `/suites/:id` | Yes | Get suite with cases |
| 11 | POST | `/suites` | Yes | Create suite |
| 12 | PUT | `/suites/:id` | Yes | Update suite |
| 13 | DELETE | `/suites/:id` | Yes | Delete suite |
| 14 | POST | `/suites/:id/cases` | Yes | Add case to suite |
| 15 | DELETE | `/suites/:id/cases/:caseId` | Yes | Remove case from suite |
| 16 | GET | `/jobs?page=1&page_size=20` | Yes | List jobs |
| 17 | POST | `/jobs/run` | Yes | Run job `{case_ids:[], suite_id?, name?}` |
| 18 | GET | `/jobs/:id` | Yes | Job status + results |
| 19 | GET | `/jobs/:id/report` | **No** | Download HTML report |
| 20 | GET | `/schedules` | Yes | List schedules (with latest run) |
| 21 | POST | `/schedules` | Yes | Create schedule |
| 22 | PUT | `/schedules/:id` | Yes | Update schedule |
| 23 | DELETE | `/schedules/:id` | Yes | Delete schedule |

---

## 6. Frontend Pages

| Page | Route | Key Features |
|------|-------|-------------|
| Login | `/login` | Register/Login tabs, JWT persistence |
| Dashboard | `/` | Case/Suite/Job counts, pass rate, 7-day trend |
| CaseList | `/cases` | Search, batch select, batch delete, run single/batch, import |
| CaseDetail | `/cases/:id` | Form: basic info, request, headers, body, assertions, variables, extract, needs |
| ImportDialog | (modal) | Swagger/Postman/URL-list parser, preview, optional suite creation |
| SuiteList | `/suites` | Search, latest run status, clickable name to detail |
| SuiteDetail | `/suites/:id` | Case members, add/remove, run |
| JobList | `/jobs` | Search, status badges, pass/fail counts |
| JobDetail | `/jobs/:id` | Summary stats, per-case results with response, 2s polling, download report |
| ScheduleList | `/schedules` | Cron CRUD, preset builder, target selector, latest run |
| Profile | `/profile` | User info, logout |

### 6.1 Theme

Dark/light toggle in sidebar footer, persisted to localStorage. CSS variables in `web/src/style.css`:
- `--bg-primary`, `--bg-card`, `--text-primary`, `--accent`, `--border`, etc.
- Dark: GitHub-dark inspired (#0b0f14 base)
- Light: GitHub-light inspired (#f6f8fa base)

---

## 7. Key Design Decisions

### 7.1 Why No WebSocket?
Frontend polls `GET /api/jobs/:id` every 2s. Simpler than WebSocket, works through proxies, no connection management.

### 7.2 Why MQ Instead of Direct Call?
Three components completely decoupled. Zest worker can be in any language. Multiple workers can compete on same queue. Future executor types (UI automation) just bind to different routing keys.

### 7.3 Why In-Memory Runner (not file-based)?
`suite_runner_mem.go` takes `[]*model.TestCase` directly — no file loading needed. The MQ worker passes parsed cases straight to the runner. Reuses all DAG scheduling logic from `suite_runner.go`.

### 7.4 Why Auto-Prefix http:// on base_url?
Go's `net/http` requires full URLs with scheme. `http_executor.go` checks if `base_url` starts with `http` and auto-prepends it.

### 7.5 Why No Foreign Keys in MySQL?
GORM AutoMigrate tries to alter indexes referenced by FK constraints, causing `Error 1553`. Removed FKs, referential integrity managed in app code.

### 7.6 Report Generation
Self-contained HTML files in `server/reports/{job_id}.html`. Generated on `job_done` OR on-demand when downloading. Uses Go `html/template` with inline dark-themed CSS. Public endpoint (no auth, opens in new tab).

### 7.7 Import Flow
Two-phase: `doParse` sends `dry_run: true` to only parse without creating. `doImport` sends without `dry_run` to actually create. Prevents duplicates on preview.

---

## 8. How to Run

```bash
# Prerequisites: MySQL 8.0, RabbitMQ 3.x, Go 1.26+, Node 18+

# 1. Create database
mysql -u root -p < server/migrations/init.sql

# 2. Start RabbitMQ
docker run -d --name rabbitmq -p 5672:5672 rabbitmq:3-management

# Terminal 1: Zest execution worker
cd api_test && go run ./cmd/zest serve

# Terminal 2: API server
cd server && go run ./cmd/server

# Terminal 3: Frontend
cd web && npm install && npm run dev
```

Open `http://localhost:5173` in browser.

---

## 9. Git History (recent)

```
fad2a28 fix: generate report on-the-fly when file doesn't exist yet
251a40c fix: move report endpoint outside auth middleware
82ddb05 feat: HTML report — downloadable from JobDetail
231cfa9 feat: dashboard stats via frontend aggregation
742bd03 revert: rollback Dashboard to simple stats
f4930e1 feat: clickable latest run to job detail, schedule_id tracking
4d06e47 feat: latest execution columns + ECharts dashboard
39fdce8 fix: add suite name input in import dialog
f7b36cc fix: import dry_run — parse without creating
7cdaaf1 feat: batch import — Swagger/Postman/URL list parser
5706365 fix: replace abbreviated 删/✕ with 删除/−
0bd8684 feat: light/dark theme toggle
789b942 fix: inline response snapshot in JobDetail
7f32b8e feat: response snapshot on failure in CaseResult
1398f4f feat: needs dropdown shows existing case_keys
f4f8e43 feat: Vue 3 frontend — Element Plus
875937d feat: DAG concurrent scheduling via RunSuiteCases
```

---

## 10. Future Directions (not yet implemented)

| Feature | Status |
|---------|--------|
| Webhook notification (Feishu/DingTalk) | ⚪ Planned |
| API Definition / Interface Management | ⚪ Planned |
| Data-driven testing (CSV params) | ⚪ Planned |
| Swagger export from cases | ⚪ Planned |
| docker-compose one-click deploy | ⚪ Planned |
| UI automation executor (Playwright) | ⚪ Future |
