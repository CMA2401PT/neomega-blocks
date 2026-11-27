// Package resourcegen 描述候选数据与产物的位置，以便多个生成步骤复用同一套表。
package resourcegen

import (
	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
	"os"
	"path/filepath"
)

type Directories struct {
	Work string
	Out  string
}

func Must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
func (d Directories) Read(name string) []byte {
	return Must(os.ReadFile(filepath.Join(d.Out, name)))
}
func (d Directories) Write(name string, data []byte) {
	if err := os.WriteFile(filepath.Join(d.Out, name), data, 0644); err != nil {
		panic(err)
	}
}

// BedrockTarget 打开本次构建生成的严格查询表，供升级、跨侧和旧结构转换共用。
func (d Directories) BedrockTarget() *blockconv.HashToBlock[uint32, ir.IRBlock] {
	return Must(blockconv.NewHashToBlock[uint32, ir.IRBlock](d.Read("bedrock_hash_to_block.bin")))
}
func (d Directories) Defaults(name string) *blockconv.CanonBlock[ir.IRBlock] {
	return Must(blockconv.NewCanonBlock[ir.IRBlock](d.Read(name)))
}
