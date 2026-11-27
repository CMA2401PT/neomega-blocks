package blockconv

import (
	"neomega-blocks/ir"
	blocks_name "neomega-blocks/storage/blocks-name"
	aux "neomega-blocks/storage/legacy-aux"
	"strings"
)

// LegacyPalette 单独解释历史物品变体，保留当时的状态与网络哈希。
type LegacyPalette struct {
	blocks *blocks_name.BlockNameStorage[uint16]
	byName map[string][]uint32
}

func NewLegacyPalette(names, blocks []byte) (*LegacyPalette, error) {
	byName, err := aux.Decode(names)
	if err != nil {
		return nil, err
	}
	storage, err := decodeIndex(func() *blocks_name.BlockNameStorage[uint16] { return blocks_name.LoadBlockNameStorage[uint16](blocks) })
	if err != nil {
		return nil, err
	}
	return &LegacyPalette{storage, byName}, nil
}

// BedrockHashToBlockData 查询历史 palette 中的名称与 data value。
func (t *LegacyPalette) BedrockHashToBlockData(hash uint32) (string, uint16, bool) {
	return t.blocks.GetExtraValue(blocks_name.BlockHash(hash))
}

// BedrockDataValueToHash 将 legacy data value 映射到 hash。
// name 若缺少 namespace 会自动加上 "minecraft:" 前缀。
// 当 value 越界或该位置 hash 为 0 时，返回 (0,false)。
func (t *LegacyPalette) BedrockDataValueToHash(name string, value uint32) (hash uint32, ok bool) {
	if name == "unknown" || name == "minecraft:unknown" {
		return ^uint32(1), true
	}
	if !strings.Contains(name, ":") {
		name = "minecraft:" + name
	}

	arr, ok := t.byName[name]
	if !ok {
		return 0, false
	}
	if int(value) >= len(arr) {
		return 0, false
	}
	hash = arr[value]
	if hash == 0 {
		return 0, false
	}
	return hash, true
}

// BedrockDataValueToBlock 将 legacy data value 映射到 IRBlock
// name 若缺少 namespace 会自动加上 "minecraft:" 前缀。
// 当 value 越界或该位置 hash 为 0 时，返回 minecraft:unknown [] false
func (t *LegacyPalette) BedrockDataValueToBlock(name string, value uint32) (block ir.IRBlock, ok bool) {
	if name == "unknown" || name == "minecraft:unknown" {
		return ir.IRBlock("minecraft:unknown []"), true
	}
	if !strings.Contains(name, ":") {
		name = "minecraft:" + name
	}
	hash, ok := t.BedrockDataValueToHash(name, value)
	if !ok {
		return ir.IRBlock("minecraft:unknown []"), false
	}
	return t.blocks.Get(blocks_name.BlockHash(hash))
}
