# neomega-blocks

`neomega-blocks` 是 Minecraft 方块语义与状态转换基础库，用统一的文本中间表示描述方块，并提供由调用方装配的查询、升级与跨版本/跨侧转换能力。应用选择目标 Minecraft 版本与所需主题，离线生成二进制表或文本表，再将表传入 `blockconv` 构造只读实例。同一进程可同时加载多个目标版本。

## 包入口导览

| 包路径 | 职责与核心入口 | 依赖方向 |
| --- | --- | --- |
| `ir` | 方块文本中间表示 `IRBlock`、属性表示 `IRStates`、确定性网络哈希 `IRBlock.Hash`，以及与 `neomega-nbt` 互转的 `DecodeToHL`/`DecodeToLL`、`StateEncoder`/`BlockEncoder`、`NewIRBlockFromGo` | 依赖 `ir/ir_states`、`encode-decode`、`neomega-nbt`；不依赖 `blockconv` 或 `resourcegen` |
| `ir/ir_states` | 纯文本属性解析、校验（`IsValid`）、规范化（`IsTidy`/`Tidy`）、遍历（`KeyValueStrings`/`KeyValues`）、查找（`Get`）、增删改（`Set`/`Delete`/`Update`）、默认属性归一化（`Canon`）与模糊比较（`FuzzyCompare`） | 仅依赖 Go 标准库 |
| `encode-decode` | 属性文本与 NBT 事件流之间的底层编解码器，以及基于小端 NBT 字节流的 FNV-1a 32 位哈希写入器（`encoder-block-hash`） | 依赖 `ir/ir_states` 与 `neomega-nbt` |
| `storage` | 紧凑前缀树与数值查找表的二进制序列化存储（`BNS2`、`SNM1`、`BDS1`），不包含方块语义规则 | `blocks-name` 依赖 `ir` 与其余存储包；其余子包仅依赖 Go 标准库 |
| `blockconv` | 运行时只读查询与转换门面：`NewHashToBlock`、`NewCanonBlock`、`NewBlockUpdater`、`NewBlockConverter`、`NewWaterloggedStates`、`NewSchema`、`NewLegacyPalette`、`NewSchematicJava`/`NewSchematicBedrock` | 依赖 `ir` 与 `storage` |
| `resourcegen` | 离线资源生成管线（Python 导出 + Go 编译），从 PyMCTranslate 和固定历史输入编译二进制表与清单 | 仅用于离线构建，不被运行时包依赖 |
| `examples` | 按主题组织的可运行示例，覆盖从 `go generate` 生成到运行时调用的完整流程 | 依赖 `blockconv`、`ir` 与 `resourcegen` |

## 数据流

外部输入文本先通过 `ir.IRBlock.IsValid` 检查语法，再用 `Tidy` 规范命名空间（缺失时补全 `minecraft:`）与属性顺序。对规范化后的方块调用 `Hash` 会按带类型的 NBT 结构（小端字节序）计算 FNV-1a 32 位网络哈希，其中 `minecraft:unknown` 固定映射为 `^uint32(1)`。

运行时的典型装配路径如下：

1. 通过 `resourcegen/generate.py` 按主题和目标版本生成二进制表。
2. 用 `blockconv.NewHashToBlock` 将目标侧的 `BNS2` 紧凑表一次展开为只读 `map[H]B`，供多个转换器共享。
3. 单向跨侧转换（`blockconv.NewBlockConverter`）需要三份数据：源侧默认属性（`CanonBlock`）、源哈希到目标哈希的 `SNM1` 映射、目标哈希到方块的索引。同侧旧状态升级（`blockconv.NewBlockUpdater`）额外要求目标全集用于直击检查。

旧存档或含历史属性的输入在查表时遵循固定顺序：先尝试原输入直击或查历史映射，最后才用 `Canon` 补齐默认属性并重试。这样可以保留旧版本中有语义但目标版本已移除的键（例如 `stone ["stone_type"="granite"]`）。

## 快速开始

环境需要 Go 1.25.5、`uv` 以及相邻的 `neomega-nbt` 模块。以下命令均在仓库根目录执行。

按哈希反查 Bedrock 方块：

```sh
(cd examples/hash-to-block && go generate && go run .)
```

示例输出 `minecraft:air [] true`。如需指定其他版本和输出目录，可直接调用生成器：

```sh
tables=$(mktemp -d)
uv run --locked python resourcegen/generate.py --topic hash-to-block --bedrock 1.21.50 --out "$tables"
go run ./examples/hash-to-block -table "$tables/bedrock_hash_to_block.bin"
```

查看完整的跨侧转换、升级与原理图装配示例：

```sh
(cd examples/convert && go generate && go run .)
```

运行单元测试与静态检查：

```sh
GOWORK=off go test -count=1 -race ./...
GOWORK=off go vet ./...
```

## 按用途选择能力

| 要解决的问题 | 运行时入口 | 生成主题 |
| --- | --- | --- |
| 按本侧网络哈希查目标方块 | `blockconv.NewHashToBlock` | `hash-to-block` |
| 补齐默认属性、清理多余属性 | `blockconv.NewCanonBlock` | `canon` |
| 同侧旧状态升级到目标版本 | `blockconv.NewBlockUpdater` | `block-updater` |
| Java 与 Bedrock 之间单向转换 | `blockconv.NewBlockConverter` | `java-to-bedrock`、`bedrock-to-java` |
| 将水作为独立图层还原含水状态或干态 | `blockconv.NewWaterloggedStates` | `hash-to-block`、`block-updater` |
| 查询方块属性取值域与默认值 | `blockconv.NewSchema` | `java-schema` |
| 解释旧 Bedrock 物品 `aux` 编号 | `blockconv.NewLegacyPalette` | `legacy-aux` |
| 解释旧 Schematic 数字 ID 与 `meta` | `blockconv.NewSchematicBedrock`、`blockconv.NewSchematicJava` | `schematic` |

各主题的输入、参数和产物详见 `resourcegen/README.md`，运行时各类型语义详见 `blockconv/README.md`。

## 示例索引

每个示例的 `main.go` 均包含对应的 `go generate` 命令，进入对应目录执行 `go generate && go run .` 即可验证：

- `examples/canon`：为缺参方块补齐默认值。
- `examples/block-updater`：演示旧石头的 `stone_type=granite` 在补默认值之前被解释。
- `examples/waterlogged`：对同一台阶分别查询原始含水状态和目标干态。
- `examples/java-schema`：读取台阶允许的属性值与默认值。
- `examples/legacy-aux`：读取历史调色板中的方块状态。
- `examples/java-roundtrip`：枚举 Java 状态并分析经过 Bedrock 往返后变化或丢失的属性。

## 致谢

感谢 Amulet Team 提供 PyMCTranslate 的方块定义、默认属性和跨版本翻译规则。生成与分发转换数据时使用的许可与声明保存在 `resourcegen/pymc/NOTICE.md`。

Required Notice: Copyright Amulet Team. (https://www.amuletmc.com/)
