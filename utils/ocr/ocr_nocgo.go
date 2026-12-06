//go:build !cgo
// +build !cgo

package ocr

import "errors"

// ErrCgoDisabled 表示当前构建未启用 CGO，无法调用 Tesseract
var ErrCgoDisabled = errors.New("ocr: 需要开启 CGO 并安装 Tesseract 才能进行文字识别")

// GetImageInfo 在未启用 CGO 时直接返回错误，保证包可以正常编译
func GetImageInfo(img []byte) (string, error) {
	return "", ErrCgoDisabled
}
