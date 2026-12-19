# blockconv 运行时查询与转换

`blockconv` 是 `neomega-blocks` 的运行时门面层。调用方加载离线生成的二进制表或文本表后，通过本包构造函数得到只读查询对象。多个版本可以同时存在于同一进程中，多个转换器可以共享同一份目标哈希表 `map[H]B`。

## 核心类型与入口

| 文件 | 入口函数 / 类型 | 用途 |
| --- | --- | --- |
| `doc.go` | 包文档 | 汇总核心类型与只读共享约定 |
| `blocks.go` | `NewHashToBlock`、`CanonBlock`/`NewCanonBlock`、`BlockUpdater`/`NewBlockUpdater` | 展开 `BNS2` 目标表、默认属性归一化、同侧历史状态升级 |
| `converter.go` | `BlockConverter`/`NewBlockConverter` | 单向跨侧转换（Java 与 Bedrock），优先查原始输入，未命中再归一化查表 |
| `waterlogged.go` | `WaterloggedStates`/`NewWaterloggedStates` | 按哈希还原含水状态（保留 `waterlogged`），或剥离水层查找目标干态 |
| `schema.go` | `Schema`/`NewSchema`、`Property` | 查询方块允许的属性名、默认值（保留 SNBT 引号）与取值域 |
| `legacy.go` | `LegacyPalette`/`NewLegacyPalette` | 解释旧版 Bedrock 物品名称与 `aux` 编号（支持双向查哈希与历史状态） |
| `schematic.go` | `SchematicJava`/`NewSchematicJava`、`SchematicBedrock`/`NewSchematicBedrock` | 解码旧 Schematic 数字 ID 与 `meta`（高 16 位为 ID，低 16 位为 `meta`） |
| `mapping.go` | `StateMapping` | 描述单条源方块到目标方块的映射对 |

## 查找与错误处理约定

- `NewHashToBlock` 与内部 `loadNumericMapping` 在解码 `BNS2` / `SNM1` 时会捕获底层存储层的格式 panic 并转为标准 `error` 返回。
- `BlockUpdater.Convert` 与 `BlockConverter.Convert` 均遵循“原始输入优先、`Canon` 兜底”的顺序，防止 `Canon` 提前删掉携带旧版本语义的键。
- 当历史映射或跨侧映射的目标哈希在传入的 `target` 表中缺失时，视为表版本不配套并直接 panic，便于在启动或测试阶段尽早暴露问题。
- `Schema.BlockProperties` 返回的属性 map 和取值切片与内部缓存共享，调用方只读使用。
