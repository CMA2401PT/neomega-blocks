// 这个例子只生成 Bedrock 目标全集，按网络哈希找回原始方块。
package main

import (
	"flag"
	"fmt"
	"os"

	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
)

//go:generate uv run --locked --project ../.. python ../../resourcegen/generate.py --bedrock 1.21.50 --topic hash-to-block --out generated
func main() {
	file := flag.String("table", "generated/bedrock_hash_to_block.bin", "严格哈希查询表")
	flag.Parse()
	data, err := os.ReadFile(*file)
	if err != nil {
		panic(err)
	}
	target, err := blockconv.NewHashToBlock[uint32, ir.IRBlock](data)
	if err != nil {
		panic(err)
	}
	block, ok := target.ConvertStrict(ir.IRBlock("minecraft:air []").Hash())
	fmt.Println(block, ok)
}
