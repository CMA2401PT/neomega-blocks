// 按主题将已选版本的状态和候选映射编译成查询表。
package main

import (
	"flag"
	"fmt"

	"neomega-blocks/resourcegen"

	toJava "neomega-blocks/resourcegen/bedrock-to-java"
	update "neomega-blocks/resourcegen/block-updater"
	"neomega-blocks/resourcegen/canon"
	hash "neomega-blocks/resourcegen/hash-to-block"
	fromJava "neomega-blocks/resourcegen/java-to-bedrock"
	legacy "neomega-blocks/resourcegen/legacy-aux"
	"neomega-blocks/resourcegen/schematic"
)

func main() {
	work := flag.String("work", "", "候选映射目录")
	out := flag.String("out", "", "已导出文本和编译后的查询表目录")
	flag.Parse()
	dirs := resourcegen.Directories{Work: *work, Out: *out}
	for _, topic := range flag.Args() {
		switch topic {
		case "bedrock-hashes":
			hash.CompileBedrock(dirs)
		case "java-hashes":
			hash.CompileJava(dirs)
		case "bedrock-defaults":
			canon.Compile(dirs, "bedrock_defaults.json", "bedrock_default_properties.json")
		case "java-defaults":
			canon.Compile(dirs, "java_defaults.json", "java_default_properties.json")
		case "java-to-bedrock":
			fromJava.Compile(dirs)
		case "bedrock-to-java":
			toJava.Compile(dirs)
		case "block-updater":
			update.CompileBedrock(dirs)
		case "legacy-aux":
			legacy.Compile(dirs)
		case "schematic":
			schematic.Compile(dirs)
		default:
			panic(fmt.Errorf("未知编译步骤 %q", topic))
		}
	}
}
