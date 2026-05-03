# Zest

轻量、可扩展的接口测试运行器（Go）。  
支持单用例、目录批量、Suite 依赖编排、并发执行、断言、变量提取、报告导出。

---

## 功能特性

- ✅ YAML 用例定义
- ✅ 单 case 运行 / 目录运行
- ✅ `--suite` 目录自动组装 suite（支持 `needs` 依赖）
- ✅ `--fail-fast` 快速失败
- ✅ `--workers N` suite 并发执行
- ✅ 丰富断言（`equals / contains / exists / regex / compare ...`）
- ✅ `extract` 提取变量并在后续 case 复用
- ✅ JSON 报告导出（`--report`）
- ✅ 可选计时（`--timing`）
- ✅ 支持数组路径（如 `body.items[0].id`）

---

## 安装与运行

### 1. 本地运行

```bash
go run ./cmd/zest run <target>
```

`<target>` 可以是：
- 单个 case 文件（`.yaml/.yml`）
- suite 文件（`.yaml/.yml`）
- 目录（配合 `--suite` 可按 suite 调度）

---

## CLI 用法

```bash
zest run <case|suite|dir> [--suite] [--fail-fast] [--workers N] [--timing] [--report <report.json>]
```

参数说明：

- `--suite`  
  当 target 是目录时，自动将目录下用例组装为 suite 运行（支持 `needs`）。
- `--fail-fast`  
  suite 中任一 case 失败后，后续未执行 case 标记为 skipped。
- `--workers N`  
  suite 并发 worker 数，默认 `4`。
- `--timing`  
  启用计时信息（如 case 耗时）。
- `--report <path>`  
  输出 JSON 报告到指定路径。

---

## 快速示例

### Case 示例

````yaml name=examples/cases/get_demo.yaml
id: get_demo
name: get demo
base_url: https://httpbin.org
request:
  protocol: http
  method: GET
  path: /get
validate:
  - equals: ["status_code", 200]
  - exists: ["body.url"]
  - contains: ["body.url", "httpbin.org"]
extract:
  req_url: body.url
````


---
## 项目结构
```
cmd/zest/                  # CLI 入口
internal/app/              # 运行编排（file/dir/suite）
internal/runner/           # 执行核心（调度、并发、依赖）
internal/assertx/          # 断言系统（可扩展）
internal/executor/         # 请求执行层
internal/loader/           # YAML 加载
internal/report/           # 报告输出
internal/templating/       # 变量渲染
internal/finder/           # 文件发现
internal/model/            # 领域模型
internal/zerr/             # 错误码
examples/                  # 示例用例与 suite
```
