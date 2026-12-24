# Design

## Context

本项目尚未正式开始开发，仅有一些空的目录与基础文件、用于解释代码布局，这是本项目的第一个change，只用于明确项目工程规则

## Goals / Non-Goals

**Goals:**

- 明确：技术栈与依赖边界 
- 明确：编码风格与工程规范
- 明确：目录结构与代码布局
- 明确：单元测试与质量门禁

**Non-Goals:**

- 本次change不要写具体的代码

## Decisions

### Decision: 明确项目工程规则

#### 1. 技术栈与依赖边界

- 开发语言：golang
- 重要依赖库
    - Web框架：gin
    - 数据库工具库：sqlx
    - 配置加载：viper
    - api参数检测： go-playground/validator/v10
    - 日志：
- 依赖约束：不允许随意引入第三方库，新增依赖需要询问使用者

#### 2. 编码风格与工程规范

- 核心原则：业务数据结构、业务逻辑不依赖http/grpc框架或具体数据库；框架/数据库通过业务数据结构与业务逻辑对接，数据结构的转换逻辑放在框架/数据库相关代码中
- 代码使用`gofmt`格式化，golangci-lint 进行代码检查
- 日志使用`log/slog`库，可选`text`或`json`2种格式stdout输出；在dev.yaml中，使用`text`格式
- 业务数据结构与核心业务逻辑，不依赖任何框架
- 若函数参数中有`context.Context`，则必须为第1个参数
- 错误处理：通过自定义error对象的方式组织项目相关异常

#### 3. 目录结构与代码布局

- `api/auth/v1`: grpc的proto与生成代码存放处，目前是v1版本
- `cmd/api-server`: main函数所在地
- `config`: yaml配置文件所在地，base.yaml是基础共用配置，dev.yaml是本地开发环境用的，dev来自环境变量`ENV`的值
- `deploy`: 部署相关的文件，如dockerfile
- `docs`: 文档
    - `sql`: 本项目是使用另一个django项目c4admin做为边车、用于数据库表的设计、同步、迁移等管理，所以本项目不用考虑数据库的管理，直接连接与使用就行了
- `internal/platform`: 业务无关的通用工具
    - `error`: 通用异常，与服务框架无关
- `internal/transport`:grpc、http服务相关宏观逻辑
- `internal/auth`: auth业务模块
    - `entity`: 业务数据结构，不依赖服务框架或具体数据库
    - `repo`: 数据操作抽象，不依赖服务框架或具体数据库，只依赖entity中的数据结构
    - `service`: 业务逻辑，不依赖服务框架或具体数据库，只依赖entity与repo
    - `util`: 本模块相关的小工具
    - `storage/postgres`: 数据操作具体实现，数据库相关的数据结构只在内部定义与使用；`sqlx`相关逻辑在这里
    - `handler|server`: http|grpc相关的api实现，api相关数据结构只在内部定义与使用，调用service（数据结构要进行转换），不能直接使用repo
    - `server/v1`: 对应`api/auth/v1`中的proto，grpc会按版本分子目录开发与维护

#### 4. 单元测试与质量门禁

- 使用`testing` + `testify`进行单元测试
- 在标记编码相关的`task`完成前，一定要执行单元测试
- 业务逻辑`service`的单元测试`repo`使用Mock，覆盖率要达到90%以上；若有不可达分支，要询问使用者
- `storage`的单元测试，不能Mock，要在真实的库上跑
    - 像django的单元测试那样，postgres库若是xxx、则在test_xxx上跑测试，用事务创建表、跑测试
    - dev.yaml的数据库就是用来单元测试的，在单元测试逻辑开始前创建test_xxx库、若存在旧的则删除、跑完测试后无论成功或失败都删除
    - 串行跑`storage`相关的单元测试

## Risks / Trade-offs

* storage 测试依赖真实 postgres，CI 环境配置有成本
