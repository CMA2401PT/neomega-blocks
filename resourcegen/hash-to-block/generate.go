package hashtoblock

import (
	names "neomega-blocks/storage/blocks-name"
	"os"
	"strings"

	"neomega-blocks/ir"
)

func ReadStates(path string) []ir.IRBlock {
	// 上游文本读取后统一属性顺序，供原理图和往返分析比较。
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	var states []ir.IRBlock
	for line := range strings.Lines(string(data)) {
		states = append(states, ir.IRBlock(strings.TrimSpace(line)).Tidy())
	}
	return states
}

// Generate 使用每个状态的带类型 NBT 哈希建立目标全集。
func Generate(states []ir.IRBlock) []byte {
	storage := names.NewBlockNameStorage[uint16]()
	for _, block := range states {
		storage.Set(block)
	}
	return storage.Dump()
}
