# secret-key缓存说明

## 1. 用户信息

- `main_key`: c4auth:sk2user-info
- `category`: hash
- `hkey`: secret_key
- `value`: user_id|int(is_active)

## 2. 用户权限

- `main_key`: c4auth:sk2perms:{secret_key}
- `category`: set
- `value`: perms set
