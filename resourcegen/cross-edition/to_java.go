package crossedition

import (
	"fmt"

	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
	"neomega-blocks/resourcegen/internal/candidates"
	names "neomega-blocks/storage/blocks-name"
)

// ToJava 将 Bedrock 状态编译为 Java 输出表，生成时核对目标属性和 Bedrock 全集的覆盖。
func ToJava(path string, allowed, states []ir.IRBlock, bc *blockconv.CanonBlock[ir.IRBlock]) []byte {
	valid := make(map[ir.IRBlock]bool, len(allowed))
	for _, b := range allowed {
		valid[b] = true
	}
	pairs := candidates.Read(path)
	mapped := make(map[ir.IRBlock]ir.IRBlock, len(pairs))
	special := map[ir.IRBlock]bool{}
	for _, p := range pairs {
		out, ok := bedrockSpecialMapping(bc, p.Source)
		special[p.Source] = ok && valid[out]
		if !special[p.Source] {
			out = p.Target
		}
		if !valid[out] {
			panic(fmt.Errorf("目标 Java 全集中找不到 %s 的转换结果 %s", p.Source, out))
		}
		mapped[p.Source] = out
	}
	table := names.NewBlockNameStorage[uint16]()
	for _, p := range pairs {
		input, ok := bc.Convert(p.Source)
		if !ok {
			panic(fmt.Errorf("Bedrock 状态缺少默认属性：%s", p.Source))
		}
		if canonicalOutput, found := mapped[input]; found && input != p.Source && (!special[p.Source] || canonicalOutput == mapped[p.Source]) {
			continue
		}
		table.SetWithSpecificHash(mapped[p.Source], names.BlockHash(p.Source.Hash()))
	}
	for _, b := range states {
		if !table.Has(names.BlockHash(b.Hash())) {
			panic(fmt.Errorf("缺少 Bedrock 转 Java 映射：%s", b))
		}
	}
	return table.Dump()
}
