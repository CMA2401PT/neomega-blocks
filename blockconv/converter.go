package blockconv

import (
	"fmt"
	"neomega-blocks/ir"
	"neomega-blocks/storage/num_lookup"
)

// BlockConverter 将源方块转换为目标方块。方向和版本由传入的映射、源默认属性和目标索引决定。
type BlockConverter struct {
	sourceDefaults *CanonBlock[ir.IRBlock]
	target         *HashToBlock[uint32, ir.IRBlock]
	hashes         num_lookup.TwoLayerNumMap[uint32, uint32]
}

// NewBlockConverter 打开一个方向的哈希映射，复用已经构造好的源属性和目标索引。
func NewBlockConverter(data []byte, sourceDefaults *CanonBlock[ir.IRBlock], target *HashToBlock[uint32, ir.IRBlock]) (*BlockConverter, error) {
	hashes, err := decodeIndex(func() num_lookup.TwoLayerNumMap[uint32, uint32] {
		return num_lookup.LoadTwoLayerNumMap[uint32, uint32](data)
	})
	if err != nil {
		return nil, err
	}
	return &BlockConverter{sourceDefaults: sourceDefaults, target: target, hashes: hashes}, nil
}

// Convert 优先查询原始状态。缺项时才规范化属性，以保留旧属性中区分方块的信息。
// 两次查询均未命中时返回空方块和 false。
func (c *BlockConverter) Convert(source ir.IRBlock) (ir.IRBlock, bool) {
	hash, ok := c.hashes.Get(source.Hash())
	if !ok {
		canonical, known := c.sourceDefaults.Convert(source)
		if !known {
			return "", false
		}
		hash, ok = c.hashes.Get(canonical.Hash())
		if !ok {
			return "", false
		}
	}
	block, found := c.target.ConvertStrict(hash)
	if !found {
		panic(fmt.Errorf("源方块 %s 映射到目标索引中缺失的哈希 %d", source, hash))
	}
	return block, true
}
