# Zest Web Platform — 设计文档

> 版本：v1.0 | 日期：2026-05-03 | 状态：设计阶段

---

## 1. 概述

Zest 当前是一个 Go 编写的 CLI 测试工具，支持 YAML/JSON 用例定义、HTTP 执行、断言、变量提取和 Suite 依赖编排。

本设计的目标：基于现有 Zest 代码，构建一个 **Web 测试管理平台**。前端 Vue 3、后端 Go + Gin、执行端 Zest 以 MQ 监听模式常驻运行，三端通过 RabbitMQ 通信，完全解耦、独立启动。

### 核心约束

- 三端完全独立，无代码级耦合
- 仅通过 RabbitMQ 通信
- API Server (管理端) 不引用 Zest 代码
- Zest 双模式运行：CLI 输入文件路径 或 MQ 监听
- 日志使用 `log/slog` 标准库
- 数据库：MySQL + GORM
- 考虑未来多类型执行器的扩展性

---

## 2. 架构总览

```
┌─────────────────────────────────────────────┐
│              Vue 3 前端                      │
│  Dashboard | 用例 | 集合 | 环境 | 报告        │
│  (轮询 GET /api/jobs/:id 获取执行进度)         │
└────────────────────┬────────────────────────┘
                     │ REST API (JWT)
                     ▼
┌─────────────────────────────────────────────┐
│         API Server (Go + Gin + slog)         │
│                                              │
│  handler → service → repository(GORM) → MySQL│
│                                              │
│  功能：                                       │
│  - 用户认证 / 环境管理 / 用例 CRUD / 集合 CRUD  │
│  - 触发执行 → 发布 test_jobs (Exchange topic)  │
│  - 消费 results 队列 → 落地 job_results 表     │
│  - 提供任务状态 / 报告查询接口                  │
│                                              │
│  mq/                                         │
│  ├── publisher: 发布到 test_jobs Exchange     │
│  └── consumer: 消费 test_results Queue        │
└────────────────┬────────────┬───────────────┘
                 │ Publish    │ Consume
                 ▼            ▼
┌──────────────────────────────────────────────┐
│              RabbitMQ                        │
│                                              │
│  Exchange: test_jobs (topic, durable)        │
│    routing_key: test.job.api                 │
│    routing_key: test.job.ui   (未来)          │
│                                              │
│  Queue: test.job.api → Zest 执行端            │
│  Queue: test.job.ui  → UI 执行端    (未来)    │
│  Queue: test_results  → API Server 消费       │
└──────┬─────────────┬────────────────────────┘
       │ bind:       │ bind:
       │ test.job.api│ test.job.ui (未来)
       ▼             ▼
┌──────────────┐ ┌──────────────────┐
│  Zest (serve)│ │  UI Worker       │
│              │ │  (未来，不同语言)  │
│  cmd/zest/   │ │  Playwright/     │
│  serve.go    │ │  Selenium        │
│              │ │                  │
│  consume ←   │ │  consume ←       │
│  publish  →  │ │  publish  →      │
└──────────────┘ └──────────────────┘
```

### 启动方式（三端独立）

```bash
# 终端 1：Zest 执行服务
zest serve --amqp amqp://guest:guest@localhost:5672

# 终端 2：API 管理端
cd server && go run ./cmd/server

# 终端 3：前端
cd web && npm run dev
```

---

## 3. 项目目录结构

