# neomega-blocks

这个库用同一种表达描述方块。应用选择 Minecraft 版本和所需能力，生成对应的表，再把表传给 `blockconv`。两个目标版本可以在同一进程中分别使用。

[ir](ir) 定义方块名和带类型的属性，例如 `minecraft:nether_wart ["age"=3]`。外部文本先用 `IsValid` 检查语法，再用 `Tidy` 整理命名空间和属性顺序。对整理后的方块调用 `Hash` 会按带类型的 NBT 内容计算网络哈希。游戏默认属性来自所选版本的表。

## 从生成到查询

需要 Go 1.25.5、uv 和相邻的 neomega-nbt 模块。第一次生成时，uv 会按本仓库的锁文件准备 PyMCTranslate。下面的命令在 neomega-blocks 根目录执行。

要按哈希找回 Bedrock 方块，先生成一个目标版本的严格查询表，再运行读取它的程序。

```sh
(cd examples/hash-to-block && go generate && go run .)
```

示例输出 `minecraft:air [] true`。[示例源码](examples/hash-to-block/main.go) 同时给出生成命令、选择的版本、读取的文件，以及如何用 `NewHashToBlock` 打开它。要换成另一个版本或指定自己的输出目录，可以直接调用同一生成器。

```sh
tables=$(mktemp -d)
uv run --locked python resourcegen/generate.py --topic hash-to-block --bedrock 1.21.50 --out "$tables"
go run ./examples/hash-to-block -table "$tables/bedrock_hash_to_block.bin"
```

磁盘上的方块表共享重复的名称和属性片段。打开表时，库把每个哈希对应的完整方块展开到 Go map。调用方用 `block, ok := target[hash]` 读取结果。多个转换器可以共享同一张表，加载后应只读使用。需要按哈希升序输出时，先对键排序。

单向转换使用三份数据：源侧默认属性、源哈希到目标哈希的映射、目标哈希到方块的索引。把这三者交给 `NewBlockConverter`，得到的实例就只执行这个方向的转换。反方向用同一个构造函数和另一组数据。旧存档需要同侧升级时，先调用 `BlockUpdater.Convert`，再把升级结果交给方向转换器。

[转换示例](examples/convert/main.go) 展示了这三项依赖如何装配，并用同一份 Bedrock 目标索引反查方块和解码旧原理图。

```sh
(cd examples/convert && go generate && go run .)
```

`go generate` 把文件写到示例自己的 `generated/` 目录，该目录由 Git 忽略。应用发布时可以自行选择从磁盘读取，或把所需文件嵌入可执行文件。

## 按用途选择能力

| 要解决的问题 | 运行时使用的能力 | 负责编译数据的目录 |
| --- | --- | --- |
| 按本侧网络哈希查目标方块 | `NewHashToBlock` | [hash-to-block](resourcegen/hash-to-block) |
| 补齐默认属性、清理多余属性 | `NewCanonBlock` | [canon](resourcegen/canon) |
| 将同侧旧状态升级到目标版本 | Bedrock 用 `NewBlockUpdater`，复用目标全集和默认属性 | [block-updater](resourcegen/block-updater) |
| 从 Java 向 Bedrock 转换，或从 Bedrock 转回 Java | `NewBlockConverter` | [Java → Bedrock](resourcegen/java-to-bedrock)、[Bedrock → Java](resourcegen/bedrock-to-java) |
| 把水作为独立图层，按哈希查含水状态或取得目标干态 | `NewWaterloggedStates`，传入单层全集和历史映射 | [hash-to-block](resourcegen/hash-to-block) 和 [block-updater](resourcegen/block-updater) |
| 查询方块有哪些属性、允许哪些值 | `NewSchema` | [java-schema](resourcegen/java-schema) |
| 解释旧 Bedrock 物品 aux（变种编号） | `NewLegacyPalette` | [legacy-aux](resourcegen/legacy-aux) |
| 解释旧 Schematic 的数字 ID 和 meta | `NewSchematicBedrock` 或 `NewSchematicJava` | [schematic](resourcegen/schematic) |

同侧升级先检查原状态是否已经属于目标全集，再查历史映射，最后补默认属性重试。这个顺序保留了旧属性的含义，例如旧石头的 `stone_type=granite`。跨侧转换可能丢失目标版本无法表达的属性，检查返回的布尔值可以判断是否找到了映射。每个能力的生成参数、输入和产物见[资源生成说明](resourcegen/README.md)。

## 单独运行一个主题

每个示例的 `main.go` 都写出了所用的生成命令。进入对应目录后执行 `go generate && go run .` 即可从原始输入开始验证该能力。

- [默认属性](examples/canon/main.go)给缺参的床补齐默认值。[同侧升级](examples/block-updater/main.go)展示为什么旧石头的花岗岩属性要在补默认值之前解释。
- [含水方块](examples/waterlogged/main.go)对同一个台阶分别查询原始含水状态和目标干态。[属性域](examples/java-schema/main.go)读取台阶允许的类型及其默认值。
- [旧物品 aux](examples/legacy-aux/main.go)直接读取历史调色板中的状态。[往返分析](examples/java-roundtrip/main.go)枚举 Java 状态，列出经过 Bedrock 后改变或丢失的属性。

## 致谢

感谢 Amulet Team 提供 PyMCTranslate 的方块定义、默认属性和跨版本翻译规则。生成和分发这些转换数据时使用的 [NOTICE 和许可](resourcegen/pymc/NOTICE.md) 随对应生成流程保存。

Required Notice: Copyright Amulet Team. (https://www.amuletmc.com/)
