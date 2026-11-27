package candidates

import (
	"fmt"
	"neomega-blocks/ir"
)

// FixOutput 将历史 Universal 表达整理为可查目标全集的状态。
func FixOutput(in ir.IRBlock) ir.IRBlock {
	var err error
	var outBlock ir.IRBlock
	switch in.ShortName() {
	case "stone_slab", "stone_slab2", "stone_slab3", "stone_slab4", "wooden_slab":
		in = ir.IRBlock(fmt.Sprintf("%v %v", in.NameWithNameSpace(), in.States().Update(func(s string, a any) (string, any) {
			if s == "stone_slab_type" {
				s = "material"
			}
			if s == "material" && a == "stone" {
				return "material", "stone_brick"
			}
			return s, a
		})))
		material, ok := in.States().Get("material")
		if ok {
			outBlock, err = ir.NewIRBlockFromGo(
				fmt.Sprintf("minecraft:%v_slab", material),
				map[string]any{"minecraft:vertical_half": in.States().GetDefault("type", "bottom")},
			)
		}
	case "carpet":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_carpet", in.States().GetDefault("color", "")),
			nil,
		)
	case "double_wooden_slab", "double_stone_slab", "double_stone_slab2", "double_stone_slab3", "double_stone_slab4":
		in = ir.IRBlock(fmt.Sprintf("%v %v", in.NameWithNameSpace(), in.States().Update(func(s string, a any) (string, any) {
			if s == "material" {
				switch a {
				case "stone":
					return "material", "stone_brick"
				case "smooth_stone_block":
					return "material", "smooth_stone"
				default:
					return s, a
				}

			}
			return s, a
		})))
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_double_slab", in.States().GetDefault("material", "")),
			nil,
		)

	case "stained_glass":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_stained_glass", in.States().GetDefault("color", "")),
			nil,
		)
	case "stained_glass_pane":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_stained_glass_pane", in.States().GetDefault("color", "")),
			nil,
		)
	case "stained_hardened_clay":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_terracotta", in.States().GetDefault("color", "")),
			nil,
		)
	case "leaves", "leaves2":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_leaves", in.States().GetDefault("material", "")),
			nil,
		)
	case "planks":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_planks", in.States().GetDefault("material", "")),
			nil,
		)
	case "log", "log2":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_log", in.States().GetDefault("material", "")),
			nil,
		)
	case "fence":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_fence", in.States().GetDefault("material", "oak")),
			nil,
		)
	case "stonebrick":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_stone_bricks", in.States().GetDefault("variant", "")),
			nil,
		)
		if outBlock == "minecraft:normal_stone_bricks []" {
			outBlock = ir.IRBlock("minecraft:stone_bricks []")
		}
	case "yellow_flower":
		outBlock = ir.IRBlock("minecraft:dandelion []")
	case "shulker_box":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_shulker_box", in.States().GetDefault("color", "")),
			nil,
		)
	case "silver_shulker_box":
		outBlock = ir.IRBlock("minecraft:light_gray_shulker_box []")
	case "coral_fan_hang", "coral_fan_hang2", "coral_fan_hang3":
		if in.States().GetDefault("dead", "false") == "false" {
			outBlock, err = ir.NewIRBlockFromGo(
				fmt.Sprintf("minecraft:%v_coral_fan", in.States().GetDefault("coral_type", "")),
				nil,
			)
		} else {
			outBlock, err = ir.NewIRBlockFromGo(
				fmt.Sprintf("minecraft:dead_%v_coral_fan", in.States().GetDefault("coral_type", "")),
				nil,
			)
		}
	case "coral_fan":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_coral_fan", in.States().GetDefault("coral_type", "")),
			nil,
		)
	case "coral_fan_dead":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:dead_%v_coral_fan", in.States().GetDefault("coral_type", "")),
			nil,
		)
	case "coral":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_coral", in.States().GetDefault("coral_type", "")),
			nil,
		)
	case "coral_block":
		if in.States().GetDefault("dead", "false") == "false" {
			outBlock, err = ir.NewIRBlockFromGo(
				fmt.Sprintf("minecraft:%v_coral_block", in.States().GetDefault("coral_type", "")),
				nil,
			)
		} else {
			outBlock, err = ir.NewIRBlockFromGo(
				fmt.Sprintf("minecraft:dead_%v_coral_block", in.States().GetDefault("coral_type", "")),
				nil,
			)
		}
	case "wool":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_wool", in.States().GetDefault("color", "")),
			nil,
		)

	case "concretePowder":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_concrete_powder", in.States().GetDefault("color", "")),
			nil,
		)
	case "concrete_powder":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_concrete_powder", in.States().GetDefault("color", "")),
			nil,
		)
	case "concrete":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v_concrete", in.States().GetDefault("color", "")),
			nil,
		)
	case "tallgrass":
		if in.States().GetDefault("plant_type", "") == "grass" {
			outBlock, err = ir.NewIRBlockFromGo(
				"minecraft:tall_grass",
				map[string]any{},
			)
		} else {
			outBlock, err = ir.NewIRBlockFromGo(
				"minecraft:large_fern",
				map[string]any{},
			)
		}
	case "skull":
		outBlock, err = ir.NewIRBlockFromGo(
			"minecraft:skeleton_skull",
			nil,
		)
	case "double_plant", "red_flower":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:%v", in.States().GetDefault("plant_type", "")),
			nil,
		)
	case "monster_egg":
		outBlock, err = ir.NewIRBlockFromGo(
			fmt.Sprintf("minecraft:infested_%v", in.States().GetDefault("material", "")),
			nil,
		)
	case "bell":
		in = ir.IRBlock(fmt.Sprintf("%v %v", in.NameWithNameSpace(), in.States().Update(func(s string, a any) (string, any) {
			if s == "attachment" {
				switch a {
				case "double_wall":
					return s, "multiple"
				case "single_wall":
					return s, "side"
				case "ceiling":
					return s, "hanging"
				case "floor":
					return s, "standing"
				}

			}
			return s, a
		})))
	case "tripWire":
		outBlock = ir.IRBlock(fmt.Sprintf("minecraft:trip_wire %v", in.States()))
	case "tripwire":
		outBlock = ir.IRBlock(fmt.Sprintf("minecraft:trip_wire %v", in.States()))
	case "piston_extension":
		outBlock = ir.IRBlock(fmt.Sprintf("minecraft:air %v", in.States()))
	case "pistonArmCollision":
		outBlock = ir.IRBlock(fmt.Sprintf("minecraft:piston_arm_collision %v", in.States().Update(func(s string, a any) (string, any) {
			if s == "facing" {
				switch a {
				case "east":
					return "facing_direction", int32(5)
				case "west":
					return "facing_direction", int32(4)
				case "south":
					return "facing_direction", int32(3)
				case "north":
					return "facing_direction", int32(2)
				case "up":
					return "facing_direction", int32(1)
				case "down":
					return "facing_direction", int32(0)
				}
			}
			return s, a
		})))
	}
	if err != nil {
		panic(err)
	}
	if outBlock != "" {
		return outBlock
	}
	return in
}
