//go:build tools

// Package tools 固定项目测试依赖，防止 go mod tidy 移除未直接引用的依赖。
package tools

import _ "github.com/stretchr/testify/assert"
