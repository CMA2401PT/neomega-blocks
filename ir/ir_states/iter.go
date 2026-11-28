package ir_states

import (
	"strconv"
	"strings"
)

// KeyValueStrings iterates key/value pairs in IRStates and supports:
// for k, v := range s.KeyValueStrings() { ... }
// key is returned without quotes; value is returned exactly as in IRStates.
func KeyValueStrings(states string) func(func(string, string) bool) {
	return func(yield func(string, string) bool) {
		if len(states) < 2 || states[0] != '[' || states[len(states)-1] != ']' {
			return
		}
		if states == "[]" {
			return
		}

		i := 1
		last := len(states) - 1
		for {
			for i < last && isIRStateWS(states[i]) {
				i++
			}
			if i >= last || states[i] != '"' {
				return
			}
			keyStart := i + 1
			i = keyStart
			for i < last && states[i] != '"' {
				i++
			}
			if i >= last {
				return
			}
			keyEnd := i
			i++

			for i < last && isIRStateWS(states[i]) {
				i++
			}
			if i >= last || states[i] != '=' {
				return
			}
			i++
			for i < last && isIRStateWS(states[i]) {
				i++
			}
			if i >= len(states) {
				return
			}

			valStart := i
			if states[i] == '"' {
				i++
				for i < last {
					if states[i] == '\\' {
						i += 2
						continue
					}
					if states[i] == '"' {
						break
					}
					i++
				}
				if i >= last || states[i] != '"' {
					return
				}
				i++
			} else {
				for i < last && states[i] != ',' && states[i] != ']' {
					i++
				}
				if valStart == i {
					return
				}
			}
			valEnd := i

			if !yield(states[keyStart:keyEnd], states[valStart:valEnd]) {
				return
			}

			for i < last && isIRStateWS(states[i]) {
				i++
			}
			if i >= len(states) {
				return
			}
			switch states[i] {
			case ',':
				i++
				continue
			case ']':
				return
			default:
				return
			}
		}
	}
}

func KeyValues(states string) func(func(string, any) bool) {
	return func(yield func(string, any) bool) {
		for key, raw := range KeyValueStrings(states) {
			value, ok := decodeStateValue(raw)
			if !ok || !yield(key, value) {
				return
			}
		}
	}
}

// decodeStateValue 解释一个属性值，保留 NBT 字节、整数和字符串的类型区别。
func decodeStateValue(raw string) (any, bool) {
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		v, err := strconv.Unquote(raw)
		if err != nil {
			return nil, false
		}
		return v, true
	}
	token := strings.TrimSpace(raw)
	switch token {
	case "true":
		return int8(1), true
	case "false":
		return int8(0), true
	default:
		n, err := strconv.ParseInt(token, 10, 32)
		if err != nil {
			return nil, false
		}
		return int32(n), true
	}
}

// 常见属性值在解码后重新编码，仍是完全相同的字节。其余写法交给标准库处理。
func simpleLiteral(raw string) bool {
	switch {
	case len(raw) == 1:
		return raw[0] >= '0' && raw[0] <= '9'
	case raw == "true" || raw == "false":
		return true
	case len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"':
		return plainQuotedContent(raw[1 : len(raw)-1])
	default:
		return false
	}
}

// 普通可打印 ASCII 可以原样放进双引号；其他字符由 strconv 决定如何转义。
func plainQuotedContent(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < ' ' || s[i] > '~' || s[i] == '"' || s[i] == '\\' {
			return false
		}
	}
	return true
}