```
zesty/
├── api_test/                       # Zest 执行端 (现有项目 + 新增 MQ 监听)
│   ├── cmd/zest/
│   │   ├── main.go                 # 入口：run / serve 双模式
│   │   ├── main_test.go            # 现有测试
│   │   └── serve.go                # 新增：serve 模式入口
│   ├── internal/
│   │   ├── mq/                     # 新增：RabbitMQ 通信
│   │   │   ├── consumer.go         #   consume test.job.api
│   │   │   └── publisher.go        #   publish test_results
│   │   ├── runner/                 # 现有：用例/集合执行引擎
│   │   ├── executor/               # 现有：请求执行器
│   │   ├── assertx/                # 现有：断言引擎
│   │   ├── model/                  # 现有：领域模型
│   │   ├── templating/             # 现有：变量渲染
│   │   ├── loader/                 # 现有：YAML/JSON 加载
│   │   ├── report/                 # 现有：报告生成
│   │   ├── finder/                 # 现有：文件发现
│   │   ├── app/                    # 现有：运行编排
│   │   └── zerr/                   # 现有：错误码
│   ├── examples/                   # 现有：示例用例
│   └── go.mod
│
├── server/                         # API 管理端 (独立 Go module)
│   ├── cmd/
│   │   └── server/
│   │       └── main.go             # 入口：初始化DB/RabbitMQ/路由
│   ├── config/
│   │   └── config.go               # 配置结构体 + YAML 读取
│   ├── router/
│   │   └── router.go               # 路由注册 + Gin 引擎
│   ├── middleware/
│   │   ├── auth.go                 # JWT 认证中间件
│   │   └── cors.go                 # CORS 中间件
│   ├── model/                      # GORM 数据模型 (Entity)
│   │   ├── user.go                 # 用户表
│   │   ├── test_case.go            # 测试用例表
│   │   ├── test_suite.go           # 用例集合表
│   │   ├── suite_case.go           # 集合-用例关联表
│   │   ├── environment.go          # 环境配置表
│   │   ├── test_job.go             # 执行任务表
│   │   └── job_result.go           # 用例结果表
│   ├── dto/                        # 请求/响应传输对象
│   │   ├── auth.go                 # 登录/注册
│   │   ├── case.go                 # 用例 CRUD
│   │   ├── suite.go                # 集合 CRUD
│   │   ├── environment.go          # 环境
│   │   └── job.go                  # 任务/结果
│   ├── handler/                    # Controller 层 (Gin Handler)
│   │   ├── auth_handler.go         # /api/auth/*
│   │   ├── case_handler.go         # /api/cases/*
│   │   ├── suite_handler.go        # /api/suites/*
│   │   ├── env_handler.go          # /api/environments/*
│   │   └── job_handler.go          # /api/jobs/*
│   ├── service/                    # 业务逻辑层
│   │   ├── auth_service.go
│   │   ├── case_service.go
│   │   ├── suite_service.go
│   │   ├── env_service.go
│   │   ├── job_service.go          # 核心：触发执行 + 聚合结果
│   │   └── report_service.go
│   ├── repository/                 # 数据访问层 (GORM)
│   │   ├── user_repo.go
│   │   ├── case_repo.go
│   │   ├── suite_repo.go
│   │   ├── env_repo.go
│   │   └── job_repo.go
│   ├── mq/                         # RabbitMQ 客户端
│   │   ├── publisher.go            # 发布任务到 test_jobs Exchange
│   │   └── consumer.go             # 消费 test_results Queue
│   ├── util/
│   │   ├── response.go             # 统一 JSON 响应
│   │   ├── errors.go               # 自定义错误码
│   │   └── validator.go            # 参数校验
│   └── go.mod
│
├── web/                            # Vue 3 前端
│   ├── src/
│   │   ├── views/                  # 页面组件
│   │   │   ├── Dashboard.vue       # 首页概览
│   │   │   ├── Login.vue           # 登录
│   │   │   ├── cases/              # 用例管理
│   │   │   ├── suites/             # 集合管理
│   │   │   ├── environments/       # 环境管理
│   │   │   ├── jobs/               # 任务列表/详情
│   │   │   └── reports/            # 报告查看
│   │   ├── api/                    # HTTP 请求封装
│   │   ├── router/                 # 路由配置
│   │   ├── stores/                 # Pinia 状态管理
│   │   └── components/             # 通用组件
│   └── package.json
│
└── docs/
    └── superpowers/
        └── specs/
            └── 2026-05-03-zest-web-platform-design.md  ← 本文档
```

---

## 4. 数据库设计 (MySQL + GORM)

### 4.1 users — 用户表

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | BIGINT UNSIGNED | PK, AUTO_INCREMENT | |
| username | VARCHAR(64) | UNIQUE, NOT NULL | 用户名 |
| password_hash | VARCHAR(255) | NOT NULL | bcrypt |
| role | VARCHAR(16) | DEFAULT 'user' | user / admin |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |
| updated_at | DATETIME | ON UPDATE CURRENT_TIMESTAMP | |

### 4.2 environments — 环境表

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | BIGINT UNSIGNED | PK | |
| name | VARCHAR(128) | NOT NULL | dev / staging / prod |
| base_url | VARCHAR(512) | NOT NULL | https://api.example.com |
| variables | JSON | | {"token": "xxx"} |
| user_id | BIGINT UNSIGNED | FK → users.id | 创建者 |
| created_at | DATETIME | | |
| updated_at | DATETIME | | |

