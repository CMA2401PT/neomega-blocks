package blockconv_test

import (
	"testing"

	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
	hashtoblock "neomega-blocks/resourcegen/hash-to-block"
	"neomega-blocks/storage/num_lookup"
)

// 同一旧状态在两个目标版本里可以有不同含义，即使两个转换器交替使用也应保留各自的结果。
func TestIndependentUpdaters(t *testing.T) {
	type hash uint32
	type block string
	const old block = "minecraft:old []"
	build := func(want block) *blockconv.BlockUpdater[hash, block] {
		t.Helper()
		target, err := blockconv.NewHashToBlock[hash, block](hashtoblock.Generate([]ir.IRBlock{ir.IRBlock(want)}))
		if err != nil {
			t.Fatal(err)
		}
		canon, err := blockconv.NewCanonBlock[block]([]byte("{}"))
		if err != nil {
			t.Fatal(err)
		}
		history := num_lookup.NewTwoLayerNumMap[hash, hash]()
		history.Set(hash(ir.IRBlock(old).Hash()), hash(ir.IRBlock(want).Hash()))
		updater, err := blockconv.NewBlockUpdater(history.Dump(), target, canon)
		if err != nil {
			t.Fatal(err)
		}
		return updater
	}
	const first, second block = "minecraft:stone []", "minecraft:dirt []"
	a, b := build(first), build(second)
	for _, tc := range []struct {
		updater *blockconv.BlockUpdater[hash, block]
		want    block
	}{{a, first}, {b, second}, {a, first}} {
		if got, ok := tc.updater.Convert(old); !ok || got != tc.want {
			t.Fatalf("旧状态 %s 得到 %s，期望 %s", old, got, tc.want)
		}
	}
}
