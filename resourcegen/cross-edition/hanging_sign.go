package crossedition

import (
	"fmt"
	"strconv"
	"strings"

	"neomega-blocks/ir"
)

func facingToInt(facing any) int32 {
	switch facing {
	case "east":
		return int32(5)
	case "west":
		return int32(4)
	case "south":
		return int32(3)
	case "north":
		return int32(2)
	case "up":
		return int32(1)
	case "down":
		return int32(0)
	default:
		return int32(0)
	}
}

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

func javaHangingSign(javaBlock ir.IRBlock) (ir.IRBlock, bool) {
	if strings.HasSuffix(javaBlock.ShortName(), "_wall_hanging_sign") {
		states := javaBlock.States()
		signMaterial := strings.TrimSuffix(javaBlock.ShortName(), "_wall_hanging_sign")
		out, err := ir.NewIRBlockFromGo(
			fmt.Sprintf(`minecraft:%v_hanging_sign`, signMaterial),
			map[string]any{
				"hanging":               false,
				"attached_bit":          states.CheckKey("attached", "true"),
				"ground_sign_direction": int32(0),
				"facing_direction":      facingToInt(states.GetDefault("facing", "north")),
			},
		)
		if err == nil {
			return out, true
		}
	} else if strings.HasSuffix(javaBlock.ShortName(), "_hanging_sign") {
		states := javaBlock.States()
		signMaterial := strings.TrimSuffix(javaBlock.ShortName(), "_hanging_sign")
		rotation := states.GetDefault("rotation", "0")
		rotationS, ok := rotation.(string)
		if !ok {
			rotationS = "0"
		}
		ret, _ := strconv.Atoi(rotationS)
		out, err := ir.NewIRBlockFromGo(
			fmt.Sprintf(`minecraft:%v_hanging_sign`, signMaterial),
			map[string]any{
				"hanging":               true,
				"attached_bit":          states.CheckKey("attached", "true"),
				"ground_sign_direction": int32(ret),
				"facing_direction":      int32(0),
			},
		)
		if err == nil {
			return out, true
		}
	}
	return javaBlock, false
}
