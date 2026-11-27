// Package exampletables 演示如何从调用者选定的目录组装跨版本转换器。
package exampletables

import (
	"os"
	"path/filepath"
)

// Directory 指向生成器 --out 选定的目录。
type Directory string

func (d Directory) Read(name string) []byte { return Must(os.ReadFile(filepath.Join(string(d), name))) }
func Must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
