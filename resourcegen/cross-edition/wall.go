package crossedition

import (
	"iter"
	"strings"

	"neomega-blocks/ir"
)

// bedrockWallProperty 把立柱位和各面连接高度写成 Java 属性。
func bedrockWallProperty(key string, value any) (string, any) {
	if key == "wall_post_bit" {
		vout := "false"
		vin, _ := value.(int8)
		if vin == 1 {
			vout = "true"
		}
		return "up", vout
	}
	outKey := strings.TrimPrefix(key, "wall_connection_type_")
	switch value {
	case "short":
		return outKey, "low"
	default:
		return outKey, value
	}
}

// javaWallProperty 同时识别旧版的布尔连接值与带高度的连接值。
func javaWallProperty(key string, value any) (string, any) {
	if key == "up" {
		return "wall_post_bit", value == `true`
	}
	switch value {
	case `false`:
		return "wall_connection_type_" + key, `none`
	case `true`, `low`:
		return "wall_connection_type_" + key, `short`
	default:
		return "wall_connection_type_" + key, value
	}
}

// wallSpellings 展开四个方向曾接受的等价写法。只展开完整现代状态，缺参由调用方的默认属性表补齐。
func wallSpellings(block ir.IRBlock) iter.Seq[ir.IRBlock] {
	return func(yield func(ir.IRBlock) bool) {
		if !strings.HasSuffix(block.ShortName(), "_wall") {
			return
		}
		initial := block.States()
		variants := []ir.IRStates{initial}
		for _, side := range []string{"north", "south", "east", "west"} {
			var aliases []string
			switch initial.GetDefault(side, "") {
			case "none":
				aliases = []string{"false"}
			case "low":
				aliases = []string{"short", "true"}
			case "tall":
			default:
				return
			}
			for _, state := range variants {
				for _, alias := range aliases {
					variants = append(variants, state.Set(side, alias))
				}
			}
		}
		for _, state := range variants[1:] {
			if !yield(ir.IRBlock(block.NameWithNameSpace() + " " + string(state))) {
				return
			}
		}
	}
}
