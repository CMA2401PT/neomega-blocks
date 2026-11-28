# 维护 neomega-blocks

本模块提供通用方块表达和由调用方装配的查询、转换能力。跨侧转换使用应用选定的 Bedrock 全集和 Java 目标版本。应用传入资源，由库构造只读实例；面向使用者的 API 与约束见 [README.md](README.md)，工作区规则继承 [根 AGENTS.md](../AGENTS.md)。

这是方块语义基础库。模型、几何与渲染资源由 `neomega-r2/assets-utils` 管理；本模块不得依赖 viewer、converter 或它们的 core。保留对 `neomega-nbt` 的显式 require/replace，使模块单独编译仍成立。

## 结构与变更边界

| 位置 | 维护职责 |
| --- | --- |
| `ir`、`encode-decode` | 方块文本、属性操作、NBT 事件与网络哈希。 |
| `storage` | 名称和数值映射的紧凑存储，不负责方块语义。 |
| `blockconv` | 目标状态全集、默认属性、输入映射与 Java 输出。 |
| `resourcegen` | 数据来源、离线生成步骤和固定输入。 |
| `examples` | 可运行的使用教程，与 README 同步。 |

## 默认属性与旧属性的处理顺序

`block[a=opt1,b=opt2]` 省略一个属性后成为 `block[a=opt1]`，仍然是需要支持的合法输入。缺少的属性应使用对应默认值，而不是让转换器自行猜测。

PyMCTranslate 对缺参输入的处理并不可靠，可能 fallback 到错误方块。因此，缺参支持依靠默认属性归一化：

```text
合法的缺参方块 → Canon 补齐默认属性 → 完整状态的转换规则或映射
```

Canon 只适合处理缺参。它也会删掉目标版本没有的键，而旧版本的键往往带着含义。
例如 `stone ["stone_type"="granite"]` 删掉 `stone_type` 后成了 `stone`，旧的 `top_slot_bit=true` 删掉后成了下半砖。
因此生成转入表时，Canon 删掉了输入的键、且结果与映射不同的那一对会写进转入表；只补了默认值的输入不写，继续交给 Canon。
运行时也要先查转入表，再用 Canon，否则这些条目永远轮不到。

## 为什么运行时只需要这些表

跨版本转换的复杂工作可以提前做完。应用可以缓存已构造的查询对象：

- Bedrock 输入先尝试目标表直接命中，再用原输入查转入表，最后尝试 Canon 后命中目标表。
- Java 输入先用原输入查转入表，最后用 Canon 后的状态查表。
- 向 Java 输出时，使用目标 Bedrock 哈希到 Java IR 的映射。

为了减少大量状态文本的重复，`storage/blocks-name` 把方块名称和 states 分开保存。states 使用共享字符串片段的紧凑前缀树，哈希映射到重建索引。`storage/num_lookup` 用有序数组保存静态数字映射，并允许通过动态层覆盖或追加数据；`Frozen` 将动态层并入静态层，`Dump` 导出合并后的快照。

方块哈希也复用了 `neomega-nbt`：将 `name` 与 `states` 表达为 NBT 操作流，以小端二进制形式送入 FNV-1a 32 位写入器。它不是对 IR 文本直接求哈希。调用 `Hash` 前应使用整理后的名称与有序状态；`Hash` 本身不负责补齐默认属性。

`blockconv` 在构造时将哈希反查表和数字映射一次展开为只读 Go map。历史调色板同时保留每个哈希的附加值。转换器共享构造好的目标索引。

直接使用 `storage` 的紧凑表加载器时，地址满足对齐要求就引用输入字节；不满足时复制到对齐存储。加载器可能共享输入内存，因此调用者应避免修改输入字节。静态表与前缀树的 dump 含 Go 数字或节点的原生内存布局，生成和使用时应保持兼容的布局与字节序。

## 转换中心与状态知识

应用选择两侧目标版本。Java 单层状态去掉 waterlogged，含水由独立层表达。用应用提供的 Schema.BlockProperties 查询 Java 方块名和属性。

Bedrock 目标集合由 specification 的完整属性组合生成。严格哈希查询只接收这个全集。历史 `block_palette.json` 单独生成 legacy data value 索引和历史方块表，`BedrockDataValueToBlock` 返回历史原状态，供旧物品 aux 转换使用。

## 转换表从哪里来

[resourcegen](resourcegen/README.md) 按主题导出状态、历史解释与候选映射。历史输入保存在各自生成目录，压缩后的资源交付给应用。分发时保留 [Required Notice 和许可原文](resourcegen/pymc/NOTICE.md)。

## 怎样扩展

新增需求首先要判断：变化来自输入形式、单个转换规则，还是整个目标集合。把修改放在对应层，才能避免为一个方块改动全部数据流程。

**接入新的输入形式**时，先将名称与属性构造成 IR，再传入已装配的转换实例。需要直接处理 NBT 操作流时，`IRBlock.DecodeToHL/DecodeToLL` 可以向 `neomega-nbt` 接收端输出；`NewIRBlockEncoder` 可以接收包含 `name` 和 `states` 的低层 NBT 操作，重建 IR。

**修正某类方块的语义转换**时，参考 对应方向目录 `resourcegen/java-to-bedrock` 或 `resourcegen/bedrock-to-java` 中的墙和悬挂告示牌规则。特殊规则在生成时写进映射，运行时只查表。测试应覆盖显式属性、缺参补默认值，以及确实可逆的状态往返。

**更新目标状态集合**时，升级 PyMCTranslate，指定应用的目标版本，再重新生成全部嵌入资源。两侧的默认属性、完整状态和映射必须使用同一目标。扩展旧 Schematic 输入则从 `resourcegen/schematic/schematic.json` 开始，并使用已有 Java 转入逻辑生成最终索引。

若只需要自定义查询表，可以单独使用 `storage/blocks-name` 或 `storage/num_lookup`。

## 验收

在模块目录执行 `go vet ./...`、`go test ./...` 和 `(cd examples/convert && go generate && go run .)`。更改生成算法后，按[生成工具说明](resourcegen/README.md)从原始输入复现产物。

跨版本回归测试会在临时目录生成 Java 26.3、Bedrock 26.60 的完整输入，需要 uv。已有同版本全套资源时，设置 `NEOMEGA_BLOCK_TABLES` 为该目录的绝对路径即可复用。
