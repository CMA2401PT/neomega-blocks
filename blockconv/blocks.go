// Package blockconv 使用调用方选择的方块表查询状态和升级旧方块。同一进程可同时打开多个版本。
package blockconv

import (
	"encoding/json"
	"fmt"
	"iter"
	"neomega-blocks/ir"
	names "neomega-blocks/storage/blocks-name"
	"neomega-blocks/storage/num_lookup"
)

// HashToBlock 在一侧的目标状态全集中按哈希查找方块。
type HashToBlock[H ~uint32, B ~string] struct {
	names *names.BlockNameStorage[uint16]
}

// NewHashToBlock 打开紧凑名称表。底层索引共享 data，打开后须保持字节只读。
func NewHashToBlock[H ~uint32, B ~string](data []byte) (*HashToBlock[H, B], error) {
	storage, err := decodeIndex(func() *names.BlockNameStorage[uint16] { return names.LoadBlockNameStorage[uint16](data) })
	if err != nil {
		return nil, err
	}
	return &HashToBlock[H, B]{names: storage}, nil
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

func (t *HashToBlock[H, B]) Has(hash H) bool { return t.names.Has(names.BlockHash(hash)) }
func (t *HashToBlock[H, B]) ConvertStrict(hash H) (B, bool) {
	block, ok := t.names.Get(names.BlockHash(hash))
	return B(block), ok
}

// All 枚举本表包含的方块，保留生成时使用的哈希。
func (t *HashToBlock[H, B]) All() iter.Seq2[H, B] {
	return func(yield func(H, B) bool) {
		for hash := range t.names.NumLookup.All() {
			b, _ := t.names.Get(hash)
			if !yield(H(hash), B(b)) {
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
	history num_lookup.TwoLayerNumMap[H, H]
}

func NewBlockUpdater[H ~uint32, B ~string](data []byte, target *HashToBlock[H, B], canon *CanonBlock[B]) (*BlockUpdater[H, B], error) {
	history, err := decodeIndex(func() num_lookup.TwoLayerNumMap[H, H] { return num_lookup.LoadTwoLayerNumMap[H, H](data) })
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
	if mapped, ok := t.history.Get(hash); ok {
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
