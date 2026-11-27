package javatobedrock

import (
	"fmt"

	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
	"neomega-blocks/resourcegen/internal/candidates"
	"neomega-blocks/storage/num_lookup"
)

// FromJava 将历史和目标 Java 写法编译为 Bedrock 哈希映射，包含墙和告示牌的属性转换。
func FromJava(path string, target *blockconv.HashToBlock[uint32, ir.IRBlock], bc, jc *blockconv.CanonBlock[ir.IRBlock]) []byte {
	pairs := candidates.Read(path)
	mapped := make(map[ir.IRBlock]ir.IRBlock, len(pairs))
	special := map[ir.IRBlock]bool{}
	for _, p := range pairs {
		output, ok := javaSpecialMapping(target, jc, p.Source)
		special[p.Source] = ok
		if !ok {
			output, ok = bc.Convert(candidates.FixOutput(p.Target))
			if !ok || !target.Has(output.Hash()) {
				panic(fmt.Errorf("目标 Bedrock 全集中找不到 %s 的转换结果 %s", p.Source, output))
			}
		}
		mapped[p.Source] = output
	}
	lookup := num_lookup.NewTwoLayerNumMap[uint32, uint32]()
	for _, p := range pairs {
		input, ok := jc.Convert(p.Source)
		if !ok {
			panic(fmt.Errorf("Java 状态缺少默认属性：%s", p.Source))
		}
		if canonicalOutput, found := mapped[input]; found && input != p.Source {
			// 缺参时沿用完整输入。旧属性改变了含义或专用规则给出不同结果时保留原始键。
			removed := p.Source.States().FuzzyCompare(input.States()).Extra > 0
			if canonicalOutput == mapped[p.Source] || (!removed && !special[p.Source]) {
				continue
			}
		}
		output := mapped[p.Source]
		outputHash := output.Hash()
		if state, found := target.ConvertStrict(outputHash); !found || state != output {
			panic(fmt.Errorf("目标索引无法还原 Bedrock 状态 %s", output))
		}
		lookup.Set(p.Source.Hash(), outputHash)
		if input == p.Source {
			for alias := range wallSpellings(input) {
				lookup.Set(alias.Hash(), outputHash)
			}
		}
	}
	return lookup.Dump()
}
