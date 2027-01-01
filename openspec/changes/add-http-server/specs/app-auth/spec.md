# Spec Delta

## MODIFIED Requirements

### Requirement: 密钥缓存数据访问接口
密钥缓存数据访问接口 SHALL 提供查询密钥对应用户信息与写入用户信息及权限缓存的能力。

#### Scenario: 读取密钥缓存
- **WHEN** 调用读取密钥缓存
- **THEN** 返回密钥对应的用户标识与是否可用状态，不返回权限集合

#### Scenario: 写入密钥缓存
- **WHEN** 调用写入用户信息与权限缓存
- **THEN** 保存该密钥对应的用户信息与权限集合，并返回写入结果

## ADDED Requirements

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
