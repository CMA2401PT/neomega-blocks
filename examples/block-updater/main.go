// 把带旧属性的花岗岩升级为目标 Bedrock 的方块状态。
package main

import (
	"fmt"

	"neomega-blocks/blockconv"
	"neomega-blocks/examples/internal/exampletables"
	"neomega-blocks/ir"
)

//go:generate uv run --locked --project ../.. python ../../resourcegen/generate.py --topic block-updater --bedrock 26.60 --out generated

func main() {
	tables := exampletables.Directory("generated")
	target := exampletables.Must(blockconv.NewHashToBlock[uint32, ir.IRBlock](tables.Read("bedrock_hash_to_block.bin")))
	defaults := exampletables.Must(blockconv.NewCanonBlock[ir.IRBlock](tables.Read("bedrock_default_properties.json")))
	updater := exampletables.Must(blockconv.NewBlockUpdater(tables.Read("bedrock_block_upgrades.bin"), target, defaults))
	block, ok := updater.Convert(ir.IRBlock(`minecraft:stone ["stone_type"="granite"]`).Tidy())
	fmt.Println(block, ok)
}
