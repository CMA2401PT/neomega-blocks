// 按主题将已选版本的状态和候选映射编译成查询表。
package main

import (
	"flag"
	"fmt"

	"neomega-blocks/resourcegen"

	update "neomega-blocks/resourcegen/block-updater"
	"neomega-blocks/resourcegen/canon"
	cross "neomega-blocks/resourcegen/cross-edition"
	hash "neomega-blocks/resourcegen/hash-to-block"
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
			canon.Compile(dirs, "bedrock_defaults.json", "1_bedrock_default_props.bin")
		case "java-defaults":
			canon.Compile(dirs, "java_defaults.json", "2_2_java_default_props.bin")
		case "cross-edition":
			cross.Compile(dirs)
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
