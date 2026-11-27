package blockconv

import (
	"iter"
	"maps"
	"slices"
	"strings"

	"neomega-blocks/ir"
)

// WaterloggedStates 按哈希还原含水方块的原始状态，也可剥离水层并查找目标版本的干态。
type WaterloggedStates struct {
	full          []ir.IRBlock
	compatibility []StateMapping
	byHash        map[uint32]ir.IRBlock
	targets       map[uint32]ir.IRBlock
}

// NewWaterloggedStates 接收单层状态清单和历史状态映射，建立含水与干态的查询索引。
func NewWaterloggedStates(full, compatibility []byte) *WaterloggedStates {
	s := &WaterloggedStates{byHash: make(map[uint32]ir.IRBlock), targets: make(map[uint32]ir.IRBlock)}
	nativeHashes := make(map[uint32]ir.IRBlock)
	for line := range strings.Lines(string(full)) {
		b := ir.IRBlock(strings.TrimSpace(line)).Tidy()
		s.full = append(s.full, b)
		s.targets[b.Hash()] = b
		indexWaterloggedVariants(nativeHashes, b)
	}
	for line := range strings.Lines(string(compatibility)) {
		a, b, _ := strings.Cut(strings.TrimSpace(line), "#")
		source, target := ir.IRBlock(a).Tidy(), ir.IRBlock(b).Tidy()
		s.compatibility = append(s.compatibility, StateMapping{source, target})
		s.targets[source.Hash()] = target
		indexWaterloggedVariants(s.byHash, source)
	}
	// 历史状态之间保留后写值，目标版本的身份优先于历史身份。
	maps.Copy(s.byHash, nativeHashes)
	return s
}
func indexWaterloggedVariants(index map[uint32]ir.IRBlock, block ir.IRBlock) {
	index[block.Hash()] = block
	for _, value := range []string{"true", "false"} {
		properties := block.States().Set("waterlogged", value)
		variant := ir.IRBlock(block.NameWithNameSpace() + " " + string(properties)).Tidy()
		index[variant.Hash()] = variant
	}
}

// HashToBlock 还原输入的原始身份，包括显式写出的 waterlogged=true 或 false。
func (s *WaterloggedStates) HashToBlock(hash uint32) (ir.IRBlock, bool) {
	b, ok := s.byHash[hash]
	return b, ok
}

// NativeStates 枚举目标版本的单层方块，不混入历史输入。
func (s *WaterloggedStates) NativeStates() iter.Seq[ir.IRBlock] { return slices.Values(s.full) }

// HistoricalMappings 枚举旧写法到目标单层状态的映射。
func (s *WaterloggedStates) HistoricalMappings() iter.Seq[StateMapping] {
	return slices.Values(s.compatibility)
}

// SingleLayerInputs 枚举目标和历史输入的干态，供渲染器建立模型索引。
func (s *WaterloggedStates) SingleLayerInputs() iter.Seq[ir.IRBlock] {
	return func(yield func(ir.IRBlock) bool) {
		for _, b := range s.full {
			if !yield(b) {
				return
			}
		}
		for _, m := range s.compatibility {
			if !yield(m.Source) {
				return
			}
		}
	}
}

// NormalizeSingleLayer 去掉水层，再查询与该输入对应的目标状态。
func (s *WaterloggedStates) NormalizeSingleLayer(block ir.IRBlock) (ir.IRBlock, bool) {
	b := ir.IRBlock(block.NameWithNameSpace() + " " + string(block.States().Delete("waterlogged"))).Tidy()
	target, ok := s.targets[b.Hash()]
	return target, ok
}
