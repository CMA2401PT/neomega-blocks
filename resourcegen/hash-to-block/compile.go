package hashtoblock

import (
	"neomega-blocks/resourcegen"
	"path/filepath"
)

// CompileBedrock 保留原始 NBT 属性类型，由目标版本的完整状态计算网络哈希。
func CompileBedrock(d resourcegen.Directories) {
	states := ReadStates(filepath.Join(d.Work, "bedrock_states.list"))
	d.Write("bedrock_hash_to_block.bin", Generate(states))
}

// CompileJava 将同一次导出的 Java 单层全集编译为严格查询表。
func CompileJava(d resourcegen.Directories) {
	states := ReadStates(filepath.Join(d.Out, "java_states.list"))
	d.Write("java_hash_to_block.bin", Generate(states))
}
