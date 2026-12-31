# Proposal

## Why

- 本项目是一个后端服务的鉴权中心
- 本次change我们要开发第1个可用的版本

## What Changes

- 明确项目开发规范
- 明确auth应用的entity、repo、service
- 明确auth应用的repo_impl具体实现
- 实现grpc的has_perms接口
- 实现grpc的get_user_info接口
- 组织grpc服务
- 组织main函数

## Capabilities

### New Capabilities

- `project-rules`: 明确项目开发规范
- `app-auth`: 明确auth应用的entity、repo、service
- `app-auth-repo-impl`: 明确auth应用的storage具体实现
- `grpc-has-perms`: 实现grpc的has_perms接口
- `grpc-get-user-info`: 实现grpc的get_user_info接口
- `grpc-server`: 组织grpc服务
- `main`: 组织main函数

### Modified Capabilities

（无）

## Impact

- 新增 项目开发规范，作为当前及以后所有 change 的约束
- 新增 项目配置文件`configs/`中，按环境区分，包含：日志、grpc、postgresql、redis
- 新增 auth 业务模块
- 新增 grpc 服务
