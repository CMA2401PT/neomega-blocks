package legacyaux

import (
	"neomega-blocks/resourcegen"
)

// Compile 从原始调色板的 data value 建立历史 aux 的两个查询方向。
func Compile(d resourcegen.Directories) {
	names, blocks := Generate("resourcegen/legacy-aux/block_palette.json")
	d.Write("bedrock_legacy_name_aux_to_hash.bin", names)
	d.Write("bedrock_legacy_palette_by_hash.bin", blocks)
}