### 4.3 test_cases — 测试用例表

与 Zest `model.TestCase` 结构一一对应：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | BIGINT UNSIGNED | PK | |
| case_key | VARCHAR(128) | UNIQUE, NOT NULL | 业务标识 (对应 Zest ID) |
| name | VARCHAR(255) | NOT NULL | 用例名称 |
| description | TEXT | | 用例描述 |
| protocol | VARCHAR(16) | DEFAULT 'http' | http / 未来扩展 |
| method | VARCHAR(16) | NOT NULL | GET / POST / PUT / DELETE |
| path | VARCHAR(512) | NOT NULL | /api/users |
| headers | JSON | | {"Content-Type": "app/json"} |
| body | JSON | | 请求体 |
| body_type | VARCHAR(16) | DEFAULT 'json' | json / form / raw |
| variables | JSON | | {"page": 1} |
| validate_rules | JSON | NOT NULL | 断言规则数组 |
| extract_rules | JSON | | {"token": "body.data.token"} |
| needs | JSON | | 依赖 case_key 列表 |
| user_id | BIGINT UNSIGNED | FK → users.id | |
| created_at | DATETIME | | |
| updated_at | DATETIME | | |

### 4.4 test_suites — 用例集合表

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | BIGINT UNSIGNED | PK | |
| name | VARCHAR(255) | NOT NULL | |
| description | TEXT | | |
| fail_fast | TINYINT(1) | DEFAULT 0 | |
| user_id | BIGINT UNSIGNED | FK → users.id | |
| created_at | DATETIME | | |
| updated_at | DATETIME | | |

### 4.5 suite_cases — 集合-用例关联表

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | BIGINT UNSIGNED | PK | |
| suite_id | BIGINT UNSIGNED | FK → test_suites.id | |
| case_id | BIGINT UNSIGNED | FK → test_cases.id | |
| sort_order | INT | DEFAULT 0 | |

### 4.6 test_jobs — 执行任务表

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | BIGINT UNSIGNED | PK | |
| job_id | VARCHAR(36) | UNIQUE, NOT NULL | UUID |
| job_type | VARCHAR(16) | DEFAULT 'api' | api / ui |
| run_type | VARCHAR(16) | NOT NULL | single / suite |
| suite_id | BIGINT UNSIGNED | FK → test_suites.id, NULLABLE | |
| environment_id | BIGINT UNSIGNED | FK → environments.id | |
| status | VARCHAR(16) | DEFAULT 'pending' | pending / running / completed / failed |
| total | INT | DEFAULT 0 | 用例总数 |
| passed | INT | DEFAULT 0 | |
| failed | INT | DEFAULT 0 | |
| skipped | INT | DEFAULT 0 | |
| triggered_by | BIGINT UNSIGNED | FK → users.id | |
| created_at | DATETIME | | |
| started_at | DATETIME | | |
| finished_at | DATETIME | | |

### 4.7 job_results — 用例执行结果表

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | BIGINT UNSIGNED | PK | |
| job_id | VARCHAR(36) | NOT NULL | 关联 test_jobs.job_id |
| case_key | VARCHAR(128) | NOT NULL | 对应 test_cases.case_key |
| case_name | VARCHAR(255) | | |
| status | VARCHAR(16) | NOT NULL | passed / failed / skipped |
| error_message | TEXT | | 失败原因 |
| extracts | JSON | | 提取的变量 |
| request_snapshot | JSON | | 执行时的请求快照 |
| response_snapshot | JSON | | 执行时的响应快照 |
| duration_ms | INT | DEFAULT 0 | |
| created_at | DATETIME | | |

### 4.8 ER 关系

```
users ──1:N── environments
users ──1:N── test_cases
users ──1:N── test_suites
test_suites ──1:N── suite_cases ──N:1── test_cases
users ──1:N── test_jobs
test_jobs ──1:N── job_results
environments ──1:N── test_jobs
```

---

## 5. RabbitMQ 消息协议

### 5.1 拓扑结构

| 组件 | 类型 | 名称 | 绑定 | durable |
|------|------|------|------|---------|
| Exchange | topic | `test_jobs` | — | yes |
| Queue | queue | `test.job.api` | `test.job.api` | yes |
| Queue | queue | `test.job.ui` (未来) | `test.job.ui` | yes |
| Queue | queue | `test_results` | — | yes |

