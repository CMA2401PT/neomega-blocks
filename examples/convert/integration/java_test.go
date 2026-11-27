package integration_test

import (
	"slices"
	"testing"

	"neomega-blocks/ir"
)

func TestBlockToHash(t *testing.T) {
	input := ir.IRBlock(`minecraft:oak_fence ["west"="false","south"="false","north"="true","east"="false"]`)
	want := ir.IRBlock(`minecraft:oak_fence ["east"="false","north"="true","south"="false","west"="false"]`)
	hash := input.Tidy().Hash()
	if hash != want.Hash() {
		t.Fatalf("hash = %d, want %d", hash, want.Hash())
	}
	if got, ok := waterlogged.HashToBlock(hash); !ok || got != want {
		t.Fatalf("round trip = (%q, %v), want %q", got, ok, want)
	}
}

func TestHashToBlock(t *testing.T) {
	want := ir.IRBlock(`minecraft:oak_fence ["east"="true","north"="false","south"="true","west"="false"]`)
	if got, ok := waterlogged.HashToBlock(want.Hash()); !ok || got != want {
		t.Fatalf("lookup = (%q, %v), want %q", got, ok, want)
	}
	if _, ok := waterlogged.HashToBlock(ir.IRBlock("minecraft:unknown []").Hash()); ok {
		t.Fatal("unknown hash should not be found")
	}
}

func TestBlockProperties(t *testing.T) {
	properties, ok := schema.BlockProperties("minecraft:oak_slab")
	if !ok {
		t.Fatal("oak_slab should be found")
	}
	property := properties["type"]
	if property.Default != `"bottom"` || !slices.Equal(property.Values, []string{`"top"`, `"bottom"`, `"double"`}) {
		t.Fatalf("type = %+v, want bottom default and top, bottom, double domain", property)
	}
	block := ir.IRBlock(`minecraft:oak_slab ["type"=` + property.Default + `]`)
	if got, ok := waterlogged.HashToBlock(block.Tidy().Hash()); !ok || got != block {
		t.Fatalf("default state lookup = (%q, %v), want %q", got, ok, block)
	}
	if properties, ok := schema.BlockProperties("air"); !ok || len(properties) != 0 {
		t.Fatalf("air properties = (%v, %v), want empty properties", properties, ok)
	}
	if _, ok := schema.BlockProperties("minecraft:unknown"); ok {
		t.Fatal("unknown block should not be found")
	}
}

func TestHashToBlockWaterlogged(t *testing.T) {
	for _, value := range []string{"true", "false"} {
		want := ir.IRBlock(`minecraft:oak_stairs ["facing"="north","half"="bottom","shape"="straight","waterlogged"="` + value + `"]`).Tidy()
		if got, ok := waterlogged.HashToBlock(want.Tidy().Hash()); !ok || got != want {
			t.Fatalf("lookup = (%q, %v), want %q", got, ok, want)
		}
	}
}

func TestNativeStates(t *testing.T) {
	count := 0
	for block := range waterlogged.NativeStates() {
		if !block.IsTidy() {
			t.Fatalf("state is not tidy: %q", block)
		}
		count++
	}
	if count != 22398 {
		t.Fatalf("state count = %d, want 22398", count)
	}
}

func TestLegacyStateCompatibility(t *testing.T) {
	// 历史完整状态直接按 PyMCTranslate 解释为目标状态，含水由独立层表达。
	for source, want := range map[ir.IRBlock]ir.IRBlock{
		`minecraft:chain ["axis"="y"]`:                                             `minecraft:iron_chain ["axis"="y"]`,
		`minecraft:creaking_heart ["active"="true","axis"="x","natural"="true"]`:   `minecraft:creaking_heart ["axis"="x","creaking_heart_state"="awake","natural"="true"]`,
		`minecraft:creaking_heart ["active"="false","axis"="z","natural"="false"]`: `minecraft:creaking_heart ["axis"="z","creaking_heart_state"="dormant","natural"="false"]`,
	} {
		if got, ok := waterlogged.NormalizeSingleLayer(source); !ok || got != want {
			t.Fatalf("%s → %s (%v)，期望 %s", source, got, ok, want)
		}
	}
	count := 0
	for range waterlogged.HistoricalMappings() {
		count++
	}
	if count != 2077 {
		t.Fatalf("兼容映射数 = %d，期望 2077", count)
	}
}

func TestTargetBlockProperties(t *testing.T) {
	// 浏览、fixer 与转换中心共用目标属性域。
	properties, ok := schema.BlockProperties("minecraft:copper_chest")
	if !ok || properties["facing"].Default != `"north"` {
		t.Fatalf("copper_chest 属性 = %v (%v)", properties, ok)
	}
	if _, exists := properties["waterlogged"]; exists {
		t.Fatal("单层属性域不应包含 waterlogged")
	}
}
