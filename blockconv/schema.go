package blockconv

import (
	"strings"
)

type Property struct {
	// 保留 SNBT 文本的引号，以便直接拼入 IRStates。
	Default string
	Values  []string
}

// Schema 保存一个目标版本的属性域与默认值。
type Schema map[string]map[string]Property

// NewSchema 从生成器写出的属性列表构造索引。
func NewSchema(data []byte) Schema {
	blocks := make(map[string]map[string]Property)
	for line := range strings.Lines(string(data)) {
		fields := strings.Split(strings.TrimSpace(line), "\t")
		properties := make(map[string]Property, len(fields)-1)
		for _, field := range fields[1:] {
			name, spec, _ := strings.Cut(field, "=")
			defaultValue, domain, _ := strings.Cut(spec, "|")
			properties[name] = Property{
				Default: defaultValue,
				Values:  strings.Split(domain, ","),
			}
		}
		blocks[fields[0]] = properties
	}
	return blocks
}

func (s Schema) BlockProperties(name string) (map[string]Property, bool) {
	// 返回的属性表和取值切片共享缓存，调用方只读使用。
	if !strings.Contains(name, ":") {
		name = "minecraft:" + name
	}
	properties, ok := s[name]
	return properties, ok
}
