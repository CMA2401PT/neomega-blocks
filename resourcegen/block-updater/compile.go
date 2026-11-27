package blockupdater

import (
	"neomega-blocks/resourcegen"
	"path/filepath"
)

// CompileBedrock 复用目标全集与默认属性，保留同侧升级中需要查表的旧状态。
func CompileBedrock(d resourcegen.Directories) {
	history := Generate(filepath.Join(d.Work, "fan_in_bedrock.mapping"), d.BedrockTarget(), d.Defaults("bedrock_default_properties.json"))
	d.Write("bedrock_block_upgrades.bin", history)
}
