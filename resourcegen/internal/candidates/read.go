package candidates

import (
	"fmt"
	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
	"os"
	"strings"
)

// Read 读取 Python 输出的两栏状态文本，保留候选顺序。
func Read(path string) []blockconv.StateMapping {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	var pairs []blockconv.StateMapping
	for line := range strings.Lines(string(data)) {
		a, b, ok := strings.Cut(strings.TrimSpace(line), "#")
		if !ok {
			panic(fmt.Errorf("无效的候选映射：%q", line))
		}
		pairs = append(pairs, blockconv.StateMapping{Source: ir.IRBlock(a).Tidy(), Target: ir.IRBlock(b).Tidy()})
	}
	return pairs
}