**路由规则**：
- `routing_key = test.job.api` → 路由到 Queue `test.job.api` (Zest 消费)
- `routing_key = test.job.ui` → 路由到 Queue `test.job.ui` (UI Worker 消费)
- 结果统一发布到 Queue `test_results` (API Server 消费)

### 5.2 任务消息 (API Server → Zest)

**Exchange**: `test_jobs`
**Routing Key**: `test.job.api`
**persistent**: true

```json
{
  "job_id": "550e8400-e29b-41d4-a716-446655440000",
  "job_type": "api",
  "run_type": "suite",
  "environment": {
    "base_url": "https://staging.example.com",
    "variables": { "env_token": "abc123" }
  },
  "cases": [
    {
      "case_key": "get_user",
      "name": "获取用户信息",
      "protocol": "http",
      "method": "GET",
      "path": "/api/users/${env_token}",
      "headers": { "Authorization": "Bearer ${env_token}" },
      "body": null,
      "variables": {},
      "validate_rules": [
        { "equals": ["status_code", 200] },
        { "exists": ["body.data.id"] }
      ],
      "extract_rules": {},
      "needs": []
    }
  ],
  "suite_config": {
    "fail_fast": false
  }
}
```

### 5.3 结果消息 (Zest → API Server)

**Queue**: `test_results`
**persistent**: true

```json
{
  "job_id": "550e8400-e29b-41d4-a716-446655440000",
  "case_key": "get_user",
  "case_name": "获取用户信息",
  "status": "passed",
  "error_message": "",
  "extracts": { "user_id": 1 },
  "request_snapshot": {
    "method": "GET",
    "path": "/api/users/abc123",
    "headers": { "Authorization": "Bearer abc123" }
  },
  "response_snapshot": {
    "status_code": 200,
    "body": { "data": { "id": 1, "name": "test" } }
  },
  "duration_ms": 234,
  "event_type": "case_done",
  "extras": null
}
```

### 5.4 事件类型

| event_type | 说明 | 发送时机 |
|------------|------|----------|
| `case_start` | 用例开始执行 | 用例入队时 (可选) |
| `case_done` | 用例执行完成 | 每个用例完成后立即发送 |
| `job_start` | 任务开始 | 第一个用例开始前 |
| `job_done` | 全部完成 | 所有用例执行完毕 |

### 5.5 消费策略

| 参数 | 值 | 说明 |
|------|-----|------|
| prefetch | 1 | 一次只拿一条，处理完 ack 后再拿 |
| auto-ack | false | 手动确认，Worker 崩溃后消息自动 requeue |
| durable | true | Queue/Exchange 持久化 |
| persistent | true | 消息持久化到磁盘 |

---

## 6. API 接口设计

统一响应格式：

```json
{
  "code": 0,
  "data": {},
  "msg": "success"
}
```

错误码：
- `0` 成功
- `1001` 参数错误
- `1002` 未授权
- `1003` 资源不存在
- `2001` 业务错误
- `5000` 服务内部错误

### 6.1 认证模块 — `/api/auth`

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/auth/register` | 注册 |
| POST | `/api/auth/login` | 登录，返回 JWT |

### 6.2 环境模块 — `/api/environments`

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/environments` | 环境列表 |
| POST | `/api/environments` | 创建环境 |
| PUT | `/api/environments/:id` | 更新环境 |
| DELETE | `/api/environments/:id` | 删除环境 |

### 6.3 用例模块 — `/api/cases`

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/cases` | 用例列表 (分页) |
| GET | `/api/cases/:id` | 用例详情 |
| POST | `/api/cases` | 创建用例 |
| PUT | `/api/cases/:id` | 更新用例 |
| DELETE | `/api/cases/:id` | 删除用例 |

### 6.4 集合模块 — `/api/suites`

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/suites` | 集合列表 |
| GET | `/api/suites/:id` | 集合详情 (含成员列表) |
| POST | `/api/suites` | 创建集合 |
| PUT | `/api/suites/:id` | 更新集合 |
| DELETE | `/api/suites/:id` | 删除集合 |
| POST | `/api/suites/:id/cases` | 向集合添加用例 |
| DELETE | `/api/suites/:id/cases/:caseId` | 从集合移除用例 |
| PUT | `/api/suites/:id/cases/order` | 调整用例排序 |

