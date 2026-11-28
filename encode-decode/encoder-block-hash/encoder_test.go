package encoder_block_hash

import (
	nbt "neomega-nbt"
	decoder_go_object "neomega-nbt/decoder-go-object"
	decoder_shim "neomega-nbt/decoder-shim"
	"strings"
	"testing"
)

func TestHash(t *testing.T) {
	enc := NewEncoder()
	enc.WriteType(nbt.TagCompound)
	enc.WriteTag("")
	enc.WriteType(nbt.TagString)
	enc.WriteTag("name")
	enc.WriteTag("minecraft:cyan_terracotta")
	enc.WriteType(nbt.TagCompound)
	enc.WriteTag("states")

	enc.WriteEnd()
	enc.WriteEnd()
	if enc.Hash() != 973836165 {
		t.FailNow()
	}

	enc.Reset()
	decoder_go_object.HighLevelDecodeTo(
		map[string]any{
			"name":   "minecraft:cyan_terracotta",
			"states": map[string]any{},
		},
		decoder_shim.NewDecoderShim(enc),
		decoder_go_object.DecodeOption{
			SortMapKey: true,
		},
	)
	if enc.Hash() != 973836165 {
		t.FailNow()
	}

	enc.Reset()
	enc.WriteType(nbt.TagCompound)
	enc.WriteTag("")
	enc.WriteType(nbt.TagString)
	enc.WriteTag("name")
	enc.WriteTag("minecraft:polished_basalt")
	enc.WriteType(nbt.TagCompound)
	enc.WriteTag("states")
	enc.WriteType(nbt.TagString)
	enc.WriteTag("pillar_axis")
	enc.WriteString("y")
	enc.WriteEnd()
	enc.WriteEnd()
	if enc.Hash() != 2090385247 {
		t.FailNow()
	}

	enc.Reset()
	decoder_go_object.HighLevelDecodeTo(
		map[string]any{
			"name": "minecraft:polished_basalt",
			"states": map[string]any{
				"pillar_axis": "y",
			},
		},
		decoder_shim.NewDecoderShim(enc),
		decoder_go_object.DecodeOption{
			SortMapKey: true,
		},
	)
	if enc.Hash() != 2090385247 {
		t.FailNow()
	}

	enc.Reset()
	enc.WriteType(nbt.TagCompound)
	enc.WriteTag("")
	enc.WriteType(nbt.TagString)
	enc.WriteTag("name")
	enc.WriteTag("minecraft:warped_door")
	enc.WriteType(nbt.TagCompound)
	enc.WriteTag("states")
	enc.WriteType(nbt.TagInt)
	enc.WriteTag("direction")
	enc.WriteInt32(0)
	enc.WriteType(nbt.TagByte)
	enc.WriteTag("door_hinge_bit")
	enc.WriteInt8(0)
	enc.WriteType(nbt.TagByte)
	enc.WriteTag("open_bit")
	enc.WriteInt8(0)
	enc.WriteType(nbt.TagByte)
	enc.WriteTag("upper_block_bit")
	enc.WriteInt8(0)
	enc.WriteEnd()
	enc.WriteEnd()
	if enc.Hash() != 4228134727 {
		t.FailNow()
	}

	enc.Reset()
	decoder_go_object.HighLevelDecodeTo(
		map[string]any{
			"name": "minecraft:warped_door",
			"states": map[string]any{
				"direction":       int32(0),
				"door_hinge_bit":  int8(0),
				"open_bit":        int8(0),
				"upper_block_bit": int8(0),
			},
		},
		decoder_shim.NewDecoderShim(enc),
		decoder_go_object.DecodeOption{
			SortMapKey: true,
		},
	)
	if enc.Hash() != 4228134727 {
		t.FailNow()
	}

}

// 与通用小端 NBT 编码逐项对照，覆盖多字节字符、长度上限、拒绝超长输入和负整数。
func TestHashWriterMatchesLittleEndianNBT(t *testing.T) {
	got, reference := NewEncoder(), NewEncoder()
	for _, text := range []string{"", "木头", strings.Repeat("a", 65535), strings.Repeat("b", 65536)} {
		for _, write := range []struct {
			fast, standard func(string) error
		}{
			{got.WriteTag, reference.NBTEncoder.WriteTag},
			{got.WriteString, reference.NBTEncoder.WriteString},
		} {
			err, refErr := write.fast(text), write.standard(text)
			if (err == nil) != (refErr == nil) || got.Hash() != reference.Hash() {
				t.Fatalf("字符串长度 %d，哈希 %x / %x，错误 %v / %v", len(text), got.Hash(), reference.Hash(), err, refErr)
			}
		}
	}
	for _, value := range []int32{-2147483648, -1, 0, 2147483647} {
		got.WriteInt32(value)
		reference.NBTEncoder.WriteInt32(value)
		if got.Hash() != reference.Hash() {
			t.Fatalf("整数 %d 的哈希 %x / %x", value, got.Hash(), reference.Hash())
		}
	}
}
