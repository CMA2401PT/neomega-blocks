package bedrocktojava

import (
	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
	"neomega-blocks/resourcegen"
	hash "neomega-blocks/resourcegen/hash-to-block"
	"path/filepath"
)

// Compile 将 Bedrock 输入映射到目标 Java 方块哈希。
func Compile(d resourcegen.Directories) {
	target := resourcegen.Must(blockconv.NewHashToBlock[uint32, ir.IRBlock](d.Read("java_hash_to_block.bin")))
	toJava := ToJava(
		filepath.Join(d.Work, "fan_out_java.mapping"),
		hash.ReadStates(filepath.Join(d.Work, "fan_out_java_allowed.list")),
		hash.ReadStates(filepath.Join(d.Work, "bedrock_states.list")),
		d.Defaults("bedrock_default_properties.json"), target,
	)
	d.Write("bedrock_hash_to_java_hash.bin", toJava)
}
