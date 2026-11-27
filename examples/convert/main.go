// 在本目录先运行 go generate，再运行 go run .。
package main

import (
	"flag"
	"fmt"

	"neomega-blocks/blockconv"
	"neomega-blocks/examples/internal/exampletables"
	"neomega-blocks/ir"
)

//go:generate uv run --locked --project ../.. python ../../resourcegen/generate.py --java 26.3 --bedrock 26.60 --topic schematic --out generated

func main() {
	dir := flag.String("tables", "generated", "资源生成目录")
	flag.Parse()
	tables := exampletables.Directory(*dir)
	bedrockTarget := exampletables.Must(blockconv.NewHashToBlock[uint32, ir.IRBlock](tables.Read("bedrock_hash_to_block.bin")))
	javaDefaults := exampletables.Must(blockconv.NewCanonBlock[ir.IRBlock](tables.Read("java_default_properties.json")))
	javaToBedrock := exampletables.Must(blockconv.NewBlockConverter(tables.Read("java_hash_to_bedrock_hash.bin"), javaDefaults, bedrockTarget))
	schematic := exampletables.Must(blockconv.NewSchematicBedrock(tables.Read("schematic_id_meta_to_bedrock_hash.bin"), bedrockTarget))

	// 1. IRBlock 用文本描述方块名和属性；Java 的 open 是字符串 "true"。
	// 先 Tidy 统一命名空间和属性顺序；省略的游戏属性由转换入口补默认值。
	var javaInput ir.IRBlock = ir.IRBlock(`minecraft:jungle_fence_gate ["open"="true"]`).Tidy()
	var bedrock ir.IRBlock
	var found bool
	bedrock, found = javaToBedrock.Convert(javaInput)
	// 转换是否成功看 bool；没有匹配时返回空值。
	if !found {
		panic("找不到 Java 方块的转换")
	}
	fmt.Println(bedrock)

	// 2. 成功返回的方块已经整理，可以直接取目标 palette 的网络哈希并反查。
	// 这是目标集合内的身份查询，不是把 Bedrock 还原成原始 Java 输入。
	var hash uint32 = bedrock.Hash()
	var restored ir.IRBlock
	restored, found = bedrockTarget.ConvertStrict(hash)
	if !found {
		panic("找不到目标方块的网络哈希")
	}
	fmt.Printf("哈希反查一致：%t\n", restored == bedrock)

	// 3. 旧 Schematic 用数字 ID 和 meta 描述方块；252 的 meta 12 是棕色混凝土粉末。
	const concretePowderID uint16 = 252
	const brownMeta uint16 = 12
	var schematicBlock ir.IRBlock
	schematicBlock, found = schematic.ConvertFromSchematic(concretePowderID, brownMeta)
	if !found {
		panic("找不到旧 Schematic 方块的转换")
	}
	fmt.Println(schematicBlock)
}
