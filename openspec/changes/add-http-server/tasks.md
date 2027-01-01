# Tasks

## 1. 配置与依赖

- [x] 1.1 在 `go.mod` 中引入 gin 依赖并执行 `go mod tidy`；验证依赖整理成功且 `go build ./...` 通过
- [x] 1.2 在 `internal/platform/config` 增加 HTTP 配置结构与校验，覆盖 `http.port`；验证单元测试覆盖正常加载、缺失或非法 HTTP 端口与 `configs/dev.yaml` 加载
- [x] 1.3 确认 `configs/dev.yaml` 包含 `http.port` 配置且可被配置加载器解析；验证加载 dev 配置的单元测试通过

## 2. 密钥缓存读取与业务校验

- [x] 2.1 修改 `SecretKeyCacheRepo.GetUserInfo` 接口及实现，只返回 userID、isActive、err 并只查询 `c4auth:sk2user-info`，未命中返回 NotFoundError，格式异常返回 DependencyError，redis 异常包装为依赖错误；验证真实 redis 单元测试覆盖命中、未命中、格式异常与超时
- [x] 2.2 同步更新 service 与 gRPC 测试中的 mock 与接口签名，移除权限集合读取断言；验证 `go test ./internal/auth/... ./internal/transport/grpc` 通过
- [x] 2.3 实现 `AuthService.VerifySecretKey`，缓存未命中返回 UnauthorizedError，禁用用户返回 ForbiddenError，其它依赖异常保持平台错误，校验通过返回 nil；验证 Mock 单元测试覆盖全部分支且 service 包覆盖率不低于 90%

## 3. HTTP 传输层

- [x] 3.1 实现平台错误到 HTTP 状态码与统一错误响应的转换，覆盖常用错误且不暴露 Cause；验证单元测试断言状态码、status 与 message
- [x] 3.2 实现 trace-id 中间件，复用合法 `X-Trace-Id`，缺失或非法时生成 32 位小写十六进制并写入响应头；验证单元测试覆盖复用、生成与响应头返回
- [x] 3.3 实现 HTTP 请求日志与 recovery 中间件，日志包含 trace-id、耗时、HTTP 协议版本、method、path、status 且不记录 Authorization 与 secret_key 原文，panic 转换为 500 内部错误；验证单元测试覆盖日志字段、敏感信息与 panic 恢复
- [x] 3.4 实现 `internal/transport/http` 服务创建、启动与优雅退出，注册 `/health` 接口返回 200 与 `{"status": "OK"}`；验证单元测试或集成测试可观察健康检查、服务启动与关闭后端口释放
- [x] 3.5 实现 `internal/auth/handler` 的 `GET /api/auth/verification` 处理器，校验 Authorization 与 secret_key 格式，调用 AuthService.VerifySecretKey，成功返回 200 空响应体且不设置 Content-Type；验证处理器单元测试覆盖请求头缺失、格式错误、长度边界与业务错误
- [x] 3.6 将 verification 路由注册到 HTTP 服务并接入中间件链；验证集成测试通过 HTTP 客户端调用 verification 与 health 接口返回预期状态、响应与 trace-id

## 4. 程序入口

- [x] 4.1 更新 `cmd/c4auth/main.go` 加载 HTTP 配置并手工装配 HTTP 处理器与服务，同时启动 gRPC 与 HTTP 服务；验证启动后可访问 HTTP `/health` 与 gRPC 健康检查
- [x] 4.2 在 main 中保证任一服务启动失败整体退出，并在收到 SIGINT 或 SIGTERM 后优雅关闭 gRPC 与 HTTP 服务并释放数据库和缓存连接；验证启动失败返回非 0 退出码且发送 SIGTERM 后进程退出、端口释放

## 5. 集成验证

- [x] 5.1 运行 `make fmt`、`golangci-lint run ./...` 与 `go test ./...`，确认格式、静态检查与全部测试通过
- [x] 5.2 使用 `ENV=dev` 启动服务，验证 HTTP `/health`、gRPC 健康检查、verification 合法密钥 200、缺失或非法请求头 401、响应 `X-Trace-Id` 以及日志不含 secret_key 原文
- [x] 5.3 核对实现覆盖 proposal 与全部能力规范场景，验证无遗漏场景

## Workflow follow-up

- 评审通过并完成实现后归档 change。
- 归档后核对主规范与实现一致。
