# http-server Specification

## Purpose

提供 c4auth 的 HTTP 服务能力，包含密钥校验接口、统一错误响应、请求追踪、访问日志、异常恢复与健康检查。

## Requirements

### Requirement: 密钥校验接口
HTTP 服务 SHALL 提供 `GET /api/auth/verification` 接口，从请求头 `Authorization: Bearer <secret_key>` 读取密钥并校验用户状态。

#### Scenario: 校验通过
- **WHEN** 请求方法与路径正确、请求头与密钥格式合法且密钥对应用户可用
- **THEN** 返回 200 与空响应体，不设置 Content-Type

#### Scenario: 只注册 GET 方法
- **WHEN** 服务注册密钥校验接口路由
- **THEN** 只有 GET 方法匹配 `/api/auth/verification`

### Requirement: 验证请求校验
HTTP 服务 SHALL 在调用业务校验前检查 Authorization 请求头与密钥格式，不合法时返回未认证错误。

#### Scenario: 请求头缺失或格式错误
- **WHEN** Authorization 请求头缺失或不是 `Bearer <secret_key>` 格式
- **THEN** 返回 401 与 UnauthorizedError 统一错误响应

#### Scenario: 密钥格式不合法
- **WHEN** 密钥不以 `sk-` 开头或长度不在 50-128 范围内
- **THEN** 返回 401 与 UnauthorizedError 统一错误响应

#### Scenario: 密钥长度边界
- **WHEN** 密钥以 `sk-` 开头且长度恰好为 50 或 128
- **THEN** 通过格式校验并进入业务校验

### Requirement: HTTP 错误响应
HTTP 服务 SHALL 将平台常用错误转换为对应的 HTTP 状态码，并使用统一错误响应结构，不暴露 Cause。

#### Scenario: 未认证错误
- **WHEN** 业务校验返回未认证错误
- **THEN** 返回 401，响应包含 status 为 UnauthorizedError 与对应 message

#### Scenario: 无权限错误
- **WHEN** 业务校验返回无权限错误
- **THEN** 返回 403，响应包含 status 为 ForbiddenError 与对应 message

#### Scenario: 依赖与内部错误
- **WHEN** 业务校验返回依赖错误、依赖超时错误或内部错误
- **THEN** 分别返回 502、504 或 500，响应不包含真实 Cause

### Requirement: 请求追踪
HTTP 服务 SHALL 处理标准 trace-id，并在响应头 `X-Trace-Id` 中返回最终使用的 trace-id。

#### Scenario: 请求携带合法 trace-id
- **WHEN** 请求头 `X-Trace-Id` 为合法的 32 位小写十六进制值
- **THEN** 复用该值作为本次请求的追踪标识

#### Scenario: 缺少或非法 trace-id
- **WHEN** 请求头没有 `X-Trace-Id` 或其值不合法
- **THEN** 生成 16 字节随机值的 32 位小写十六进制 trace-id

#### Scenario: 响应返回 trace-id
- **WHEN** HTTP 请求处理完成
- **THEN** 响应头 `X-Trace-Id` 中包含本次最终使用的 trace-id

### Requirement: 请求日志
HTTP 服务 SHALL 使用 slog 记录请求日志，包含 trace-id、耗时、HTTP 协议版本、method、path 与 status，且不记录敏感请求信息。

#### Scenario: 记录 HTTP 请求日志
- **WHEN** 处理任意 HTTP 请求
- **THEN** 日志包含 trace-id、耗时、HTTP 协议版本、method、path 与 status

#### Scenario: 不打印密钥
- **WHEN** 请求携带 Authorization 头或 secret_key
- **THEN** 请求日志不输出 Authorization 头与 secret_key 原文

### Requirement: 异常恢复
HTTP 服务 SHALL 使用 recovery 中间件捕获请求处理中的 panic，记录清晰原因并返回统一内部错误响应。

#### Scenario: 请求处理发生 panic
- **WHEN** 处理 HTTP 请求过程中发生 panic
- **THEN** 捕获 panic 并记录日志，返回 500 与 InternalError 统一错误响应，服务不崩溃

### Requirement: 健康检查
HTTP 服务 SHALL 提供 `GET /health` 接口。

#### Scenario: 健康检查请求
- **WHEN** 调用 `GET /health`
- **THEN** 返回 200 与响应体 `{"status": "OK"}`

### Requirement: HTTP 服务生命周期
HTTP 服务 SHALL 监听配置中的 HTTP 端口，并提供启动与优雅退出能力。

#### Scenario: 启动 HTTP 服务
- **WHEN** 主程序启动 HTTP 服务
- **THEN** 服务监听配置指定的端口

#### Scenario: 优雅退出
- **WHEN** 主程序触发 HTTP 服务关闭
- **THEN** 服务停止接收新请求并等待处理中的请求完成后退出
