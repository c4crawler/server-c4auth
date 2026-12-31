# Design

## Context

- 本项目尚未正式开始开发，仅有一些基础规范与设计文件
- c4admin项目（基于django，边车使用）负责本项目的数据表的各种维护
- 本项目是众多后端服务的鉴权中心，为它们提供 grpc 接口：判定用户是否有权限、查询用户信息

## Goals / Non-Goals

**Goals:**

- 明确项目开发规范
- 明确auth应用的entity、repo、service
- 明确auth应用的repo_impl具体实现
- 实现grpc的has_perms接口
- 实现grpc的get_user_info接口
- 组织grpc服务
- 组织main函数

**Non-Goals:**

- 不用写部署相关文档或配置
- 不用写接口文档
- 不用考虑数据表的管理与迁移（c4admin负责）

## Decisions

### Decision: 明确项目开发规范

- `docs/rules/go服务端开发规范.md`是核心规范文档，必须遵循
- 开发语言：golang
- 重要依赖库
  - sql数据库工具库：sqlx
  - 配置加载：viper
  - api参数检测： go-playground/validator/v10
  - redis: go-redis
- 依赖约束：不允许随意引入第三方库，新增依赖需与项目维护者确认

### Decision: 明确auth应用的entity、repo、service

#### entity

##### 1. User

- id
- uid(string)
- secret_key
- username
- password
- first_name
- last_name
- email
- is_superuser
- is_staff
- is_active
- date_joined
- last_login

#### repo

##### 1. UserRepo

- GetByID(userID) -> user, err
- GetBySecretKey(secretKey) -> user, err
- GetAllPermissions(user) -> perms, err

##### 2. SecretKeyCacheRepo

- GetUserInfo(secretKey) -> userID, isActive, err
- SetUserInfoAndPerms(secretKey, userID, isActive, perms) -> err

#### service

- service函数中出现错误，要包装为`internal/platform/error`中的错误，以便接口层转换向调用方传递

##### 1. UserService

- GetByID(userID) -> user, err
  - 通过`UserRepo.GetByID` 得到 user

##### 2. AuthService

- HasPerms(secretKey, perms) -> hasPerms, reason, userID, err
  - 入参 `perms` 为权限列表（形如 `c4auth.add_user` 的字符串列表）；出参 `hasPerms` 表示用户是否拥有列表中的全部权限
  - 通过`UserRepo.GetBySecretKey`得到user，若找不到user、则返回`false, "USER_NOT_FOUND", nil, nil`
  - 若`User.isActive`为false, `SecretKeyCacheRepo.SetUserInfoAndPerms(secretKey, userID, false, [])`更新缓存，返回`false, "USER_DISABLED", userID, nil`
  - 若`User.isActive`为true，通过`UserRepo.GetAllPermissions`得到所有的权限，`SecretKeyCacheRepo.SetUserInfoAndPerms(secretKey, userID, true, perms)`更新缓存
  - 判断请求perms列表中的每一项是否都在用户所有的权限集合内；有1个不在，则返回`false, "PERMISSION_DENIED", userID, nil`；全部满足则返回`true, nil, userID, nil`

### Decision: 明确auth应用的repo_impl具体实现

- 本项目使用django作为边车管理postgresql，权限模块全部来源于django、所以也有content_type、permission、group之类的表
- sql表的ddl在`/docs/sql/c4auth-ddl.sql`
- `SecretKeyCacheRepo`的具体实现参考`/docs/rules/secret-key缓存说明.md`
- sqlx、go-redis 相关操作逻辑只出现在`auth/repo/impl`目录内
- 数据库操作异常要区分并包装为`DependencyError`或`DependencyTimeoutError`

#### 1. UserRepo

- GetByID(userID) -> user, err
- GetBySecretKey(secretKey) -> user, err
- GetAllPermissions(user) -> perms, err （与django的流程一致）
    - 若`user.is_superuser`，则获取权限表所有权限，组织成`content_type__app_label.permission__codename`形式，返回；若否则向下
    - 获取用户直接权限，组织成`content_type__app_label.permission__codename`形式
    - 获取用户组权限，组织成`content_type__app_label.permission__codename`形式
    - 将前2个结果，组成一个集合

#### 2. SecretKeyCacheRepo

- GetUserInfo(secretKey) -> userID, isActive, err
- SetUserInfoAndPerms(secretKey, userID, isActive, perms) -> err
  - 注意isActive在保存时，要转为string 1或0
  - 保存perms新集合前，要先删除旧的
  - 使用pipeline

### Decision: 实现grpc的has_perms接口

- 通过`proto/auth/auth.proto`生成相关代码，生成代码同样放在`proto/auth/`
- 实现 `Auth.has_perms`
  - 调用 `AuthService.HasPerms` 

### Decision: 实现grpc的get_user_info接口

- 按proto实现 `Auth.get_user_info`
- 行为：调用 `UserService.GetByID(id)` → 组装 `UserInfo` 返回；用户不存在返回`NotFoundError`


### Decision: 组织grpc服务

- slog日志（trace-id/耗时）、recovery
- 错误转换遵循项目开发规范
- 添加google官方的grpc_health_check_server


### Decision: 组织main函数

- `cmd/c4auth/main.go`：
    1. 加载配置：viper 读取配置文件（根据`ENV` 环境变量，若值为空则报错退出）
    2. 初始化 slog（按配置 format/level，输出 stdout）
    3. 组装依赖：postgres/redis 连接 → repo → service → handler/server
    4. 启动 grpc 服务，监听 SIGINT/SIGTERM 优雅退出
- 组装逻辑保持简单直接（手工 wire，首个版本不引入依赖注入框架）

## Risks / Trade-offs

- repo_impl 测试依赖真实 postgres、redis，CI 环境配置有成本
- HasPerms每次都会查sql库、较重，为的是perms是最全最新的、并更新到缓存
  - 其它后端会优先自己在缓存中查（缓解本接口压力），只有在缓存中没有权限时、才会调这个grpc接口
