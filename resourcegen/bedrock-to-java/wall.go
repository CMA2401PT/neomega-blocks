package bedrocktojava

import (
	"strings"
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
