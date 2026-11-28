package ir_states

// Get looks up the first matched key in states and returns its typed value.
func Get(states string, key string) (value any, found bool) {
	for k, raw := range KeyValueStrings(states) {
		if k == key {
			return decodeStateValue(raw)
		}
		// 略过普通值；遇到不合法的前置属性时，仍和类型化遍历一样停止。
		if !simpleLiteral(raw) {
			if _, ok := decodeStateValue(raw); !ok {
				break
			}
		}
	}
	return nil, false
}
