package legacyaux

import aux "neomega-blocks/storage/legacy-aux"

// indexByName 使同名物品能按历史 data value 定位到原始方块。
func indexByName(blocks []Block) aux.Index {
	maxID := map[string]int32{}
	for _, b := range blocks {
		name := b.IRBlock.NameWithNameSpace()
		maxV, ok := maxID[name]
		if !ok || b.Data > maxV {
			maxID[name] = b.Data
		}
	}

	storage := aux.Index{}
	for name, maxV := range maxID {
		if maxV < 0 {
			continue
		}
		storage[name] = make([]uint32, maxV+1)
	}
	for _, b := range blocks {
		name := b.IRBlock.NameWithNameSpace()
		if b.Data < 0 {
			continue
		}
		if _, ok := storage[name]; !ok {
			continue
		}
		storage[name][b.Data] = b.NetworkID
	}
	return storage
}
