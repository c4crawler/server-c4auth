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
    - api参数检测： validator
- 依赖约束：不允许随意引入第三方库，新增依赖需要审批

#### 2. 编码风格与工程规范

- 代码使用`gofmt`格式化，golangci-lint 进行代码检查
- 业务数据结构与核心业务逻辑，不依赖任何框架
- 在标记编码相关的`task`完成前，一定要执行单元测试
- 若函数参数中有`context.Context`，则必须为第1个参数

#### 3. 目录结构与代码布局

- `api/auth/v1`: grpc的proto与生成代码存放处，目前是v1版本
- `cmd/api-server`: main函数所在地
- `config`: yaml配置文件所在地，base.yaml是基础共用配置，dev.yaml是本地开发环境用的，dev来自环境变量`ENV`的值
- `deploy`: 部署相关的文件，如dockerfile
- `docs`: 文档
    - `sql`: 本项目是使用另一个django项目c4admin做为边车、用于数据库表的设计、同步、迁移等管理，所以本项目不用考虑数据库的管理，直接连接与使用就行了
- `internal`
    - `platform`: 业务无关的通用工具
    - `tansport`: grpc、http服务相关宏观逻辑
- `internal/auth`: auth业务模块
    - `entity`: 业务数据结构，不依赖任何框架
    - `service`: 业务逻辑，不依赖任何框架，只依赖entity中的数据结构
    - `repo`: 数据操作抽象，不依赖任何框架，只依赖entity中的数据结构
    - `util`: 本模块相关的小工具
    - `storage`: 数据操作具体实现，数据库相关的数据结构只在内部定义与使用
    - `handler`: http相关的api实现，api相关数据结构只在内部定义与使用
    - `server`: grpc相关的api实现，api相关数据结构只在内部定义与使用

#### 4. 单元测试与质量门禁

- 使用`testing` + `testify`进行单元测试
- 业务逻辑`service`的单元测试`repo`使用Mock，覆盖率要达到100%
- `storage`的单元测试，不能Mock，要在真实的库上跑
    - 像django的单元测试那样，postgres库若是xxx、则在test_xxx上跑测试，用事务创建表、跑测试
    - 串行跑`storage`相关的单元测试

## Risks / Trade-offs

（无）
