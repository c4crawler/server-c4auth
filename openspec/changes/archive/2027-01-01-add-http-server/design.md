# Design

## Context

- 本项目auth业务模块已有主体逻辑与gRPC服务
- 本次change添加http服务、添加一个http接口
- 配置文件`configs/dev.yaml`已包含`http.port`配置

## Goals / Non-Goals

**Goals:**

同 proposal，不重复列出

**Non-Goals:**

- 不用写部署相关文档或配置
- 不用写接口文档
- grpc服务相关的无更新

## Decisions

### Decision: 更新auth应用的repo、service

#### repo

##### 1. SecretKeyCacheRepo

- GetUserInfo(ctx, secretKey) -> userID, isActive, err
- 不再返回权限集合，仅查询用户信息缓存

#### service

- service函数中出现错误，要包装为`internal/platform/error`中的错误，以便接口层转换向调用方传递

##### 1. AuthService

- VerifySecretKey(ctx, secretKey) -> err
  - 通过`SecretKeyCacheRepo.GetUserInfo`得到`userID,isActive,err`
  - 缓存未命中时返回`UnauthorizedError`
  - 其它依赖异常保持`DependencyError`或`DependencyTimeoutError`等平台错误向上传递
  - 若`isActive`为false，则返回`ForbiddenError`
  - 校验通过返回nil

### Decision: 更新auth应用的repo_impl具体实现

- `SecretKeyCacheRepo`的具体实现参考`docs/rules/secret-key缓存说明.md`
- 上一版本`GetUserInfo`未在生产代码中使用，本次以新的签名为准，同步更新测试

#### 1. SecretKeyCacheRepo

- GetUserInfo(ctx, secretKey) -> userID, isActive, err
  - 只需查询一次`c4auth:sk2user-info`缓存，不读取权限集合
  - 命中时解析`user_id|int(is_active)`并返回
  - 未命中时返回`NotFoundError`
  - 缓存值格式异常时返回`DependencyError`
  - redis操作异常时包装为`DependencyError`或`DependencyTimeoutError`
  - 这个http接口仅通过缓存验证就可以，根据`secret-key缓存说明.md`，此缓存是可信的

### Decision: 实现http的verification接口，组织http服务

- Web框架：gin
- http相关规范参考`docs/rules/go服务端开发规范.md`中`5. http与grpc服务`

#### 实现http的verification接口

- 路由：`GET /api/auth/verification`，请求头 `Authorization: Bearer <secret_key>`
- 参数校验：`secret_key`长度在50-128之间且包含边界，且以`sk-`开头
- 请求头缺失、不是`Bearer`格式或`secret_key`格式不合法时返回`UnauthorizedError`
- 行为：调用`AuthService.VerifySecretKey`；无错则返回200与空body，不设置Content-Type
- 有错时转换为统一错误响应：`{"status": "<错误类型>", "message": "<错误消息>"}`
- 错误状态码遵循开发规范：未认证401、无权限403、依赖错误502、依赖超时504、内部错误500，不暴露Cause

#### 组织http服务

- slog日志记录trace-id、耗时、http协议版本、method、path、status
- http接口日志不打印`Authorization`头与`secret_key`原文
- gRPC现有日志行为保持不变：正常请求不打印`secret_key`，仅未知`secret_key`时Warn打印错误值
- trace-id使用标准16字节随机值，32位小写hex
- 请求头`X-Trace-Id`有合法trace-id则复用，否则生成，并在响应头`X-Trace-Id`中返回最终使用的trace-id
- 使用recovery中间件捕获panic，记录日志并返回统一内部错误响应
- 错误转换遵循项目开发规范
- 添加`/health`接口，GET，返回200与`{"status": "OK"}`

### Decision: 更新main函数

- `cmd/c4auth/main.go`：
    1. 加载配置，包含gRPC与HTTP配置；`http.port`缺失或不合法时启动失败
    2. 同时启动gRPC服务与HTTP服务，任一服务启动失败则整体失败退出
    3. 监听SIGINT/SIGTERM，优雅关闭两个服务并释放数据库与缓存连接
- 关闭顺序无特殊要求
- 组装逻辑保持简单直接，仍是手工wire

## Risks / Trade-offs

- repo_impl 测试依赖真实 postgres、redis，CI 环境配置有成本
- 修改`SecretKeyCacheRepo.GetUserInfo`签名后，需同步更新测试与已有主规范
- HTTP验证仅依赖缓存，缓存未同步时可能返回401或403，需通过c4admin人工同步恢复
