package legacyaux

import (
	names "neomega-blocks/storage/blocks-name"
)

// Generate 用历史 palette 构造 aux 正查与哈希反查两张表。
func Generate(path string) (byName, byHash []byte) {
	blocks := ReadBlocks(path)
	storage := names.NewBlockNameStorage[uint16]()
	for _, b := range blocks {
		storage.Set(b.IRBlock)
		storage.SetExtraValue(names.BlockHash(b.NetworkID), uint16(b.Data))
	}
	return indexByName(blocks).Dump(), storage.Dump()
}
