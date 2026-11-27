package schematic

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
	"neomega-blocks/storage/num_lookup"
	"os"
	"strconv"
	"strings"
)

// Generate 分别产生直达 Java 的状态表和转入 Bedrock 的数字索引。
func Generate(schematicFile string, toBedrock *blockconv.BlockConverter, defaults *blockconv.CanonBlock[ir.IRBlock], java *blockconv.WaterloggedStates) ([]byte, []byte) {
	bs, err := os.ReadFile(schematicFile)
	if err != nil {
		panic(err)
	}
	var schematicData map[string]string
	err = json.Unmarshal(bs, &schematicData)
	if err != nil {
		panic(err)
	}

	javaMapping := make(map[string]string, len(schematicData))
	lookup := num_lookup.NewTwoLayerNumMap[uint32, uint32]()
	for schematicIDStr, javaStr := range schematicData {
		blk := ir.IRBlock(javaStr)
		if !blk.IsValid() {
			panic(fmt.Errorf("%v %v", schematicIDStr, javaStr))
		}
		blk = blk.Tidy()
		// 源表包含 grass、sign 等历史名称，对齐转换中心的 Java 侧，避免经过 Bedrock。
		canonical, ok := defaults.Convert(blk)
		if !ok {
			panic(fmt.Errorf("Java defaults missing: %s", blk))
		}
		target, ok := java.NormalizeSingleLayer(canonical)
		if !ok {
			panic(fmt.Errorf("Java target missing: %s", canonical))
		}
		javaMapping[schematicIDStr] = string(target)
		bedrockBlock, ok := toBedrock.Convert(blk)
		if !ok {
			panic(fmt.Errorf("%v %v", schematicIDStr, javaStr))
		}
		// fmt.Println(javaStr, " -> ", bedrockBlock)
		schematicNamePair := strings.Split(schematicIDStr, ":")
		if len(schematicNamePair) != 2 {
			panic("invalid schematic id")
		}
		schematicID, err := strconv.Atoi(schematicNamePair[0])
		if err != nil {
			panic(err)
		}
		schematicMeta, err := strconv.Atoi(schematicNamePair[1])
		if err != nil {
			panic(err)
		}
		schematicHash := uint32(schematicID)<<16 | uint32(schematicMeta)
		lookup.Set(schematicHash, bedrockBlock.Hash())
	}

	var buf bytes.Buffer
	z := gzip.NewWriter(&buf)
	if err := json.NewEncoder(z).Encode(javaMapping); err != nil {
		panic(err)
	}
	if err := z.Close(); err != nil {
		panic(err)
	}
	return lookup.Dump(), buf.Bytes()
}
