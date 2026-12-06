//go:build !cgo
// +build !cgo

package main

import "fmt"

// 未启用 CGO 时的替代入口，避免 go build ./... 因缺少 C/C++ 工具链而失败
func main() {
	fmt.Println("当前构建未启用 CGO，robotgo 桌面自动化示例需要 CGO、MinGW 与系统依赖支持。")
}
