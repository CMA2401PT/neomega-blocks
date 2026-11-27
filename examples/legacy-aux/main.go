// 根据旧 Bedrock 名称与物品 aux 号取回当时的方块状态。
package main

import (
	"fmt"

	"neomega-blocks/blockconv"
	"neomega-blocks/examples/internal/exampletables"
)

//go:generate python3 ../../resourcegen/generate.py --topic legacy-aux --out generated

func main() {
	tables := exampletables.Directory("generated")
	palette := exampletables.Must(blockconv.NewLegacyPalette(tables.Read("4_block_data.bin"), tables.Read("5_legacy_blocks.bin")))
	block, ok := palette.BedrockDataValueToBlock("air", 0)
	fmt.Println(block, ok)
}
