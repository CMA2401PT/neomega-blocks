package integration_test

import (
	"testing"

	"neomega-blocks/ir"
	legacy "neomega-blocks/resourcegen/legacy-aux"
)

func TestBedrockPaletteSharedHashes(t *testing.T) {
	// 相同名称、状态与 NBT 类型应保留历史网络哈希；差异状态由正常转入规则解释。
	target := map[ir.IRBlock]uint32{}
	for hash, block := range bedrockTarget {
		target[block.Tidy()] = hash
	}
	shared := 0
	for _, block := range legacy.ReadBlocks("../../../resourcegen/legacy-aux/block_palette.json") {
		hash, exists := target[block.IRBlock.Tidy()]
		if !exists {
			continue
		}
		shared++
		if hash != block.NetworkID {
			t.Fatalf("%s: hash=%d，历史网络哈希=%d", block.IRBlock, hash, block.NetworkID)
		}
	}
	t.Logf("同写法状态=%d，网络哈希全部一致", shared)
	for _, block := range []ir.IRBlock{
		`minecraft:stone []`,
		`minecraft:bed ["direction"=0,"head_piece_bit"=false,"occupied_bit"=false]`,
		`minecraft:observer ["minecraft:facing_direction"="east","powered_bit"=true]`,
	} {
		if _, exists := target[block.Tidy()]; !exists {
			t.Fatal(block)
		}
	}
}

func TestLegacyPaletteDataValues(t *testing.T) {
	// legacy aux 按历史 palette 返回原状态，即使该状态不在最新 Bedrock 全集中。
	for _, block := range legacy.ReadBlocks("../../../resourcegen/legacy-aux/block_palette.json") {
		if block.Data < 0 {
			continue
		}
		got, ok := legacyPalette.BedrockDataValueToBlock(block.IRBlock.NameWithNameSpace(), uint32(block.Data))
		if !ok || got != block.IRBlock.Tidy() {
			t.Fatalf("%s:%d → %s (%v)，期望 %s", block.IRBlock.ShortName(), block.Data, got, ok, block.IRBlock)
		}
	}
}

// 网易调色板用 custom_appearance 标记工作台和熔炉的外观；同侧升级应保留方块及朝向。
func TestNetEaseAppearanceUsesVanillaState(t *testing.T) {
	for _, name := range []string{"crafting_table", "furnace", "lit_furnace"} {
		directions := []string{""}
		if name != "crafting_table" {
			directions = []string{"north", "east", "south", "west"}
		}
		for _, facing := range directions {
			props := map[string]any{}
			if facing != "" {
				props["minecraft:cardinal_direction"] = facing
			}
			want, err := ir.NewIRBlockFromGo("minecraft:"+name, props)
			if err != nil {
				t.Fatal(err)
			}
			for _, appearance := range []bool{false, true} {
				props["custom_appearance"] = appearance
				source, err := ir.NewIRBlockFromGo("minecraft:"+name, props)
				if err != nil {
					t.Fatal(err)
				}
				if got, ok := updater.Convert(source); !ok || got != want {
					t.Fatalf("%s → %s (%v)，期望 %s", source, got, ok, want)
				}
			}
		}
	}
	if _, found := bedrockTarget[ir.IRBlock("minecraft:micro_block []").Hash()]; found {
		t.Fatal("目标全集含有网易专有方块")
	}
}
