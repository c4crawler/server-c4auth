# Tasks

## 1. 质量工具链配置

- [x] 1.1 添加 `.golangci.yml` 配置文件，启用 gofmt 等基础 linter；验证方式：`golangci-lint run` 在现有代码上执行成功（当前为空骨架，应零问题通过）
- [x] 1.2 在 `Makefile` 中添加 `fmt`、`lint`、`test` 目标（分别对应 `gofmt -l`、`golangci-lint run`、`go test ./...`）；验证方式：三个 `make` 命令均执行成功
- [x] 1.3 将 `testify` 加入 go.mod 作为测试依赖；验证方式：`go mod tidy` 后 `go test ./...` 可正常执行（无测试文件也应成功）

## 2. 日志与配置约定落地

- [x] 2.1 在 `config/base.yaml` 与 `config/dev.yaml` 中定义日志配置项（`format` 字段，可选值 `text`/`json`，dev 环境为 `text`）；验证方式：两个 yaml 文件均包含日志配置项且 dev.yaml 中 format 为 `text`，yaml 语法可被正常解析

## Workflow follow-up

- apply 完成、所有任务勾选后，立即归档本 change（archive），将 specs 固化到 `openspec/specs/project-rules/`。
- 若后续规则需要调整，通过新的 change 修改 specs。
