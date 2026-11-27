package blockconv

import (
	"fmt"
	"neomega-blocks/ir"
	"neomega-blocks/storage/num_lookup"
)

// CrossEdition 组合两侧的属性、目标全集与方向映射，历史同侧升级由调用方单独选择。
type CrossEdition struct {
	Bedrock                       *HashToBlock[uint32, ir.IRBlock]
	JavaDefaults, BedrockDefaults *CanonBlock[ir.IRBlock]
	fromJava                      num_lookup.TwoLayerNumMap[uint32, uint32]
	toJava                        *HashToBlock[uint32, ir.IRBlock]
}

func NewCrossEdition(target *HashToBlock[uint32, ir.IRBlock], bc, jc *CanonBlock[ir.IRBlock], fromJava, toJava []byte) (*CrossEdition, error) {
	j, err := decodeIndex(func() num_lookup.TwoLayerNumMap[uint32, uint32] {
		return num_lookup.LoadTwoLayerNumMap[uint32, uint32](fromJava)
	})
	if err != nil {
		return nil, err
	}
	out, err := NewHashToBlock[uint32, ir.IRBlock](toJava)
	if err != nil {
		return nil, err
	}
	return &CrossEdition{target, jc, bc, j, out}, nil
}

// ConvertFromJava 先查原始输入，再用默认属性补全后重试。旧属性可能携带目标版本已经删除的含义。
func (c *CrossEdition) ConvertFromJava(block ir.IRBlock) (ir.IRBlock, bool) {
	hash, ok := c.fromJava.Get(block.Hash())
	if !ok {
		canonical, known := c.JavaDefaults.Convert(block)
		if known {
			hash, ok = c.fromJava.Get(canonical.Hash())
		}
	}
	if !ok {
		return "minecraft:unknown []", false
	}
	target, ok := c.Bedrock.ConvertStrict(hash)
	if !ok {
		panic(fmt.Errorf("Java 状态 %s 映射到了 Bedrock 全集缺少的哈希 %d", block, hash))
	}
	return target, true
}

// ConvertToJava 查找目标 Bedrock 状态的 Java 写法，允许输入省略默认属性。
func (c *CrossEdition) ConvertToJava(block ir.IRBlock) (ir.IRBlock, bool) {
	if result, ok := c.toJava.ConvertStrict(block.Hash()); ok {
		return result, true
	}
	canonical, ok := c.BedrockDefaults.Convert(block)
	if !ok {
		return "", false
	}
	return c.toJava.ConvertStrict(canonical.Hash())
}
