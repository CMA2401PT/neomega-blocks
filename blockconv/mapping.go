package blockconv

import "neomega-blocks/ir"

// StateMapping 记录一个源方块到一个目标方块的映射。两侧可以属于相同或不同的版本和版本系列。
type StateMapping struct {
	Source ir.IRBlock
	Target ir.IRBlock
}
