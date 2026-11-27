package crossedition

import (
	"neomega-blocks/resourcegen"
	hash "neomega-blocks/resourcegen/hash-to-block"
	"path/filepath"
)

// Compile 将两侧翻译规则编入不同的表，两个方向使用同一套目标状态与默认属性。
func Compile(d resourcegen.Directories) {
	bedrock := d.Defaults("1_bedrock_default_props.bin")
	fromJava := FromJava(
		filepath.Join(d.Work, "fan_in_java.mapping"),
		d.BedrockTarget(),
		bedrock,
		d.Defaults("2_2_java_default_props.bin"),
	)
	d.Write("2_3_java_fan_in.bin", fromJava)
	toJava := ToJava(
		filepath.Join(d.Work, "fan_out_java.mapping"),
		hash.ReadStates(filepath.Join(d.Work, "fan_out_java_allowed.list")),
		hash.ReadStates(filepath.Join(d.Work, "bedrock_states.list")),
		bedrock,
	)
	d.Write("3_to_java.bin", toJava)
}
