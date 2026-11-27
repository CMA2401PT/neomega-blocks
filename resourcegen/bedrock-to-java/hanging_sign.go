package bedrocktojava

import (
	"fmt"
	"strings"

	"neomega-blocks/ir"
)

func intToFacing4(direction any) string {
	switch direction {
	case int32(5):
		return "east"
	case int32(4):
		return "west"
	case int32(3):
		return "south"
	default:
		return "north"
	}
}

func bedrockHangingSign(bedrockBlock ir.IRBlock) (ir.IRBlock, bool) {
	if strings.HasSuffix(bedrockBlock.ShortName(), "_hanging_sign") {
		// 其关键在于，有一个 hanging bit，决定其究竟是哪一种 java block
		bedrockStates := bedrockBlock.States()
		signMaterial := strings.TrimSuffix(bedrockBlock.ShortName(), "_hanging_sign")
		if bedrockStates.CheckKey("hanging", true) {
			// ground_sign_direction -> "rotation" attached_bit->"true"/"false"
			rotation := bedrockStates.GetDefault("ground_sign_direction", int32(0))
			attachStr := "false"
			if bedrockStates.CheckKey("attached_bit", true) {
				attachStr = "true"
			}
			return ir.IRBlock(fmt.Sprintf(`minecraft:%v_hanging_sign ["attached"="%v","rotation"="%v"]`, signMaterial, attachStr, rotation)), true
		} else {
			// wall
			facingInt := bedrockStates.GetDefault("facing_direction", int32(2))
			return ir.IRBlock(fmt.Sprintf(`minecraft:%v_wall_hanging_sign ["facing"="%v"]`, signMaterial, intToFacing4(facingInt))), true
		}
	}
	return bedrockBlock, false
}
