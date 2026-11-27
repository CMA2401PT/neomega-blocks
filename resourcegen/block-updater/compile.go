package blockupdater

import (
	"neomega-blocks/resourcegen"
	"path/filepath"
)

// CompileBedrock 复用目标全集与默认属性，保留同侧升级中需要查表的旧状态。
func CompileBedrock(d resourcegen.Directories) {
	history := Generate(filepath.Join(d.Work, "fan_in_bedrock.mapping"), d.BedrockTarget(), d.Defaults("1_bedrock_default_props.bin"))
	d.Write("2_bedrock_fan_in.bin", history)
}
