# Zest Assertions (断言规则)

Zest 使用可扩展断言机制。  
在 `validate` 中，每一条规则采用**单键映射**格式：

```yaml
validate:
  - equals: ["status_code", 200]
  - contains: ["body.message", "success"]
```

> 一条规则必须只有一个 key（规则名）。

---

## 通用约定

- `status_code`：HTTP 状态码
- `body`：响应 body 字符串
- `body.xxx.yyy`：JSON 路径读取（仅当响应 body 可解析为 JSON）

---

## 规则列表

### 1) equals
判断相等。

```yaml
- equals: ["status_code", 200]
- equals: ["body.code", 0]
```

参数：
1. key（string）
2. expected（any）

---

### 2) not_equals
判断不相等。

```yaml
- not_equals: ["status_code", 500]
```

参数：
1. key（string）
2. expected（any）

---

### 3) contains
判断值包含子串。

```yaml
- contains: ["body.message", "success"]
- contains: ["body", "origin"]
```

参数：
1. key（string）
2. substring（string）

---

### 4) not_contains
判断值不包含子串。

```yaml
- not_contains: ["body.message", "error"]
```

参数：
1. key（string）
2. substring（string）

---

### 5) exists
判断 key 存在（可读取）。

```yaml
- exists: ["body.user.id"]
```

参数：
1. key（string）

---

### 6) not_exists
判断 key 不存在。

```yaml
- not_exists: ["body.debug.trace"]
```

参数：
1. key（string）

---

### 7) in
判断值在候选集合中。

```yaml
- in: ["status_code", [200, 201, 202]]
```

参数：
1. key（string）
2. candidates（array）

---

### 8) not_in
判断值不在候选集合中。

```yaml
- not_in: ["status_code", [500, 503]]
```

参数：
1. key（string）
2. candidates（array）

---

### 9) regex_match
正则匹配（Go regex）。

```yaml
- regex_match: ["body.url", "^https://httpbin\\.org/get$"]
```

参数：
1. key（string）
2. pattern（string, regex）

---

### 10) greater_than
数值大于。

```yaml
- greater_than: ["body.count", 0]
```

参数：
1. key（string）
2. expected（number）

---

### 11) greater_or_equals
数值大于等于。

```yaml
- greater_or_equals: ["status_code", 200]
```

参数：
1. key（string）
2. expected（number）

---

### 12) less_than
数值小于。

```yaml
- less_than: ["status_code", 300]
```

参数：
1. key（string）
2. expected（number）

---

### 13) less_or_equals
数值小于等于。

```yaml
- less_or_equals: ["body.count", 10]
```

参数：
1. key（string）
2. expected（number）

---

### 14) length_equals
长度相等（支持 string / array / object）。

```yaml
- length_equals: ["body.items", 3]
- length_equals: ["body.message", 15]
```

参数：
1. key（string）
2. expected length（number）

---

## `exists` vs `contains`

- `exists`：只判断路径是否存在，不关心内容
- `contains`：判断值内容是否包含指定子串

示例：

```yaml
validate:
  - exists: ["body.message"]                # key 存在即可
  - contains: ["body.message", "success"]   # 值必须包含 success
```

---

## 完整示例

```yaml
id: assert_rich
name: assert rich demo
base_url: https://httpbin.org
request:
  protocol: http
  method: GET
  path: /get
validate:
  - equals: ["status_code", 200]
  - not_equals: ["status_code", 500]
  - exists: ["body.url"]
  - contains: ["body", "httpbin.org"]
  - regex_match: ["body.url", "^https://httpbin\\.org/get$"]
  - in: ["status_code", [200, 201, 202]]
  - greater_or_equals: ["status_code", 200]
  - less_than: ["status_code", 300]
```

---

## 扩展新断言

新增规则步骤：

1. 在 `internal/assertx/` 新建文件（如 `starts_with.go`）
2. 实现 `Handler` 接口
3. 在 `init()` 中 `Register(&YourHandler{})`
4. YAML 直接使用新规则名：

```yaml
- starts_with: ["body.message", "ok"]
```

无需修改 `AssertRules` 主流程。