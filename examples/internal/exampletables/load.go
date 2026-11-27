// Package exampletables 演示如何从调用者选定的目录组装跨版本转换器。
package exampletables

import (
	"os"
	"path/filepath"

	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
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

// CrossEdition 复用同一套目标全集和默认属性，装配两个方向的映射。
func (d Directory) CrossEdition() *blockconv.CrossEdition {
	target := Must(blockconv.NewHashToBlock[uint32, ir.IRBlock](d.Read("0_bedrock_blocks.bin")))
	bedrock := Must(blockconv.NewCanonBlock[ir.IRBlock](d.Read("1_bedrock_default_props.bin")))
	java := Must(blockconv.NewCanonBlock[ir.IRBlock](d.Read("2_2_java_default_props.bin")))
	return Must(blockconv.NewCrossEdition(target, bedrock, java, d.Read("2_3_java_fan_in.bin"), d.Read("3_to_java.bin")))
}
