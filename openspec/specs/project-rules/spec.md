# project-rules Specification

## Purpose

定义本项目的工程规则，包括技术栈与依赖边界、编码规范、目录结构分层约束以及单元测试与质量门禁，作为后续所有 change 开发行为的约束标准。

## Requirements

### Requirement: 技术栈与依赖边界

本项目 SHALL 使用 golang 开发。Web 框架 SHALL 为 gin，数据库访问 SHALL 使用 sqlx，配置加载 SHALL 使用 viper，API 参数校验 SHALL 使用 go-playground/validator/v10。项目 MUST NOT 随意引入第三方库；任何新增依赖 MUST 先与项目维护者确认后方可引入。

#### Scenario: 使用已批准的核心依赖

- **WHEN** 开发功能需要使用 Web 框架、数据库访问、配置加载或参数校验能力
- **THEN** 代码 SHALL 分别使用 gin、sqlx、viper、go-playground/validator/v10，不引入其他同类库

#### Scenario: 引入未确认的新依赖

- **WHEN** 开发者希望引入一个新的第三方库
- **THEN** 该依赖 MUST 先与项目维护者确认，未确认前 MUST NOT 写入 go.mod

### Requirement: 业务核心与服务框架及数据库解耦

业务数据结构（entity）、业务逻辑（service）、数据操作抽象（repo）MUST NOT 依赖 http/grpc 框架或具体数据库。框架与数据库相关代码 SHALL 仅通过 entity 中的数据结构与业务核心对接，数据结构转换逻辑 MUST 放在框架/数据库相关代码中。

#### Scenario: service 层保持框架无关

- **WHEN** 在 service 层实现业务逻辑
- **THEN** 该代码 MUST NOT import gin、grpc、sqlx 或任何 postgres 驱动包，只依赖 entity 与 repo

#### Scenario: handler 层负责结构转换

- **WHEN** handler/server 层调用 service 并返回 api 响应
- **THEN** entity 数据结构转换为 api 数据结构的逻辑 MUST 位于 handler/server 层内部，api 相关数据结构 MUST NOT 泄漏到 entity/service/repo 中

### Requirement: 代码格式与静态检查

所有代码 SHALL 通过 `gofmt` 格式化，并通过 `golangci-lint` 检查后方可提交。

#### Scenario: 提交代码前执行检查

- **WHEN** 开发者完成一段代码修改并准备提交
- **THEN** 代码 MUST 先通过 `gofmt` 格式化和 `golangci-lint` 检查，未通过时 MUST NOT 标记相关 task 完成

### Requirement: context 参数约定

任何函数参数中若包含 `context.Context`，其 MUST 为第一个参数。

#### Scenario: 定义带 context 的函数

- **WHEN** 定义一个需要 `context.Context` 的函数
- **THEN** `context.Context` MUST 作为该函数的第一个参数

### Requirement: 错误处理约定

项目相关异常 SHALL 通过自定义 error 对象组织，通用异常 SHALL 定义在 `internal/platform/error` 中且与服务框架无关。

#### Scenario: 定义项目异常

- **WHEN** 需要定义一个项目相关的异常
- **THEN** 代码 SHALL 定义/使用自定义 error 对象，通用异常 SHALL 放在 `internal/platform/error`，业务异常 SHALL 在其模块内定义且可被业务层识别

### Requirement: 日志规范

日志 SHALL 使用标准库 `log/slog`，以 `text` 或 `json` 格式输出到 stdout；本地开发环境（dev.yaml）SHALL 使用 `text` 格式。

#### Scenario: 本地开发环境日志格式

- **WHEN** 服务以 `ENV=dev` 启动
- **THEN** 日志 SHALL 以 `text` 格式输出到 stdout

### Requirement: 目录结构与分层约束

代码 SHALL 按既有目录布局存放：`api/auth/v1` 存放 proto 及生成代码；`cmd/api-server` 为入口；`internal/auth` 下按 entity/repo/service/util/storage/handler/server 分层；grpc 实现按版本分子目录（如 `server/v1`）。handler/server 层 MUST 只调用 service，MUST NOT 直接使用 repo；数据库相关代码 MUST 只出现在 `storage/postgres` 中。

#### Scenario: handler 不绕过 service 访问数据

- **WHEN** 在 handler 或 server 层实现一个 API
- **THEN** 该代码 MUST 通过 service 层完成业务操作，MUST NOT import repo 或 storage 包

#### Scenario: 新增 grpc 版本实现

- **WHEN** 新增一个 grpc api 版本（如 v2）
- **THEN** proto SHALL 放入 `api/auth/v2`，实现 SHALL 放入 `internal/auth/server/v2`，不与现有版本混放

### Requirement: service 层单元测试与覆盖率

service 层单元测试 SHALL 使用 `testing` + `testify`，repo SHALL 使用 Mock，行覆盖率 MUST 达到 90% 以上；若存在不可达分支导致覆盖率无法达标，开发者 MUST 询问项目维护者处理方式。

#### Scenario: service 测试达标

- **WHEN** 完成一个 service 的单元测试并统计覆盖率
- **THEN** 覆盖率 MUST 不低于 90%，repo 依赖 MUST 以 Mock 替代真实数据库

#### Scenario: 存在不可达分支

- **WHEN** 覆盖率因不可达分支无法达到 90%
- **THEN** 开发者 MUST 询问项目维护者，由其决定豁免或调整代码

### Requirement: storage 层单元测试基于真实数据库

storage 层单元测试 MUST NOT 使用 Mock，SHALL 在真实 postgres 上运行。测试 SHALL 串行执行：整个测试会话开始时在 dev.yaml 所配数据库实例上创建 test_ 前缀的测试库（已存在同名旧库时先删除），会话结束后无论成功与否都删除该测试库；每个测试用事务创建表并回滚。

#### Scenario: 运行 storage 测试

- **WHEN** 执行 storage 层的单元测试
- **THEN** 测试 SHALL 串行运行，连接真实 postgres 的测试库，不 Mock 数据库行为

#### Scenario: 测试会话的测试库生命周期

- **WHEN** 一个 storage 测试会话开始
- **THEN** 系统 SHALL 创建 test_ 前缀测试库（存在旧库则先删除），并在会话结束后无论成功与否都删除该库

### Requirement: 编码任务完成前执行测试

标记任何编码相关的 task 完成前，开发者 MUST 执行相关单元测试且全部通过。

#### Scenario: 标记编码 task 完成

- **WHEN** 开发者准备将一个编码相关的 task 标记为完成
- **THEN** 相关单元测试 MUST 已执行且全部通过，未通过时 MUST NOT 标记完成
