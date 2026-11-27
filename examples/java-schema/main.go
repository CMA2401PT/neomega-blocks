// 读取木台阶的属性域、默认值和可选值。
package main

import (
	"fmt"

	"neomega-blocks/blockconv"
	"neomega-blocks/examples/internal/exampletables"
)

//go:generate uv run --locked --project ../.. python ../../resourcegen/generate.py --topic java-schema --java 1.21.4 --out generated

func main() {
	tables := exampletables.Directory("generated")
	schema := blockconv.NewSchema(tables.Read("java_block_schema.list"))
	properties, ok := schema.BlockProperties("minecraft:oak_slab")
	if !ok {
		panic("找不到橡木台阶的属性域")
	}
	fmt.Println(properties["type"].Default, properties["type"].Values)
}
