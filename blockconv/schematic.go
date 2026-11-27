package blockconv

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"neomega-blocks/ir"
	"neomega-blocks/storage/num_lookup"
	"strconv"
	"strings"
)

// SchematicJava 直接解释旧 Java 原理图中的编号，保留 Java 独有属性。
type SchematicJava map[uint32]ir.IRBlock

func NewSchematicJava(schematicJavaData []byte) (SchematicJava, error) {
	reader, err := gzip.NewReader(bytes.NewReader(schematicJavaData))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	var states map[string]string
	if err = json.NewDecoder(reader).Decode(&states); err != nil {
		return nil, err
	}
	result := make(map[uint32]ir.IRBlock, len(states))
	for entry, state := range states {
		idText, metaText, _ := strings.Cut(entry, ":")
		id, err := strconv.ParseUint(idText, 10, 16)
		if err != nil {
			return nil, err
		}
		meta, err := strconv.ParseUint(metaText, 10, 16)
		if err != nil {
			return nil, err
		}
		result[schematicKey(uint16(id), uint16(meta))] = ir.IRBlock(state).Tidy()
	}
	return result, nil
}

// schematicKey 把数字 ID 和 meta 打包成映射的键：高 16 位是 ID，低 16 位是 meta。
func schematicKey(id, meta uint16) uint32 {
	return uint32(id)<<16 | uint32(meta)
}

// SchematicToJava 把旧原理图的数字 ID 与 meta 直接转成 Java 状态；表里没有时返回 false。
func (s SchematicJava) SchematicToJava(id, meta uint16) (ir.IRBlock, bool) {
	state, ok := s[schematicKey(id, meta)]
	return state, ok
}

// SchematicBedrock 通过目标全集解释旧编号对应的 Bedrock 哈希。
type SchematicBedrock struct {
	target *HashToBlock[uint32, ir.IRBlock]
	index  num_lookup.TwoLayerNumMap[uint32, uint32]
}

func NewSchematicBedrock(data []byte, target *HashToBlock[uint32, ir.IRBlock]) (*SchematicBedrock, error) {
	index, err := decodeIndex(func() num_lookup.TwoLayerNumMap[uint32, uint32] {
		return num_lookup.LoadTwoLayerNumMap[uint32, uint32](data)
	})
	if err != nil {
		return nil, err
	}
	return &SchematicBedrock{target, index}, nil
}
func (c *SchematicBedrock) ConvertFromSchematic(schematicID, schematicMeta uint16) (ir.IRBlock, bool) {

	schematicHash := uint32(schematicID)<<16 | uint32(schematicMeta)
	outHash, ok := c.index.Get(schematicHash)
	if !ok {
		return "minecraft:unknown []", false
	}
	outBlock, ok := c.target.ConvertStrict(outHash)
	if ok {
		return outBlock, true
	}
	panic(fmt.Errorf("Schematic %v,%v->%v(hash)-> block fail, should not happen as outHash exist", schematicID, schematicMeta, outHash))
}
