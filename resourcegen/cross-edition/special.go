package crossedition

import (
	"strings"

	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
)

// javaSpecialMapping 解释墙与悬挂告示牌，并核对结果属于目标 Bedrock 全集。
func javaSpecialMapping(target *blockconv.HashToBlock[uint32, ir.IRBlock], defaults *blockconv.CanonBlock[ir.IRBlock], java ir.IRBlock) (ir.IRBlock, bool) {
	var result ir.IRBlock
	if strings.HasSuffix(java.NameWithNameSpace(), "_wall") {
		canonical, ok := defaults.Convert(java)
		if !ok {
			return "", false
		}
		props := canonical.States().Update(javaWallProperty)
		result = ir.IRBlock(canonical.NameWithNameSpace() + " " + string(props))
	} else {
		var ok bool
		result, ok = javaHangingSign(java)
		if !ok {
			return "", false
		}
	}
	if !target.Has(result.Hash()) {
		return "", false
	}
	return result, true
}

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
