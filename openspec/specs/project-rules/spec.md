# project-rules Specification

## Purpose

定义本项目后端服务的开发约束，统一工程结构、代码风格、错误模型、配置日志与测试方式，作为后续所有变更的基础规范。

## Requirements

### Requirement: 分层结构与依赖方向
项目代码 SHALL 遵循 `docs/rules/go服务端开发规范.md` 定义的目录结构与单向依赖方向，业务代码不得耦合后端框架或数据库，接口层不得直接访问数据层。

#### Scenario: 接口层只调用业务层
- **WHEN** 实现接口层逻辑
- **THEN** 接口层只校验请求、调用业务服务、组装响应，不直接访问数据库或缓存

#### Scenario: 业务代码保持框架无关
- **WHEN** 编写业务实体、数据访问接口与业务逻辑
- **THEN** 这些代码不依赖具体后端框架或数据库实现

#### Scenario: 禁止跨层与循环依赖
- **WHEN** 新增包或模块引用
- **THEN** 依赖方向保持单向向下，不出现跨层调用或循环依赖

### Requirement: 代码风格与静态检查
项目代码 SHALL 通过 `gofmt` 格式化与 `golangci-lint` 检查，并遵循命名、函数组织与并发安全约定。

#### Scenario: 格式与静态检查通过
- **WHEN** 执行 `make fmt` 与 `make lint`
- **THEN** 格式化检查与静态检查均无错误

#### Scenario: 阻塞操作支持上下文
- **WHEN** 实现可能阻塞的函数
- **THEN** 第一个参数为 `context.Context` 且命名为 `ctx`，并且不把上下文存入结构体字段

### Requirement: 统一错误模型
业务与服务层错误 SHALL 使用 `internal/platform/error` 中的常用错误类型包装后向上传递，以便接口层转换为对应响应。

#### Scenario: 依赖错误包装
- **WHEN** 数据库或缓存访问失败
- **THEN** 错误被包装为依赖错误或依赖超时错误，真实原因记录在 Cause 中，Message 使用规范约定的固定文案

#### Scenario: 错误种类判断
- **WHEN** 代码需要判断错误类别
- **THEN** 使用 `errors.Is` 或 `errors.As`，不通过比较错误字符串判断

#### Scenario: 禁止静默丢弃错误
- **WHEN** 调用返回错误
- **THEN** 代码处理该错误或包装后向上返回，不使用下划线静默忽略

### Requirement: 依赖库约束
项目 SHALL 使用 `docs/rules/go服务端开发规范.md` 指定的核心依赖，并且不得随意引入新的第三方库。

#### Scenario: 引入新的第三方库
- **WHEN** 实现需要新增未在规范中列出的第三方依赖
- **THEN** 先与项目维护者确认，确认后才可引入

#### Scenario: 使用约定依赖
- **WHEN** 实现数据库、配置、参数校验或缓存访问
- **THEN** 分别使用规范约定的 sqlx、viper、validator 与 go-redis

### Requirement: 配置管理
服务配置 SHALL 与代码分离并按环境区分，启动时一次性加载并校验，缺失关键配置时直接失败退出。

#### Scenario: 按环境加载配置
- **WHEN** 服务启动且环境变量 `ENV` 有值
- **THEN** 按该环境加载对应配置文件

#### Scenario: 环境变量为空
- **WHEN** 服务启动时环境变量 `ENV` 为空
- **THEN** 服务报错并退出

#### Scenario: 缺失关键配置
- **WHEN** 启动时加载的配置缺少必要字段或字段值不合法
- **THEN** 服务校验失败并直接退出

### Requirement: 日志规范
项目日志 SHALL 使用 `log/slog` 输出到 stdout，支持 text 与 json 两种格式，并包含可定位问题的上下文信息。

#### Scenario: 按配置输出日志
- **WHEN** 服务初始化日志
- **THEN** 按配置选择 text 或 json 格式与日志级别，并输出到 stdout

#### Scenario: 记录错误日志
- **WHEN** 记录错误日志
- **THEN** 日志包含错误对象与重要上下文参数，且不输出密码、token 等敏感信息

#### Scenario: 禁止裸打印
- **WHEN** 代码需要输出运行信息
- **THEN** 使用 slog 记录，不使用裸 `fmt.Println`

### Requirement: 单元测试规范
项目 SHALL 为业务逻辑编写相互独立的单元测试，覆盖正常路径、边界与错误路径。

#### Scenario: 业务服务测试
- **WHEN** 编写 service 业务逻辑单元测试
- **THEN** 可使用 Mock 替换数据访问接口，且测试覆盖率不低于 90%

#### Scenario: 数据访问实现测试
- **WHEN** 编写 repo 实现单元测试
- **THEN** 在真实 postgres 与 redis 上运行，不模拟数据库行为，且不开启并行执行

#### Scenario: 测试相互隔离
- **WHEN** 运行多个单元测试
- **THEN** 测试不依赖执行顺序且不共享外部状态
