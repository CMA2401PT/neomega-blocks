package blockupdater

import (
	"fmt"

	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
	"neomega-blocks/resourcegen/internal/candidates"
	"neomega-blocks/storage/num_lookup"
)

// Generate 编译默认属性表无法单独解释的旧状态，使同侧升级可以先查原始输入。
func Generate(path string, target map[uint32]ir.IRBlock, defaults *blockconv.CanonBlock[ir.IRBlock]) []byte {
	history := num_lookup.NewTwoLayerNumMap[uint32, uint32]()
	for _, pair := range candidates.Read(path) {
		output, ok := defaults.Convert(candidates.FixOutput(pair.Target))
		if ok {
			_, ok = target[output.Hash()]
		}
		if !ok {
			panic(fmt.Errorf("历史状态 %s 的转换结果不在 Bedrock 全集内：%s", pair.Source, pair.Target))
		}
		canonical, _ := defaults.Convert(pair.Source)
		removed := pair.Source.States().FuzzyCompare(canonical.States()).Extra > 0
		if _, found := target[canonical.Hash()]; found && (!removed || canonical == output) {
			continue
		}
		// 同名且属性键完全相同的输入保留自己的属性值。
		if pair.Source.NameWithNameSpace() == output.NameWithNameSpace() {
			keys := pair.Source.States().FuzzyCompare(output.States())
			if keys.Extra == 0 && keys.Missing == 0 {
				continue
			}
		}
		history.Set(pair.Source.Hash(), output.Hash())
	}
	return history.Dump()
}
