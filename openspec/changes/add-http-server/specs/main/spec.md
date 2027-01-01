# Spec Delta

## MODIFIED Requirements

### Requirement: 环境配置加载
程序启动 SHALL 使用 viper 按环境变量 `ENV` 加载对应环境配置文件，配置包含日志、gRPC、HTTP、PostgreSQL 与 Redis 五部分。

#### Scenario: 按环境加载配置
- **WHEN** 程序启动且 `ENV` 指定了有效环境
- **THEN** 加载 `configs/` 中该环境对应的配置文件，并得到日志、gRPC、HTTP、PostgreSQL、Redis 配置

#### Scenario: 环境变量缺失
- **WHEN** 程序启动时环境变量 `ENV` 为空
- **THEN** 程序报错并退出

#### Scenario: 配置校验失败
- **WHEN** 配置文件缺失或关键配置不合法
- **THEN** 程序加载配置失败并退出

### Requirement: 依赖装配
程序 SHALL 按数据库与缓存连接、数据访问实现、业务服务、接口实现的顺序手工组装依赖并启动 gRPC 与 HTTP 服务，任一服务启动失败时退出。

#### Scenario: 组装服务依赖
- **WHEN** 程序完成配置与日志初始化
- **THEN** 依次创建 PostgreSQL 与 Redis 连接、数据访问实现、业务服务、gRPC 接口与 gRPC 服务、HTTP 接口与 HTTP 服务，并将其注入所需的上层组件

#### Scenario: 替代手工装配框架
- **WHEN** 实现首个版本的依赖装配
- **THEN** 采用简单直接的手工装配，不引入依赖注入框架

### Requirement: 服务启动与优雅退出
程序 SHALL 同时启动 gRPC 与 HTTP 服务并监听 `SIGINT` 与 `SIGTERM` 信号，在收到信号后优雅退出并释放依赖资源。

#### Scenario: 收到退出信号
- **WHEN** 程序运行中收到 `SIGINT` 或 `SIGTERM`
- **THEN** 程序触发 gRPC 服务与 HTTP 服务优雅关闭，等待处理完成后关闭数据库与缓存连接并退出

#### Scenario: 服务运行失败
- **WHEN** 依赖连接、gRPC 服务或 HTTP 服务启动失败
- **THEN** 程序记录错误并退出
