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
	palette := exampletables.Must(blockconv.NewLegacyPalette(tables.Read("bedrock_legacy_name_aux_to_hash.bin"), tables.Read("bedrock_legacy_palette_by_hash.bin")))
	block, ok := palette.BedrockDataValueToBlock("air", 0)
	fmt.Println(block, ok)
}
