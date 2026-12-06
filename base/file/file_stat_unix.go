//go:build !windows
// +build !windows

package file

import (
	"os"
	"syscall"
)

// Inode 获取文件 inode 号，文件不存在或获取失败时返回 0
func Inode(fileName string) uint64 {
	fileInfo, err := os.Stat(fileName)
	if err != nil {
		return 0
	}
	stat, ok := fileInfo.Sys().(*syscall.Stat_t)
	if !ok {
		return 0
	}
	return stat.Ino
}
