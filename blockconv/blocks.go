// Package blockconv 使用调用方选择的方块表查询状态和升级旧方块。同一进程可同时打开多个版本。
package blockconv

import (
	"encoding/json"
	"fmt"
	"iter"
	"maps"
	"slices"

	"neomega-blocks/ir"
	names "neomega-blocks/storage/blocks-name"
	"neomega-blocks/storage/num_lookup"
)

// HashToBlock 在一侧的目标状态全集中按哈希查找方块。
type HashToBlock[H ~uint32, B ~string] struct {
	blocks map[H]B
}

// NewHashToBlock 把紧凑名称表展开一次，后续查询直接返回已构造的方块字符串。
func NewHashToBlock[H ~uint32, B ~string](data []byte) (*HashToBlock[H, B], error) {
	blocks, err := decodeIndex(func() map[H]B {
		return names.LoadBlockMap[uint16, H](data, func(block ir.IRBlock, _ uint16) B { return B(block) })
	})
	if err != nil {
		return nil, err
	}
	return &HashToBlock[H, B]{blocks: blocks}, nil
}

// 数字映射在打开时展开，旧状态升级、跨侧转换和原理图解码共用同一条路径。
func loadNumericMapping[H ~uint32](data []byte) (map[H]H, error) {
	return decodeIndex(func() map[H]H { return num_lookup.LoadNumMap[H, H](data) })
}

// 存储层的旧解码器通过 panic 报告格式错误，公开构造函数把它交还给资源提供方。
func decodeIndex[T any](load func() T) (value T, err error) {
	defer func() {
		if failure := recover(); failure != nil {
			err = fmt.Errorf("方块索引解码失败：%v", failure)
		}
	}()
	return load(), nil
}

func (t *HashToBlock[H, B]) Has(hash H) bool {
	_, ok := t.blocks[hash]
	return ok
}
func (t *HashToBlock[H, B]) ConvertStrict(hash H) (B, bool) {
	block, ok := t.blocks[hash]
	return block, ok
}

// All 按紧凑表原有的哈希升序枚举方块，只在需要遍历时排序。
func (t *HashToBlock[H, B]) All() iter.Seq2[H, B] {
	return func(yield func(H, B) bool) {
		for _, hash := range slices.Sorted(maps.Keys(t.blocks)) {
			if !yield(hash, t.blocks[hash]) {
				return
			}
		}
	}
}

// CanonBlock 按名字查询目标属性，补齐默认值并去掉多余属性。
type CanonBlock[B ~string] struct{ defaults map[string]ir.IRStates }

func NewCanonBlock[B ~string](data []byte) (*CanonBlock[B], error) {
	var defaults map[string]ir.IRStates
	if err := json.Unmarshal(data, &defaults); err != nil {
		return nil, err
	}
	return &CanonBlock[B]{defaults: defaults}, nil
}

func (t *CanonBlock[B]) Convert(input B) (B, bool) {
	block := ir.IRBlock(input).Tidy()
	name := block.NameWithNameSpace()
	defaults, ok := t.defaults[name]
	if !ok {
		return B(block), false
	}
	return B(name + " " + string(block.States().Canon(defaults))), true
}

// BlockUpdater 以同侧的目标全集、默认属性和历史映射解释旧状态。
type BlockUpdater[H ~uint32, B ~string] struct {
	target  *HashToBlock[H, B]
	canon   *CanonBlock[B]
	history map[H]H
}

func NewBlockUpdater[H ~uint32, B ~string](data []byte, target *HashToBlock[H, B], canon *CanonBlock[B]) (*BlockUpdater[H, B], error) {
	history, err := loadNumericMapping[H](data)
	if err != nil {
		return nil, err
	}
	return &BlockUpdater[H, B]{target: target, canon: canon, history: history}, nil
}

// Convert 接受已整理的输入。先查原始属性，因为 Canon 可能会删去区分旧方块的键。
func (t *BlockUpdater[H, B]) Convert(block B) (B, bool) {
	hash := H(ir.IRBlock(block).Hash())
	if target, ok := t.target.ConvertStrict(hash); ok {
		return target, true
	}
	if mapped, ok := t.history[hash]; ok {
		if target, ok := t.target.ConvertStrict(mapped); ok {
			return target, true
		}
		panic(fmt.Errorf("历史映射 %s 指向目标表中缺失的哈希 %d", block, mapped))
	}
	if canonical, ok := t.canon.Convert(block); ok {
		if target, found := t.target.ConvertStrict(H(ir.IRBlock(canonical).Hash())); found {
			return target, true
		}
	}
	return "minecraft:unknown []", false
}
