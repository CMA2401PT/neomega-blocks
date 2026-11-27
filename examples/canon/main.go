// 为缺参的 Bedrock 方块补齐目标版本的默认属性。
package main

import (
	"fmt"

	"neomega-blocks/blockconv"
	"neomega-blocks/examples/internal/exampletables"
	"neomega-blocks/ir"
)

//go:generate uv run --locked --project ../.. python ../../resourcegen/generate.py --topic canon --bedrock 26.60 --out generated

func main() {
	tables := exampletables.Directory("generated")
	defaults := exampletables.Must(blockconv.NewCanonBlock[ir.IRBlock](tables.Read("bedrock_default_properties.json")))
	block, ok := defaults.Convert("minecraft:bed []")
	fmt.Println(block, ok)
}