### 6.5 任务模块 — `/api/jobs`

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/jobs/run` | 触发执行 { case_ids, env_id, suite_id } |
| GET | `/api/jobs/:id` | 任务状态 + 逐用例结果 |
| GET | `/api/jobs` | 历史任务列表 |

### 6.6 报告模块 — `/api/reports`

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/reports/:jobId` | 任务报告详情 |

---

## 7. Zest 执行端 (serve 模式) 设计

### 7.1 入口：cmd/zest/main.go

```go
func main() {
    if len(os.Args) < 2 {
        printUsage()
        os.Exit(1)
    }
    switch os.Args[1] {
    case "run":
        runCLI()    // 现有逻辑不变
    case "serve":
        runServe()  // 新增：MQ 监听模式
    default:
        printUsage()
    }
}
```

### 7.2 serve 模式参数

```
zest serve \
  --amqp amqp://guest:guest@localhost:5672 \
  --queue test.job.api \
  --workers 4
```

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `--amqp` | `amqp://guest:guest@localhost:5672` | RabbitMQ 连接地址 |
| `--queue` | `test.job.api` | 监听的队列名 |
| `--workers` | `4` | Suite 并发 worker 数 |

### 7.3 serve 模式主流程 (serve.go)

```go
func runServe() {
    // 1. 解析 CLI 参数
    // 2. 连接 RabbitMQ
    // 3. 声明/绑定 Queue
    // 4. 设置 prefetch=1, manual ack
    // 5. 循环消费：
    //    a. 收到消息 → 解析 JSON → Job
    //    b. 如果 run_type=="single"
    //           构造 model.TestCase → runner.RunCase()
    //           发布 case_done 结果
    //           发布 job_done
    //       c. 如果 run_type=="suite"
    //           暂时遍历 cases 依次调用 runner.RunCase()
    //           每完成一个 case 立即发布 case_done
    //           全部完成发布 job_done
    //           (后续可复用 runner.RunSuite 的 DAG 逻辑)
    //    d. msg.Ack(false)
    // 6. slog 关键节点日志
}
```

**MVP 注意**：run_type=suite 时 MVP 可以先简单遍历（不破坏 DAG），因为 DAG 逻辑在 `runner.RunSuite` 中依赖文件路径加载，需要做适配。可以先顺序执行，后续迭代再把 DAG 调度接入 MQ 消息。

### 7.4 关键日志

```go
slog.Info("job received", "job_id", job.JobID, "run_type", job.RunType, "cases", len(job.Cases))
slog.Info("case done", "job_id", job.JobID, "case_key", caseKey, "status", status)
slog.Info("job completed", "job_id", job.JobID, "passed", p, "failed", f, "skipped", s)
slog.Error("worker error", "err", err)
```

### 7.5 文件改动清单

| 文件 | 操作 | 说明 |
|------|------|------|
| `cmd/zest/main.go` | 修改 | 增加 `serve` 分支 |
| `cmd/zest/serve.go` | **新增** | serve 模式入口 |
| `internal/mq/consumer.go` | **新增** | RabbitMQ 消费者 |
| `internal/mq/publisher.go` | **新增** | RabbitMQ 发布者 |
| `go.mod` | 修改 | 增加 `rabbitmq/amqp091-go` 依赖 |

---

## 8. 数据流完整链路

```
用户点击 "执行" (前端)
      │
      │  POST /api/jobs/run
      │  { case_ids: [1,2,3], env_id: 5, suite_id: 10 }
      ▼
handler/job_handler.go
      │  ValidateJWT → 参数校验
      ▼
service/job_service.go.RunJob()
      │  1. 生成 job_id = uuid
      │  2. INSERT test_jobs (status=pending)
      │  3. SELECT test_cases + environment → 组装 Job 消息
      │  4. mq.publisher.Publish("test.job.api", jobMsg)
      │  5. UPDATE test_jobs SET status=running
      │  6. return job_id 给前端
      ▼
立即返回 job_id (前端开始轮询 GET /api/jobs/:jobId)
      │
      ▼
RabbitMQ Exchange test_jobs  →  Queue test.job.api
      │
      ▼
Zest (serve 模式) consumer.go 收到消息
      │
      │  对每个 case：
      │    - 构造 model.TestCase
      │    - runner.RunCase()
      │    - 立即 publish case_done 到 test_results
      ▼
RabbitMQ Queue test_results
      │
      ▼
server/mq/consumer.go 消费
      │  解析 event_type:
      │  - case_start → 无需操作 (可选更新 job_results)
      │  - case_done  → UPSERT job_results 表
      │  - job_done   → UPDATE test_jobs:
      │                  SET status=completed, passed=X, failed=Y, finished_at=NOW()
      ▼
数据库 test_jobs + job_results 更新完毕
      │
      ▼
前端轮询 GET /api/jobs/:jobId
      │  service/job_service.go.GetJobStatus()
      │  → 读 test_jobs (总进度) + job_results (逐条结果) → 聚合返回
      ▼
前端展示：进度条 (X/Y 完成) + 逐用例结果列表
```

