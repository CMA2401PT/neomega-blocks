package blockconv_test

import (
	"slices"
	"testing"

	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
	hashtoblock "neomega-blocks/resourcegen/hash-to-block"
	names "neomega-blocks/storage/blocks-name"
	aux "neomega-blocks/storage/legacy-aux"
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

// 紧凑表允许指定哈希，且不同哈希可以指向同一叶子。展开后应保留两条记录和历史 aux。
func TestExpandedHashAliases(t *testing.T) {
	const block ir.IRBlock = "minecraft:stone []"
	storage := names.NewBlockNameStorage[uint16]()
	storage.SetWithSpecificHash(block, 42)
	storage.SetWithSpecificHash(block, 7)
	storage.SetExtraValue(42, 3)
	data := storage.Dump()
	target, err := blockconv.NewHashToBlock[uint32, ir.IRBlock](data)
	if err != nil {
		t.Fatal(err)
	}
	history, err := blockconv.NewLegacyPalette(aux.Index{"minecraft:stone": {0, 0, 0, 7}}.Dump(), data)
	if err != nil {
		t.Fatal(err)
	}
	clear(data)
	var keys []uint32
	for key, state := range target.All() {
		keys = append(keys, key)
		if state != block || !target.Has(key) {
			t.Fatal(key, state)
		}
		name, value, ok := history.BedrockHashToBlockData(key)
		if name != "minecraft:stone" || value != 3 || !ok {
			t.Fatal(key, name, value, ok)
		}
	}
	if !slices.Equal(keys, []uint32{7, 42}) {
		t.Fatal(keys)
	}
	if got, ok := history.BedrockDataValueToBlock("stone", 3); !ok || got != block {
		t.Fatal(got, ok)
	}
	if got, ok := target.ConvertStrict(block.Hash()); ok || got != "" {
		t.Fatal(got, ok)
	}
}

// 历史与原生反查遇到同一键时，原生身份优先；升级查询仍使用历史映射的目标。
func TestWaterloggedIndexPrecedence(t *testing.T) {
	const source ir.IRBlock = "minecraft:old []"
	const target ir.IRBlock = "minecraft:new []"
	states := blockconv.NewWaterloggedStates([]byte(source), []byte(string(source)+"#"+string(target)))
	if got, ok := states.HashToBlock(source.Hash()); !ok || got != source {
		t.Fatal(got, ok)
	}
	if got, ok := states.NormalizeSingleLayer(source); !ok || got != target {
		t.Fatal(got, ok)
	}
}
