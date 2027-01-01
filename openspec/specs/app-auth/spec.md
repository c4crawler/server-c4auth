# app-auth Specification

## Purpose

定义 auth 业务模块的用户实体、数据访问接口契约与业务服务行为，为鉴权判定与用户信息查询提供稳定的业务语义。

## Requirements

### Requirement: 用户实体字段
用户实体 SHALL 包含用户标识、凭证、基本资料与状态字段，供业务层与数据访问层使用。

#### Scenario: 用户实体包含完整字段
- **WHEN** 业务层持有用户实体
- **THEN** 实体包含 id、uid、secret_key、username、password、first_name、last_name、email、is_superuser、is_staff、is_active、date_joined、last_login

### Requirement: 用户数据访问接口
用户数据访问接口 SHALL 提供按用户标识查询、按密钥查询以及查询用户全部权限的能力。

#### Scenario: 按用户标识查询用户
- **WHEN** 调用按用户标识查询
- **THEN** 返回对应用户，找不到时返回可识别的未找到错误

#### Scenario: 按密钥查询用户
- **WHEN** 调用按密钥查询
- **THEN** 返回拥有该密钥的用户，找不到时返回可识别的未找到错误

#### Scenario: 查询用户全部权限
- **WHEN** 调用查询用户全部权限
- **THEN** 返回该用户拥有权限的集合，每项权限格式为 `app_label.codename`

### Requirement: 密钥缓存数据访问接口
密钥缓存数据访问接口 SHALL 提供查询密钥对应用户信息与写入用户信息及权限缓存的能力。

#### Scenario: 读取密钥缓存
- **WHEN** 调用读取密钥缓存
- **THEN** 返回密钥对应的用户标识与是否可用状态，不返回权限集合

#### Scenario: 写入密钥缓存
- **WHEN** 调用写入用户信息与权限缓存
- **THEN** 保存该密钥对应的用户信息与权限集合，并返回写入结果

### Requirement: 按用户标识查询用户服务
用户服务 SHALL 通过用户数据访问接口按用户标识返回用户信息。

#### Scenario: 查询存在的用户
- **WHEN** 用户服务按用户标识查询且该用户存在
- **THEN** 返回对应的用户实体

#### Scenario: 查询不存在的用户
- **WHEN** 用户服务按用户标识查询且该用户不存在
- **THEN** 返回包装后的未找到错误

### Requirement: 权限判定输入与输出
鉴权服务 SHALL 接收密钥与权限列表，返回是否全部拥有权限、判定原因、用户标识与错误。

#### Scenario: 权限列表格式
- **WHEN** 调用权限判定
- **THEN** 权限列表每项为形如 `c4auth.add_user` 的权限字符串

#### Scenario: 全部权限满足
- **WHEN** 请求中的每一项权限都在用户权限集合内
- **THEN** 返回拥有全部权限，原因为空，用户标识为当前用户

### Requirement: 找不到用户的权限判定
鉴权服务 SHALL 在密钥对应的用户不存在时返回未找到用户的结果。

#### Scenario: 用户不存在
- **WHEN** 按密钥查询不到用户
- **THEN** 返回无权、原因为 `USER_NOT_FOUND`、用户标识为空、错误为空

### Requirement: 禁用用户的权限判定
鉴权服务 SHALL 在用户已禁用时返回禁用结果，并将禁用状态写入缓存。

#### Scenario: 用户已禁用
- **WHEN** 按密钥查到的用户其可用状态为否
- **THEN** 缓存更新为禁用且权限为空，返回无权、原因为 `USER_DISABLED`、用户标识为该用户、错误为空

### Requirement: 可用用户的权限判定
鉴权服务 SHALL 对可用用户查询其全部权限并刷新缓存，再判断请求权限是否全部满足。

#### Scenario: 可用用户权限全部满足
- **WHEN** 用户可用且请求的每项权限都在用户权限集合内
- **THEN** 缓存更新为可用及最新权限集合，返回有权、原因为空、用户标识为该用户、错误为空

#### Scenario: 可用用户缺少权限
- **WHEN** 用户可用且请求权限中至少有 1 项不在用户权限集合内
- **THEN** 缓存更新为可用及最新权限集合，返回无权、原因为 `PERMISSION_DENIED`、用户标识为该用户、错误为空

#### Scenario: 查询用户权限失败
- **WHEN** 可用用户查询全部权限时依赖失败
- **THEN** 返回包装后的依赖错误或依赖超时错误

### Requirement: 业务服务错误包装
业务服务 SHALL 将内部出现的错误包装为 `internal/platform/error` 中的错误类型后返回，便于接口层统一转换。

#### Scenario: 服务层错误向上传递
- **WHEN** 业务服务发生错误
- **THEN** 返回平台常用错误类型，不直接透传依赖库原始错误

### Requirement: 密钥校验业务服务
鉴权服务 SHALL 根据密钥从缓存读取用户信息并校验用户状态，返回校验错误。

#### Scenario: 密钥有效
- **WHEN** 按密钥读取缓存命中且用户可用状态为是
- **THEN** 校验通过，返回空错误

#### Scenario: 缓存未命中
- **WHEN** 按密钥读取缓存返回未找到错误
- **THEN** 返回未认证错误 UnauthorizedError

#### Scenario: 用户已禁用
- **WHEN** 按密钥读取缓存命中且用户可用状态为否
- **THEN** 返回无权限错误 ForbiddenError

#### Scenario: 依赖异常
- **WHEN** 读取缓存的依赖访问失败或超时
- **THEN** 返回包装后的依赖错误或依赖超时错误，不转为未认证错误
