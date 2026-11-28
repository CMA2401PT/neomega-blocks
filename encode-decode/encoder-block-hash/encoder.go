package encoder_block_hash

import (
	"encoding/binary"
	"fmt"
	"math"

	encoder_nbt "neomega-nbt/encoder-nbt"
)

type Encoder struct {
	encoder_nbt.NBTEncoder[
		*Fnv1a32Writer,
		encoder_nbt.LittleEndian[*Fnv1a32Writer],
	]
	w *Fnv1a32Writer
}

func NewEncoder() Encoder {
	w := NewFnv1a32Writer()
	enc := encoder_nbt.NewEncoder[
		*Fnv1a32Writer,
		encoder_nbt.LittleEndian[*Fnv1a32Writer],
	](w)
	return Encoder{
		NBTEncoder: enc,
		w:          w,
	}
}

func (enc Encoder) Hash() uint32 {
	return enc.w.Hash
}

func (enc Encoder) Reset() {
	enc.w.Hash = FNV1_32_INIT
}

// WriteString 将小端长度和字符串字节直接计入哈希，避免为每个 NBT 标签复制字符串。
func (enc Encoder) WriteString(value string) error {
	if len(value) > math.MaxUint16 {
		return fmt.Errorf("NBT string exceeds 65535 bytes: %d", len(value))
	}
	var size [2]byte
	binary.LittleEndian.PutUint16(size[:], uint16(len(value)))
	enc.w.Write(size[:])
	return enc.w.Write([]byte(value))
}

// WriteTag 按 NBT 字符串的相同格式计入标签名。
func (enc Encoder) WriteTag(tag string) error {
	return enc.WriteString(tag)
}

// WriteInt32 直接使用栈上的四个小端字节计算整数属性的哈希。
func (enc Encoder) WriteInt32(value int32) error {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], uint32(value))
	return enc.w.Write(buf[:])
}
