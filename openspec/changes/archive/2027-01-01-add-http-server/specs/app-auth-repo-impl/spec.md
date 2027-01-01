# Spec Delta

## MODIFIED Requirements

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
