package blockconv

import (
	"neomega-blocks/ir"
	blocks_name "neomega-blocks/storage/blocks-name"
	aux "neomega-blocks/storage/legacy-aux"
	"strings"
)

type legacyBlock struct {
	block ir.IRBlock
	aux   uint16
}

// LegacyPalette 单独解释历史物品变体，保留当时的状态与网络哈希。
type LegacyPalette struct {
	blocks map[uint32]legacyBlock
	byName map[string][]uint32
}

func NewLegacyPalette(names, blocks []byte) (*LegacyPalette, error) {
	byName, err := aux.Decode(names)
	if err != nil {
		return nil, err
	}
	byHash, err := decodeIndex(func() map[uint32]legacyBlock {
		return blocks_name.LoadBlockMap[uint16, uint32](blocks, func(block ir.IRBlock, aux uint16) legacyBlock {
			return legacyBlock{block: block, aux: aux}
		})
	})
	if err != nil {
		return nil, err
	}
	return &LegacyPalette{blocks: byHash, byName: byName}, nil
}

// BedrockHashToBlockData 查询历史 palette 中的名称与 data value。
func (t *LegacyPalette) BedrockHashToBlockData(hash uint32) (string, uint16, bool) {
	entry, ok := t.blocks[hash]
	return entry.block.NameWithNameSpace(), entry.aux, ok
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
	hash, ok := t.BedrockDataValueToHash(name, value)
	if !ok {
		return ir.IRBlock("minecraft:unknown []"), false
	}
	entry, ok := t.blocks[hash]
	return entry.block, ok
}
