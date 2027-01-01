# Design

## Context

- 本项目auth业务模块已有主体逻辑与grpc服务
- 本次change添加http服务、添加一个http接口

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

- GetUserInfo(secretKey) -> userID, isActive, err

#### service

- service函数中出现错误，要包装为`internal/platform/error`中的错误，以便接口层转换向调用方传递

##### 2. AuthService

- VerifySecretKey(secretKey) -> err
  - 通过`SecretKeyCacheRepo.GetUserInfo`得到`userID,isActive,err`，若有异常，则返回`UnauthorizedError`
  - 若`isActive`为false，则返回`ForbiddenError`

### Decision: 更新auth应用的repo_impl具体实现

- `SecretKeyCacheRepo`的具体实现参考`docs/rules/secret-key缓存说明.md`

#### 1. SecretKeyCacheRepo

- GetUserInfo(secretKey) -> userID, isActive, err
  - 只需查询一次`c4auth:sk2user-info`缓存
  - 这个http接口仅通过缓存验证就可以，根据`secret-key缓存说明.md`，此缓存是可信的

### Decision: 实现http的接verification接口，组织http服务

- Web框架：gin
- http相关规范参考`docs/rules/go服务端开发规范.md`中`5. http与grpc服务`

#### 实现http的verification接口

- 路由：`GET /api/auth/verification`，请求头 `Authorization: Bearer <secret_key>`
- 参数校验：`secret_key`长度在50-128之间，且以"sk-"开头
- 行为：调用 `AuthService.VerifySecretKey`；无错则返回200，空body；有错则转为http相关错误响应

#### 组织http服务

- slog日志（trace-id/耗时/http协议版本）、recovery
- 错误转换遵循项目开发规范
- 添加`/health`接口，GET，返回200与`{"status": "OK"}`

### Decision: 更新main函数

- `cmd/c4auth/main.go`：
    1. 加载http相关配置
    2. 启动 http 服务，监听 SIGINT/SIGTERM 优雅退出
- 组装逻辑保持简单直接，仍是手工wire

## Risks / Trade-offs

- repo_impl 测试依赖真实 postgres、redis，CI 环境配置有成本
