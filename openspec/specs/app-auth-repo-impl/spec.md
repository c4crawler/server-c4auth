# app-auth-repo-impl Specification

## Purpose

定义 auth 模块数据访问接口的具体实现行为，覆盖基于 Django 数据表的权限查询与基于 Redis 的密钥缓存读写，并约定依赖异常的传递方式。

## Requirements

### Requirement: 数据访问实现边界
sqlx 与 go-redis 相关操作逻辑 SHALL 只出现在 `internal/auth/repo/impl` 目录内，数据表结构以 `docs/sql/c4auth-ddl.sql` 为准。

#### Scenario: 访问数据库与缓存
- **WHEN** 实现或修改数据访问逻辑
- **THEN** sqlx 与 go-redis 调用位于 `internal/auth/repo/impl`，其他层只依赖数据访问接口

### Requirement: 按标识与密钥查询用户
用户数据访问实现 SHALL 从用户表读取用户字段，支持按 id 与按 secret_key 查询。

#### Scenario: 按 id 查询用户
- **WHEN** 按用户 id 查询
- **THEN** 返回用户表中对应记录转换成的用户实体，记录不存在时返回未找到错误

#### Scenario: 按 secret_key 查询用户
- **WHEN** 按密钥查询
- **THEN** 返回用户表中 secret_key 对应用户的实体，记录不存在时返回未找到错误

### Requirement: 超级用户权限查询
用户数据访问实现 SHALL 在用户为超级用户时返回权限表中的全部权限。

#### Scenario: 查询超级用户权限
- **WHEN** 查询权限的用户是超级用户
- **THEN** 返回权限表中的所有权限，每项组织为 `app_label.codename` 形式

### Requirement: 普通用户权限查询
用户数据访问实现 SHALL 在用户非超级用户时合并其直接权限与所属用户组权限并去重。

#### Scenario: 查询普通用户权限
- **WHEN** 查询权限的用户不是超级用户
- **THEN** 取出用户直接权限与用户组权限，均组织为 `app_label.codename` 形式，并合并为一个权限集合

#### Scenario: 用户没有任何权限
- **WHEN** 非超级用户既无直接权限也无用户组权限
- **THEN** 返回空的权限集合

### Requirement: 密钥缓存存储结构
密钥缓存实现 SHALL 按 `docs/rules/secret-key缓存说明.md` 使用指定的 Redis 键、数据类型与取值格式，且缓存不设置主动过期。

#### Scenario: 保存用户信息
- **WHEN** 写入密钥对应用户信息
- **THEN** 在哈希 `c4auth:sk2user-info` 中以 secret_key 为字段保存 `user_id|int(is_active)`

#### Scenario: 读取用户信息
- **WHEN** 按密钥读取用户信息缓存
- **THEN** 只查询哈希 `c4auth:sk2user-info` 并解析出用户标识与可用状态，不读取权限集合

#### Scenario: 读取不存在的用户信息
- **WHEN** 哈希 `c4auth:sk2user-info` 中不存在该密钥字段
- **THEN** 返回未找到错误

#### Scenario: 读取格式异常的缓存值
- **WHEN** 哈希 `c4auth:sk2user-info` 中的缓存值不符合 `user_id|int(is_active)` 格式
- **THEN** 返回依赖错误

#### Scenario: 保存用户权限
- **WHEN** 写入密钥对应用户权限
- **THEN** 在集合 `c4auth:sk2perms:{secret_key}` 中保存权限字符串，不设置过期时间

### Requirement: 缓存写入原子性
密钥缓存写入 SHALL 将可用状态转换为 1 或 0，先删除旧权限集合再保存新权限集合，并通过一次 pipeline 提交全部操作。

#### Scenario: 刷新用户信息与权限
- **WHEN** 写入用户可用状态与权限集合
- **THEN** 可用状态保存为字符串 1 或 0，旧权限集合被删除，新权限集合被写入，且这些操作在同一次 pipeline 中提交

#### Scenario: 写入空权限集合
- **WHEN** 写入禁用用户的空权限集合
- **THEN** 旧权限集合被清空，用户信息保存为禁用状态

### Requirement: 依赖异常区分
数据访问实现 SHALL 区分普通依赖异常与依赖超时异常，并包装为平台常用错误返回给调用方。

#### Scenario: 依赖访问失败
- **WHEN** 数据库或缓存操作发生非超时失败
- **THEN** 返回包装后的依赖错误，真实原因记录在 Cause 中

#### Scenario: 依赖访问超时
- **WHEN** 数据库或缓存操作超时
- **THEN** 返回包装后的依赖超时错误，真实原因记录在 Cause 中

### Requirement: 数据访问实现测试环境
数据访问实现测试 SHALL 在真实 postgres 与 redis 上运行并保持测试隔离。

#### Scenario: 数据库测试隔离
- **WHEN** 运行数据访问实现的数据库测试
- **THEN** 使用测试流程管理的测试数据库，每个测试通过事务回滚相互隔离

#### Scenario: 缓存测试隔离
- **WHEN** 运行数据访问实现的缓存测试
- **THEN** 使用 redis 的 10 号库作为专用测试库，必要时清空该库

#### Scenario: 不并行运行
- **WHEN** 运行数据访问实现测试
- **THEN** 不调用 `t.Parallel()`，且不模拟数据库行为
