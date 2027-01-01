# Proposal

## Why

- 本项目是一个后端服务的鉴权中心
- 本次change我们要添加一个http接口

## What Changes

- 更新auth应用的repo、service
- 更新auth应用的repo_impl具体实现
- 实现http的接verification接口，组织http服务
- 更新main函数

## Capabilities

### New Capabilities

- `app-auth`: 更新auth应用的repo、service
- `app-auth-repo-impl`: 更新auth应用的repo_impl具体实现
- `http-server`: 实现http的接verification接口，组织http服务
- `main`: main函数添加http服务逻辑

### Modified Capabilities

（无）

## Impact

- 更新 auth 业务模块
- 新增 http 服务
- 更新 配置文件，添加http配置
- 新增 相关单元测试，按开发规范做单元测试
