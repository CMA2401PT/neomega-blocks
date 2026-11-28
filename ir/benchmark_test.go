package ir_test

import (
	"testing"

	"neomega-blocks/ir"
	legacy "neomega-blocks/resourcegen/legacy-aux"
)

// BenchmarkPalette 按历史调色板轮流取样，每次计时只包含对一个方块的操作。
func BenchmarkPalette(b *testing.B) {
	type sample struct {
		block                     ir.IRBlock
		states, partial, defaults ir.IRStates
		lastKey                   string
	}
	var all, withProperties []sample
	defaults := map[string]ir.IRStates{}
	for _, entry := range legacy.ReadBlocks("../resourcegen/legacy-aux/block_palette.json") {
		block := entry.IRBlock
		name, states := block.NameWithNameSpace(), block.States()
		if _, exists := defaults[name]; !exists {
			defaults[name] = states
		}
		s := sample{block: block, states: states, defaults: defaults[name]}
		for key := range states.KeyValueStrings {
			s.lastKey = key
		}
		if s.lastKey != "" {
			// 留出一项，让补默认值的测量确实需要生成新状态。
			s.partial = states.Delete(s.lastKey)
			withProperties = append(withProperties, s)
		}
		all = append(all, s)
	}

	// 保留结果以模拟调用方实际使用返回值时的逃逸和分配。
	var block ir.IRBlock
	var states ir.IRStates
	var hash uint32
	var value any
	run := func(name string, inputs []sample, operation func(*sample)) {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				operation(&inputs[i])
				i++
				if i == len(inputs) {
					i = 0
				}
			}
		})
	}
	run("Tidy", all, func(s *sample) { block = s.block.Tidy() })
	run("Hash", all, func(s *sample) { hash = s.block.Hash() })
	run("GetLast", withProperties, func(s *sample) { value, _ = s.states.Get(s.lastKey) })
	run("GetMissing", all, func(s *sample) { value, _ = s.states.Get("waterlogged") })
	run("Set", all, func(s *sample) { states = s.states.Set("waterlogged", "true") })
	run("DeleteMissing", all, func(s *sample) { states = s.states.Delete("waterlogged") })
	run("CanonPartial", withProperties, func(s *sample) { states = s.partial.Canon(s.defaults) })
	b.Logf("最后一条样本的结果 %s / %d / %v / %s", block, hash, value, states)
}
