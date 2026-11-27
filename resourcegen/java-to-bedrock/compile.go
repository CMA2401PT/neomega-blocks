package javatobedrock

import (
	"neomega-blocks/resourcegen"
	"path/filepath"
)

// Compile 将 Java 输入映射到目标 Bedrock 方块哈希。
func Compile(d resourcegen.Directories) {
	bedrock := d.Defaults("bedrock_default_properties.json")
	fromJava := FromJava(
		filepath.Join(d.Work, "fan_in_java.mapping"),
		d.BedrockTarget(),
		bedrock,
		d.Defaults("java_default_properties.json"),
	)
	d.Write("java_hash_to_bedrock_hash.bin", fromJava)
}