---

## 9. MVPCU 分阶段

### Phase 1：用户 + 环境 + 用例 CRUD

```
后端：server → model/user, environment, test_case
             → handler: auth, env, case
             → router: 注册路由
             → middleware: JWT
前端：Vue 3 → Login → 环境管理 → 用例表单 CRUD
```

### Phase 2：执行链路打通

```
后端：server/mq/publisher + consumer
      service/job_service (RunJob + GetJobStatus)
      handler/job_handler
Zest：cmd/zest/serve.go + internal/mq/consumer + publisher
前端：任务触发按钮 + 执行进度页 (轮询)
```

### Phase 3：集合 + 报告 + 依赖编排

```
后端：model/test_suite + suite_case
      handler/suite_handler
      Zest 支持 DAG 调度 (从 MQ 消息中取 needs 依赖)
前端：集合管理页 + 报告详情页
```

---

## 10. 扩展性设计 (未来)

### 10.1 多类型执行器

新增 UI 自动化执行器时：

1. 新建一个独立的 Worker 项目 (任何语言)
2. 声明 Queue `test.job.ui`，绑定到 Exchange `test_jobs`，routing_key = `test.job.ui`
3. 消费消息 → 执行 → 发布结果到 `test_results` (格式不变)
4. API Server 在触发时根据业务标识设置 `routing_key = test.job.ui`

**无需改动任何现有代码**。前端渲染时根据 `extras.executor_type` 差异化展示（如 UI 执行器展示截图）。

### 10.2 高可用

| 层面 | 策略 |
|------|------|
| RabbitMQ | Exchange/Queue durable, message persistent, manual ack |
| Worker | prefetch=1，崩溃后消息自动 requeue 到其他 Worker |
| Worker 多实例 | 同一类型 Worker 竞争同一队列，天然负载均衡 |
| API Server | 无状态，可 Nginx 反向代理多实例 |
| MySQL | 主从 / 云数据库 (后续考虑) |

---

## 11. 技术选型

| 层级 | 技术 | 版本 | 说明 |
|------|------|------|------|
| 前端框架 | Vue 3 | ^3.4 | Composition API |
| 前端路由 | Vue Router | ^4 | |
| 前端状态 | Pinia | ^2 | |
| 前端 UI | Element Plus | ^2 | 可替换 |
| 前端 HTTP | axios | ^1 | |
| 后端框架 | Gin | ^1.10 | Go web |
| ORM | GORM | ^1.25 | MySQL 操作 |
| 认证 | jwt-go | ^5 | JWT 生成/校验 |
| 密码 | bcrypt | | golang.org/x/crypto |
| 消息队列 | RabbitMQ | 3.x | amqp091-go 客户端 |
| 日志 | log/slog | Go 1.21+ | 标准库 |
| 配置 | viper | ^1 | YAML 配置解析 |
| 数据库 | MySQL | 8.0 | |
| Go 版本 | 1.26+ | | |

---

## 12. 配置示例

### server/config/config.yaml

```yaml
server:
  port: 8080
  mode: debug  # debug / release

database:
  host: localhost
  port: 3306
  user: root
  password: root
  dbname: zest_platform
  charset: utf8mb4

rabbitmq:
  url: amqp://guest:guest@localhost:5672
  exchange: test_jobs
  result_queue: test_results

jwt:
  secret: your-secret-key-change-in-production
  expire_hours: 24
```

---

## 13. 自检清单

- [x] 三端完全独立，无代码级耦合
- [x] Zest 现有 CLI 功能不受影响
- [x] 消息协议与 Zest model 映射完整
- [x] 执行器扩展 (UI 自动化等) 无需改动架构
- [x] Worker 多实例 / 崩溃恢复 (prefetch=1 + manual ack)
- [x] 前端纯轮询，无 WebSocket 依赖
- [x] 使用 slog 标准日志库
- [x] 目录结构清晰 MVC 分层
- [x] MVP 分 3 阶段可独立交付
