# 发版管控平台（ReleaseGate）

一个面向软件团队的发版门禁系统。它用明确的状态机、可配置的策略门禁、结构化的证据与审批记录以及完整的审计日志，让每一次生产发布都处于受控、可追溯的状态。

## 功能特性

- 发布生命周期：草稿 → 评审中 → 已批准 → 部署中 → 已发布 → 已验证，支持拒绝、取消与回滚。
- 策略门禁：必需证据、审批人数、发布窗口、检查清单四类规则，按门禁阶段评估。
- 证据管理：按内容哈希去重，重复上传幂等返回。
- 审批管理：同一评审人对同一发布只能给出一次结论，满足人数后自动批准。
- 检查清单：部署前逐项确认，防止遗漏上线检查。
- 审计回溯：所有状态变更与关键操作均写入审计事件。
- 存储：默认 SQLite（纯 Go 驱动），也支持内存存储用于测试。

## 架构概览

依赖方向向内，`httpapi -> service -> (domain, policy, store, clock)`。

```
cmd/releasegate      程序入口与生命周期装配
internal/config      环境变量配置与校验
internal/domain      实体、状态机、领域错误
internal/policy      策略引擎（四类门禁规则）
internal/service     用例编排与审计
internal/store       SQLite / 内存存储与迁移
internal/httpapi     HTTP 路由、校验与错误映射
internal/clock       可注入时钟
```

## 快速开始

环境要求：Go 1.27 或更高版本。

```powershell
go build ./...
go run ./cmd/releasegate
```

服务默认监听 `:8080`。健康检查与就绪检查：

```powershell
Invoke-RestMethod http://localhost:8080/healthz
Invoke-RestMethod http://localhost:8080/readyz
```

## 配置

通过环境变量配置，缺失时回退到安全默认值。参考 [.env.example](.env.example)：

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `RELEASEGATE_ADDR` | `:8080` | HTTP 监听地址 |
| `RELEASEGATE_STORE` | `sqlite` | 存储后端：`sqlite` 或 `memory` |
| `RELEASEGATE_DB_PATH` | `releasegate.db` | SQLite 数据库文件路径 |
| `RELEASEGATE_LOG_LEVEL` | `info` | 日志级别：`debug` / `info` / `warn` / `error` |
| `RELEASEGATE_SHUTDOWN_TIMEOUT` | `10s` | 优雅关停超时 |

## 领域概念

### 发布状态机

```
Draft -> InReview -> Approved -> Deploying -> Deployed -> Verified
            |            |            |             |
            v            v            v             v
        Rejected     Cancelled    RolledBack    RolledBack
```

回滚后的发布会回到草稿，可整改后重新走流程。

### 策略门禁

- `required_evidence`：要求发布收集指定类别的证据（测试报告、回滚预案、安全扫描、变更工单、发布说明）。
- `approval_quorum`：要求达到最小批准人数。
- `deploy_window`：强制部署必须处于发布窗口内。
- `checklist`：要求完成指定检查清单项。

评审门禁（必需证据、审批人数、检查清单）在批准时评估；部署门禁（发布窗口）在开始部署时评估。

## API 一览

所有响应为 JSON，错误统一为 `{ "error": { "code": "...", "message": "..." } }`，消息使用中文。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/api/v1/releases` | 创建发布 |
| GET | `/api/v1/releases` | 列表（`status`、`project` 过滤） |
| GET | `/api/v1/releases/{id}` | 详情 |
| POST | `/api/v1/releases/{id}/submit` | 提交评审 |
| POST | `/api/v1/releases/{id}/cancel` | 取消 |
| POST | `/api/v1/releases/{id}/evidences` | 上传证据 |
| GET | `/api/v1/releases/{id}/evidences` | 证据列表 |
| POST | `/api/v1/releases/{id}/approvals` | 提交审批 |
| GET | `/api/v1/releases/{id}/approvals` | 审批列表 |
| POST | `/api/v1/releases/{id}/checklist` | 完成检查项 |
| GET | `/api/v1/releases/{id}/checklist` | 检查项列表 |
| POST | `/api/v1/releases/{id}/evaluate` | 策略评估 |
| POST | `/api/v1/releases/{id}/deploy` | 开始部署 |
| POST | `/api/v1/releases/{id}/deploy-complete` | 部署完成 |
| POST | `/api/v1/releases/{id}/verify` | 验证通过 |
| POST | `/api/v1/releases/{id}/rollback` | 回滚 |
| POST | `/api/v1/policies` | 创建/更新策略 |
| GET | `/api/v1/policies` | 策略列表 |
| GET | `/api/v1/releases/{id}/audit` | 审计事件 |

## 工作流示例

以下示例演示「创建 → 配置策略 → 收集证据 → 审批 → 部署 → 验证」的完整流程。

```powershell
$base = "http://localhost:8080/api/v1"

# 1. 配置策略
Invoke-RestMethod -Method Post "$base/policies" -ContentType "application/json" -Body '{"name":"需要测试报告","kind":"required_evidence","required_kinds":["test_report"],"enabled":true}'
Invoke-RestMethod -Method Post "$base/policies" -ContentType "application/json" -Body '{"name":"双人审批","kind":"approval_quorum","required_approvers":2,"enabled":true}'
Invoke-RestMethod -Method Post "$base/policies" -ContentType "application/json" -Body '{"name":"上线检查","kind":"checklist","checklist_items":["监控就绪"],"enabled":true}'
Invoke-RestMethod -Method Post "$base/policies" -ContentType "application/json" -Body '{"name":"发布窗口","kind":"deploy_window","enabled":true}'

# 2. 创建发布并提交评审
$release = Invoke-RestMethod -Method Post "$base/releases" -ContentType "application/json" -Body '{"name":"支付服务","version":"2.1.0","project":"pay","owner":"张三","window_start":"2026-01-15T09:00:00Z","window_end":"2026-01-15T11:00:00Z"}'
Invoke-RestMethod -Method Post "$base/releases/$($release.id)/submit"

# 3. 上传证据并完成检查项
Invoke-RestMethod -Method Post "$base/releases/$($release.id)/evidences" -ContentType "application/json" -Body '{"kind":"test_report","description":"回归通过","content":"全部通过","uploaded_by":"张三"}'
Invoke-RestMethod -Method Post "$base/releases/$($release.id)/checklist" -ContentType "application/json" -Body '{"item":"监控就绪","by":"张三"}'

# 4. 审批（需两人批准）
Invoke-RestMethod -Method Post "$base/releases/$($release.id)/approvals" -ContentType "application/json" -Body '{"reviewer":"张三","decision":"approved"}'
Invoke-RestMethod -Method Post "$base/releases/$($release.id)/approvals" -ContentType "application/json" -Body '{"reviewer":"李四","decision":"approved"}'

# 5. 部署并验证
Invoke-RestMethod -Method Post "$base/releases/$($release.id)/deploy"
Invoke-RestMethod -Method Post "$base/releases/$($release.id)/deploy-complete"
Invoke-RestMethod -Method Post "$base/releases/$($release.id)/verify"
```

## 测试

```powershell
go test ./... -count=1
go vet ./...
go build ./...
```

测试使用固定时钟与内存/临时 SQLite 存储，确定且彼此隔离。

## Docker 运行

```powershell
docker build -t releasegate .
docker run --rm -p 8080:8080 releasegate
```

镜像支持多架构构建（`amd64` 与 `arm64`），可配合 `docker buildx` 使用。

## 设计文档

完整的领域建模、工作流、状态机与持久化设计见 [docs/project-design.md](docs/project-design.md)。
