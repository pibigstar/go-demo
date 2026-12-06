//go:build !cgo
// +build !cgo

package main

import "fmt"

// 未启用 CGO 时的替代入口，避免 go build ./... 因缺少 C/C++ 工具链而失败
func main() {
	fmt.Println("当前构建未启用 CGO，jieba 分词示例需要 CGO 与 C++ 编译器支持。")
}
