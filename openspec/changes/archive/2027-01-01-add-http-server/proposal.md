# Proposal

## Why

- 本项目是一个后端服务的鉴权中心
- 本次change我们要添加一个http接口

## What Changes

- 更新auth应用的repo、service，新增密钥校验能力
- 更新auth应用的repo_impl具体实现
- 实现http的verification接口，组织http服务
- 更新main函数，同时启动gRPC与HTTP服务

## Capabilities

### New Capabilities

- `http-server`: 实现http的verification接口，组织http服务

### Modified Capabilities

- `app-auth`: 更新auth应用的repo、service，新增VerifySecretKey
- `app-auth-repo-impl`: 更新SecretKeyCacheRepo.GetUserInfo具体实现
- `main`: main函数添加http服务启动与退出逻辑

## Impact

- 更新 auth 业务模块
- 新增 http 服务
- 更新配置文件，添加http配置
- 新增 相关单元测试，按开发规范做单元测试
