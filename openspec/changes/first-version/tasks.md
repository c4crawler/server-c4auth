# Tasks

## 1. 项目基础与配置

- [x] 1.1 核对 `docs/rules/go服务端开发规范.md` 与 `docs/rules/secret-key缓存说明.md` 的内容与能力规范一致，补充缺失约束；验证两个文档均可正常阅读且被代码规范引用
- [x] 1.2 在 `go.mod` 中引入 sqlx、viper、validator、go-redis、grpc、protobuf 与 grpc 健康检查依赖；验证 `go mod tidy` 成功且未引入规范外的多余依赖
- [x] 1.3 实现 `internal/platform/config` 配置结构体与加载逻辑，按 `ENV` 读取 `configs/<env>.yaml`，覆盖日志、gRPC、PostgreSQL、Redis；验证单元测试覆盖正常加载、`ENV` 为空与缺失关键配置失败
- [x] 1.4 实现日志初始化函数，按配置的级别与格式创建输出到 stdout 的 slog，并在配置非法时返回错误；验证单元测试覆盖 text、json 与非法级别
- [x] 1.5 梳理 `configs/dev.yaml` 的结构与字段，确认其包含日志、gRPC、PostgreSQL、Redis 且可被配置加载器解析；验证加载 configs/dev.yaml 的单元测试通过

## 2. 协议代码与 gRPC 传输层

- [x] 2.1 使用 protoc 依据 `proto/auth/auth.proto` 生成协议代码并放置于 `proto/auth/`；验证生成代码可被 `go build ./...` 编译且包含 Auth 服务与两个 RPC 方法
- [x] 2.2 实现 trace-id 拦截器，复用合法的 32 位小写十六进制值，缺失或非法时生成 16 字节随机值并写入响应 metadata；验证单元测试覆盖复用、生成与响应 metadata
- [x] 2.3 实现日志与 recovery 拦截器，使用 slog 记录含 trace-id 与耗时的请求日志，捕获 panic 并转为内部错误；验证单元测试覆盖正常请求日志与 panic 恢复
- [x] 2.4 实现平台错误到 gRPC 状态码的转换，覆盖全部常用错误并保证内部原因不泄露；验证单元测试逐一断言状态码与固定响应文案
- [x] 2.5 实现 `internal/transport/grpc` 服务创建、启动与优雅退出，注册健康检查服务并监听配置端口；验证单元测试或集成测试可观察到服务启动、健康检查返回 SERVING 与关闭后端口释放

## 3. auth 实体、接口与业务服务

- [x] 3.1 实现 `internal/auth/entity` 用户实体与 `internal/auth/repo` 用户及密钥缓存接口，并将原因文案与权限格式定义为常量；验证实体字段完整且 `go build ./...` 通过
- [x] 3.2 实现 `UserService.GetByID`，通过 UserRepo 返回用户并包装错误；验证单元测试覆盖存在用户、未找到与依赖错误
- [x] 3.3 实现 `AuthService.HasPerms` 的完整分支：用户不存在、禁用用户写缓存、可用用户查权限并写缓存、全部满足与缺少权限；验证 MockRepo 单元测试覆盖各分支且 service 包覆盖率不低于 90%
- [x] 3.4 验证 AuthService 中所有向下传递错误均为平台常用错误类型且不直接透传依赖原始错误；验证单元测试断言 `errors.Is` 或 `errors.As` 结果

## 4. auth 数据访问实现

- [x] 4.1 实现 `internal/auth/repo/impl` 的 PostgreSQL 连接与 UserRepo 的按 id、按 secret_key 查询，明确列出字段并参数化 SQL；验证真实 postgres 测试覆盖存在与不存在记录，测试使用独立测试库并事务回滚
- [x] 4.2 实现 UserRepo.GetAllPermissions 的超级用户全量权限、普通用户直接权限与用户组权限并集逻辑；验证真实 postgres 测试覆盖超级用户、直接权限、组权限、重复权限去重与空权限
- [x] 4.3 实现 `internal/auth/repo/impl` 的 Redis UniversalClient 与 SecretKeyCacheRepo 读写，遵守 `c4auth:sk2user-info` 与 `c4auth:sk2perms:{secret_key}` 结构且不设过期；验证真实 redis 10 号库测试覆盖读取、写入与空权限
- [x] 4.4 实现 SetUserInfoAndPerms 的 1/0 转换、先删旧集合再写新集合与单次 pipeline 提交；验证真实 redis 测试断言原子刷新结果与禁用用户清空权限
- [x] 4.5 实现数据访问依赖异常分类，将普通失败包装为 DependencyError、超时包装为 DependencyTimeoutError 并记录 Cause；验证真实 postgres 与 redis 测试覆盖连接失败与上下文超时
- [x] 4.6 确认 repo_impl 测试不开启 `t.Parallel()` 且不 Mock 数据库行为；验证 `go test ./internal/auth/repo/impl/... -count=1` 在本地依赖环境下通过

## 5. gRPC 鉴权接口

- [x] 5.1 实现 `Auth.has_perms` 处理器，将请求映射到 AuthService.HasPerms 并组装 has_perms、reason、user_id 响应；验证处理器单元测试覆盖成功结果与错误转换
- [x] 5.2 实现 `Auth.get_user_info` 处理器，调用 UserService.GetByID 并组装 UserInfo，不存在时返回 NotFoundError；验证处理器单元测试覆盖存在用户、不存在用户与字段转换
- [x] 5.3 将鉴权处理器注册到 gRPC 服务并接入拦截器链；验证集成测试通过 gRPC 客户端调用两个接口均返回预期结果

## 6. 程序入口

- [x] 6.1 实现 `cmd/c4auth/main.go` 的配置加载与 slog 初始化，`ENV` 为空或配置非法时报错退出；验证编译通过且缺失 `ENV` 时进程返回非 0 退出码
- [x] 6.2 在 main 中按连接、repo、service、handler、server 顺序手工装配依赖，启动 gRPC 服务并监听 SIGINT 与 SIGTERM 完成优雅退出及资源释放；验证启动日志无错误且发送 SIGTERM 后进程正常退出

## 7. 集成验证

- [x] 7.1 运行 `make fmt`、`make lint` 与 `make test`，确认格式、静态检查与全部单元测试通过
- [x] 7.2 使用 `ENV=dev` 启动服务并连接本地 postgres 与 redis，通过健康检查与客户端调用验证 has_perms 和 get_user_info 端到端行为
- [x] 7.3 核对实现覆盖 proposal 中五项变更及全部能力规范场景，验证无遗漏的规范场景

## Workflow follow-up

- 评审通过并完成实现后归档 change。
- 归档后核对主规范与实现一致。
