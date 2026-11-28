package ir_states

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

func Set(states string, key string, value any) string {
	if key == "" || !IsValid(states) {
		return states
	}

	rawValue, ok := encodeSetValue(value)
	if !ok {
		return states
	}

	entries := map[string]string{}
	collectCanonicalEntries(states, entries)
	entries[key] = rawValue
	return buildSortedStates(entries)
}

func Delete(states string, key string) string {
	if key == "" || !strings.Contains(states, key) || !IsValid(states) {
		return states
	}

	entries := map[string]string{}
	collectCanonicalEntries(states, entries)
	if _, found := entries[key]; !found {
		return states
	}
	delete(entries, key)
	return buildSortedStates(entries)
}

// 收集属性时保留已经规范的文本，重复键仍由最后一次出现的值覆盖。
func collectCanonicalEntries(states string, entries map[string]string) {
	for key, raw := range KeyValueStrings(states) {
		if !simpleLiteral(raw) {
			value, ok := decodeStateValue(raw)
			if !ok {
				break
			}
			raw, _ = encodeSetValue(value)
		}
		entries[key] = raw
	}
}

func buildSortedStates(entries map[string]string) string {
	if len(entries) == 0 {
		return "[]"
	}

	// 大多数方块只有几个属性，先在栈上收集键，更多属性由 append 扩容。
	var local [8]string
	keys := local[:0]
	size := 1
	for k, raw := range entries {
		size += len(k) + len(raw) + 4
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var builder strings.Builder
	builder.Grow(size)
	builder.WriteByte('[')
	for i, k := range keys {
		if i != 0 {
			builder.WriteByte(',')
		}
		if plainQuotedContent(k) {
			builder.WriteByte('"')
			builder.WriteString(k)
			builder.WriteByte('"')
		} else {
			builder.WriteString(strconv.Quote(k))
		}
		builder.WriteByte('=')
		builder.WriteString(entries[k])
	}
	builder.WriteByte(']')
	return builder.String()
}

func encodeSetValue(value any) (string, bool) {
	switch v := value.(type) {
	case string:
		return strconv.Quote(v), true
	case bool:
		if v {
			return "true", true
		}
		return "false", true
	case int8:
		if v == 0 {
			return "false", true
		}
		if v == 1 {
			return "true", true
		}
		return "", false
	case int32:
		return strconv.FormatInt(int64(v), 10), true
	case int:
		if v < math.MinInt32 || v > math.MaxInt32 {
			return "", false
		}
		return strconv.FormatInt(int64(v), 10), true
	case int16:
		return strconv.FormatInt(int64(v), 10), true
	case int64:
		if v < math.MinInt32 || v > math.MaxInt32 {
			return "", false
		}
		return strconv.FormatInt(v, 10), true
	case uint:
		if v > math.MaxInt32 {
			return "", false
		}
		return strconv.FormatUint(uint64(v), 10), true
	case uint16:
		return strconv.FormatUint(uint64(v), 10), true
	case uint32:
		if v > math.MaxInt32 {
			return "", false
		}
		return strconv.FormatUint(uint64(v), 10), true
	case uint64:
		if v > math.MaxInt32 {
			return "", false
		}
		return strconv.FormatUint(v, 10), true
	default:
		panic(fmt.Errorf("unknown value type %T:%v", value, value))
	}
}
