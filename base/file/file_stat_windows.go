//go:build windows
// +build windows

package file

// Inode Windows 文件系统没有 inode 的概念，统一返回 0。
func Inode(fileName string) uint64 {
	return 0
}
