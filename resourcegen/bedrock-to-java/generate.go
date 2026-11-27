package bedrocktojava

import (
	"fmt"

	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
	"neomega-blocks/resourcegen/internal/candidates"
	"neomega-blocks/storage/num_lookup"
)

// ToJava 将 Bedrock 状态编译为 Java 输出表，生成时核对目标属性和 Bedrock 全集的覆盖。
func ToJava(path string, allowed, states []ir.IRBlock, bc *blockconv.CanonBlock[ir.IRBlock], target *blockconv.HashToBlock[uint32, ir.IRBlock]) []byte {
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
	table := num_lookup.NewTwoLayerNumMap[uint32, uint32]()
	for _, p := range pairs {
		input, ok := bc.Convert(p.Source)
		if !ok {
			panic(fmt.Errorf("Bedrock 状态缺少默认属性：%s", p.Source))
		}
		if canonicalOutput, found := mapped[input]; found && input != p.Source && (!special[p.Source] || canonicalOutput == mapped[p.Source]) {
			continue
		}
		out := mapped[p.Source]
		if state, found := target.ConvertStrict(out.Hash()); !found || state != out {
			panic(fmt.Errorf("目标索引无法还原 Java 状态 %s", out))
		}
		table.Set(p.Source.Hash(), out.Hash())
	}
	for _, b := range states {
		if _, found := table.Get(b.Hash()); !found {
			panic(fmt.Errorf("缺少 Bedrock 转 Java 映射：%s", b))
		}
	}
	return table.Dump()
}
