// 查询含水方块的原始身份，并提取单独渲染的干态。
package main

import (
	"fmt"

	"neomega-blocks/blockconv"
	"neomega-blocks/examples/internal/exampletables"
	"neomega-blocks/ir"
)

//go:generate uv run --locked --project ../.. python ../../resourcegen/generate.py --topic block-updater --java 26.3 --out generated

func main() {
	tables := exampletables.Directory("generated")
	states := blockconv.NewWaterloggedStates(tables.Read("java_states.list"), tables.Read("java_compatibility.list"))
	input := ir.IRBlock(`minecraft:oak_slab ["type"="bottom","waterlogged"="true"]`).Tidy()
	original, ok := states.HashToBlock(input.Hash())
	fmt.Println(original, ok)
	dry, ok := states.NormalizeSingleLayer(input)
	fmt.Println(dry, ok)
}
