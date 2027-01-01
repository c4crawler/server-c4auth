# c4auth

鉴权中心，为其它后端提供权限判定与用户信息查询的接口

## grpc接口

- `has_perms`：细粒度判定密钥对应用户是否拥有指定权限
- `get_user_info`：按用户 id 查询用户信息

## http接口

- `/api/auth/verification`：判断密钥是否有效；粗粒度判断，适用于后端不做权限细判定，让网关去做粗判定
