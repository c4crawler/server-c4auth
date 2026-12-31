# grpc-server Specification

## Purpose

定义 c4auth 对外提供的 gRPC 鉴权服务行为，包括权限判定、用户信息查询、请求链路追踪、异常转换与健康检查能力。

## Requirements

### Requirement: 协议代码生成
gRPC 服务 SHALL 依据 `proto/auth/auth.proto` 生成协议代码，生成代码存放于 `proto/auth/` 目录。

#### Scenario: 生成协议代码
- **WHEN** 修改或使用 `proto/auth/auth.proto`
- **THEN** 对应的生成代码位于 `proto/auth/` 目录并与协议定义一致

### Requirement: 权限判定接口
gRPC 服务 SHALL 实现 `Auth.has_perms` 接口，将请求中的密钥与权限列表交给鉴权服务判定并返回结果。

#### Scenario: 判定成功返回
- **WHEN** 调用 `Auth.has_perms` 且鉴权服务正常返回
- **THEN** 响应包含是否拥有全部权限、原因与用户标识

#### Scenario: 鉴权服务报错
- **WHEN** 调用 `Auth.has_perms` 且鉴权服务返回错误
- **THEN** 将平台错误转换为对应的 gRPC 状态码返回

### Requirement: 用户信息查询接口
gRPC 服务 SHALL 实现 `Auth.get_user_info` 接口，按用户标识查询用户并组装用户信息返回。

#### Scenario: 查询存在的用户
- **WHEN** 调用 `Auth.get_user_info` 且用户存在
- **THEN** 返回包含 id、uid、username、姓名、邮箱、角色与状态标记、加入时间与最后登录时间的用户信息

#### Scenario: 查询不存在的用户
- **WHEN** 调用 `Auth.get_user_info` 且用户不存在
- **THEN** 返回未找到错误，并转换为 gRPC 的 NOT_FOUND 状态码

### Requirement: 请求追踪
gRPC 服务 SHALL 为每个请求处理标准 trace-id，并在响应 metadata 中返回最终使用的 trace-id。

#### Scenario: 请求携带合法 trace-id
- **WHEN** 请求 metadata 中存在合法的 32 位小写十六进制 trace-id
- **THEN** 复用该 trace-id 作为本次请求的追踪标识

#### Scenario: 缺少或非法 trace-id
- **WHEN** 请求 metadata 中没有 trace-id 或其值不合法
- **THEN** 生成 16 字节随机值的 32 位小写十六进制 trace-id

#### Scenario: 响应返回 trace-id
- **WHEN** 请求处理完成
- **THEN** 响应 metadata 中包含本次最终使用的 trace-id

### Requirement: 服务拦截器
gRPC 服务 SHALL 装配日志与异常恢复拦截器，记录请求耗时与上下文并在发生 panic 时返回内部错误。

#### Scenario: 记录请求日志
- **WHEN** 处理 gRPC 请求
- **THEN** 使用 slog 记录包含 trace-id 与耗时的请求日志

#### Scenario: 处理 panic
- **WHEN** 请求处理过程中发生 panic
- **THEN** 拦截器恢复 panic，记录清晰原因，不使进程崩溃

### Requirement: 异常转换
gRPC 服务 SHALL 按开发规范将平台常用错误转换为对应的 gRPC 状态码，内部错误的响应消息不泄露真实原因。

#### Scenario: 常用错误转换
- **WHEN** 业务处理返回平台常用错误
- **THEN** 按规范映射为对应的 gRPC 状态码，如未找到对应 NOT_FOUND、无权限对应 PERMISSION_DENIED、参数校验失败对应 INVALID_ARGUMENT

#### Scenario: 依赖错误转换
- **WHEN** 业务处理返回依赖错误或依赖超时错误
- **THEN** 分别映射为 UNAVAILABLE 或 DEADLINE_EXCEEDED，响应文案使用规范固定文案

### Requirement: 健康检查
gRPC 服务 SHALL 注册 Google 官方 gRPC 健康检查服务。

#### Scenario: 健康检查请求
- **WHEN** 调用方对服务发起健康检查
- **THEN** 健康检查服务返回当前服务状态

### Requirement: 服务组织与启动
gRPC 服务 SHALL 提供创建、启动与优雅退出能力，监听配置中的端口。

#### Scenario: 启动 gRPC 服务
- **WHEN** 主程序启动 gRPC 服务
- **THEN** 服务监听配置指定的端口并注册鉴权与健康检查服务

#### Scenario: 优雅退出
- **WHEN** 收到退出信号
- **THEN** 服务停止接收新请求并完成存量请求后退出
