# Zest Web Platform — API 接口文档

> Base URL: `http://localhost:9090/api`  
> Content-Type: `application/json`  
> Auth: Bearer Token (JWT)

## 通用响应格式

```json
{ "code": 0, "data": {}, "msg": "success" }
```

| code | 说明 |
|------|------|
| 0 | 成功 |
| 1001 | 参数错误 |
| 1002 | 未授权 |
| 1003 | 资源不存在 |
| 2001 | 业务错误 |
| 5000 | 服务内部错误 |

---

## 1. 认证 `/auth`

### 1.1 注册

```
POST /api/auth/register
```

```json
// Request
{ "username": "admin", "password": "123456" }

// Success
{ "code": 0, "data": { "token": "eyJ...", "user_id": 1, "username": "admin", "role": "user" }, "msg": "success" }

// Fail
{ "code": 2001, "msg": "username already exists" }
```

```bash
curl -X POST http://localhost:9090/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"123456"}'
```

### 1.2 登录

```
POST /api/auth/login
```

```json
// Request
{ "username": "admin", "password": "123456" }

// Success
{ "code": 0, "data": { "token": "eyJ...", "user_id": 1, "username": "admin", "role": "user" }, "msg": "success" }

// Fail
{ "code": 2001, "msg": "invalid username or password" }
```

```bash
curl -X POST http://localhost:9090/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"123456"}'
```

---

## 2. 用例管理 `/cases`

> 需要认证：`Authorization: Bearer <token>`

### 2.1 用例列表（分页）

```
GET /api/cases?page=1&page_size=20
```

```json
{ "code": 0, "data": { "list": [...], "total": 1 }, "msg": "success" }
```

```bash
curl "http://localhost:9090/api/cases?page=1&page_size=20" \
  -H "Authorization: Bearer <token>"
```

### 2.2 用例详情

```
GET /api/cases/:id
```

```bash
curl http://localhost:9090/api/cases/1 \
  -H "Authorization: Bearer <token>"
```

### 2.3 创建用例

```
POST /api/cases
```

```json
{
  "case_key": "get_user",
  "name": "获取用户信息",
  "description": "通过ID获取用户详情",
  "base_url": "https://httpbin.org",
  "protocol": "http",
  "method": "GET",
  "path": "/get",
  "headers": { "Authorization": "Bearer ${token}" },
  "body": {},
  "body_type": "json",
  "variables": { "page": 1 },
  "validate_rules": [
    { "equals": ["status_code", 200] },
    { "exists": ["body.url"] },
    { "contains": ["body.url", "httpbin.org"] }
  ],
  "extract_rules": { "req_url": "body.url" },
  "needs": ["login"]
}
```

| 字段 | 必填 | 说明 |
|------|------|------|
| case_key | ✓ | 唯一标识 (对应 Zest `id`) |
| name | ✓ | 用例名称 |
| description | | 描述 |
| base_url | | 目标服务器地址，默认 `http://localhost` |
| protocol | | 协议，默认 `http` |
| method | ✓ | GET/POST/PUT/DELETE |
| path | ✓ | 请求路径，支持 `${var}` |
| headers | | 请求头 JSON |
| body | | 请求体 JSON |
| body_type | | 默认 `json` |
| variables | | 用例变量 JSON |
| validate_rules | ✓ | 断言规则数组 |
| extract_rules | | 变量提取规则 |
| needs | | 依赖的 case_key 列表 |

**validate_rules 支持的断言：**

| 断言 | 示例 |
|------|------|
| equals | `["status_code", 200]` |
| not_equals | `["status_code", 500]` |
| contains | `["body", "origin"]` |
| not_contains | `["body", "error"]` |
| exists | `["body.data.id"]` |
| not_exists | `["body.error"]` |
| in | `["body.role", ["admin","user"]]` |
| not_in | `["body.role", ["banned"]]` |
| regex_match | `["body.email", "^[\\w.]+@"]` |
| greater_than | `["body.data.age", 18]` |
| greater_or_equals | `["body.data.age", 0]` |
| less_than | `["body.data.price", 100]` |
| less_or_equals | `["body.data.price", 200]` |
| length_equals | `["body.data.items", 10]` |

**JSON 路径：** `status_code`, `body`, `body.data.id`, `body.items[0].id`

```bash
curl -X POST http://localhost:9090/api/cases \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "case_key": "get_ip",
    "name": "获取IP地址",
    "base_url": "https://httpbin.org",
    "method": "GET",
    "path": "/ip",
    "validate_rules": [{"equals":["status_code",200]},{"exists":["body.origin"]}]
  }'
```

### 2.4 更新用例

```
PUT /api/cases/:id
```

只传需要改的字段：

```json
{ "path": "/api/v2/ip", "base_url": "https://httpbin.org" }
```

```bash
curl -X PUT http://localhost:9090/api/cases/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"path":"/api/v2/ip"}'
```

### 2.5 删除用例

```
DELETE /api/cases/:id
```

```bash
curl -X DELETE http://localhost:9090/api/cases/1 \
  -H "Authorization: Bearer <token>"
```

---

## 3. 任务管理 `/jobs`

> 需要认证：`Authorization: Bearer <token>`

### 3.1 触发执行

```
POST /api/jobs/run
```

```json
// Request
{ "case_ids": [1, 2, 3] }

// Success
{ "code": 0, "data": { "job_id": "550e8400-..." }, "msg": "success" }
```

```bash
curl -X POST http://localhost:9090/api/jobs/run \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"case_ids":[1,2,3]}'
```

### 3.2 任务状态

```
GET /api/jobs/:job_id
```

```json
{
  "code": 0,
  "data": {
    "job": { "job_id": "xxx", "status": "running", "total": 3, "passed": 1, "failed": 0 },
    "results": [
      { "case_key": "get_ip", "status": "passed", "duration_ms": 234, "extracts": {...} }
    ]
  },
  "msg": "success"
}
```

```bash
curl http://localhost:9090/api/jobs/550e8400-... \
  -H "Authorization: Bearer <token>" | jq
```

### 3.3 历史列表

```
GET /api/jobs?page=1&page_size=20
```

```bash
curl "http://localhost:9090/api/jobs?page=1&page_size=20" \
  -H "Authorization: Bearer <token>" | jq
```

---

## 4. 端到端测试

```bash
# 1. 注册/登录
TOKEN=$(curl -s -X POST http://localhost:9090/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"123456"}' | jq -r '.data.token')

# 3. 创建用例
curl -X POST http://localhost:9090/api/cases \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "case_key": "get_ip",
    "name": "测试获取IP",
    "base_url": "https://httpbin.org",
    "method": "GET",
    "path": "/ip",
    "validate_rules": [
      {"equals":["status_code",200]},
      {"exists":["body.origin"]}
    ]
  }'

# 4. 触发执行
curl -X POST http://localhost:9090/api/jobs/run \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"case_ids":[1]}'

# 5. 轮询查看执行进度
curl http://localhost:9090/api/jobs/<job_id> \
  -H "Authorization: Bearer $TOKEN" | jq
```

---

## 5. 启动

```bash
# 1. 启动 RabbitMQ (docker)
docker run -d --name rabbitmq -p 5672:5672 -p 15672:15672 rabbitmq:3-management

# 2. 启动 Zest 执行端
cd api_test && go run ./cmd/zest serve

# 3. 启动 API 管理端
cd server && go run ./cmd/server
```
