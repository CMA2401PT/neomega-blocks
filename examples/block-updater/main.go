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
	target := exampletables.Must(blockconv.NewHashToBlock[uint32, ir.IRBlock](tables.Read("0_bedrock_blocks.bin")))
	defaults := exampletables.Must(blockconv.NewCanonBlock[ir.IRBlock](tables.Read("1_bedrock_default_props.bin")))
	updater := exampletables.Must(blockconv.NewBlockUpdater(tables.Read("2_bedrock_fan_in.bin"), target, defaults))
	block, ok := updater.Convert(ir.IRBlock(`minecraft:stone ["stone_type"="granite"]`).Tidy())
	fmt.Println(block, ok)
}
