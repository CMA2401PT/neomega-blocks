package schematic

import (
	"neomega-blocks/blockconv"
	"neomega-blocks/resourcegen"
)

// Compile 将旧编号分别映射到 Java 单层状态和 Bedrock 目标集合。
func Compile(d resourcegen.Directories) {
	converter := resourcegen.Must(blockconv.NewCrossEdition(
		d.BedrockTarget(),
		d.Defaults("1_bedrock_default_props.bin"),
		d.Defaults("2_2_java_default_props.bin"),
		d.Read("2_3_java_fan_in.bin"),
		d.Read("3_to_java.bin"),
	))
	states := blockconv.NewWaterloggedStates(d.Read("java_states.list"), d.Read("java_compatibility.list"))
	numeric, java := Generate("resourcegen/schematic/schematic.json", converter, states)
	d.Write("6_schematic_fan_in.bin", numeric)
	d.Write("7_schematic_to_java.json.gz", java)
}
