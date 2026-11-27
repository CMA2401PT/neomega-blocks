package schematic

import (
	"neomega-blocks/blockconv"
	"neomega-blocks/resourcegen"
)

// Compile 将旧编号分别映射到 Java 单层状态和 Bedrock 目标集合。
func Compile(d resourcegen.Directories) {
	defaults := d.Defaults("java_default_properties.json")
	converter := resourcegen.Must(blockconv.NewBlockConverter(d.Read("java_hash_to_bedrock_hash.bin"), defaults, d.BedrockTarget()))
	states := blockconv.NewWaterloggedStates(d.Read("java_states.list"), d.Read("java_compatibility.list"))
	numeric, java := Generate("resourcegen/schematic/schematic.json", converter, defaults, states)
	d.Write("schematic_id_meta_to_bedrock_hash.bin", numeric)
	d.Write("schematic_id_meta_to_java_block.json.gz", java)
}
