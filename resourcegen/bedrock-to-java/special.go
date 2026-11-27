package bedrocktojava

import (
	"strings"

	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
)

// bedrockSpecialMapping 使用两侧共享的墙属性和告示牌朝向规则生成 Java 状态。
func bedrockSpecialMapping(defaults *blockconv.CanonBlock[ir.IRBlock], bedrock ir.IRBlock) (ir.IRBlock, bool) {
	if !strings.HasSuffix(bedrock.NameWithNameSpace(), "_wall") {
		return bedrockHangingSign(bedrock)
	}
	canonical, ok := defaults.Convert(bedrock)
	if !ok {
		return "", false
	}
	props := canonical.States().Update(bedrockWallProperty)
	return ir.IRBlock(canonical.NameWithNameSpace() + " " + string(props)), true
}
