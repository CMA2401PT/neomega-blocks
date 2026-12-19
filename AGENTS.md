# neomega-blocks 维护指南

本模块提供通用方块表达和由调用方装配的只读查询、转换能力。模型、几何与渲染资源由其他模块管理，本模块不得依赖 viewer、converter 或它们的 core。保留 `go.mod` 中对 `neomega-nbt` 的显式 `require`/`replace`，确保本模块可独立编译和测试。

## 包职责与单向依赖边界

| 目录 | 职责 | 允许依赖的内部包 |
| --- | --- | --- |
| `ir/ir_states` | 方块属性文本的纯解析、校验、规范化、遍历、增删改与比较 | 无（仅 Go 标准库） |
| `encode-decode` | 属性文本与 NBT 事件流的编解码器、FNV-1a 32 位哈希写入器 | `ir/ir_states` |
| `ir` | `IRBlock`/`IRStates` 门面、规范化、哈希与 `neomega-nbt` 适配 | `ir/ir_states`、`encode-decode` |
| `storage/compact-radix`、`storage/num_lookup`、`storage/legacy-aux` | 紧凑前缀树、有序数值映射与 `BDS1` 索引 | 无（仅 Go 标准库） |
| `storage/blocks-name` | `BNS2` 紧凑方块名称与状态树存储 | `ir`、`storage/compact-radix`、`storage/num_lookup` |
| `blockconv` | 运行时只读查询、升级、跨侧转换、含水处理、属性域与旧格式解码 | `ir`、`storage/*` |
| `resourcegen` | 离线导出与表编译工具 | `blockconv`、`ir`、`storage/*` |
| `examples` | 可运行示例与跨版本集成测试 | `blockconv`、`ir`、`resourcegen` |

严禁反向依赖：`ir` 与 `ir/ir_states` 必须保持对 `blockconv` 和 `resourcegen` 的零依赖；`storage` 不得引入任何方块转换或版本语义。

## 二进制字典格式不变量

1. `BNS2`（`storage/blocks-name`）：以 4 字节魔数 `"BNS2"` 开头，依次存储共享边表（4 字节对齐填充）、`SNM1` 数值索引（`BlockHash -> RebuildIdx`）、方块数量（`uint16`）以及按索引顺序排列的方块名与压缩前缀树节点数组（4 字节对齐填充）。节点中的 `RebuildIdx` 高 16 位为名称索引，低 16 位为叶子节点索引。
2. `SNM1`（`storage/num_lookup`）：以 4 字节魔数 `"SNM1"` 开头，后接条目数（`uint32`）和 `keySize`/`valSize`/`keyAlign`/`valAlign` 四个单字节元数据，再按对齐偏移存放键数组和值数组。加载时严格校验魔数、类型尺寸、对齐元数据及总字节长度。
3. `BDS1`（`storage/legacy-aux`）：以 4 字节魔数 `"BDS1"` 开头，按字典序保存名称数量、名称长度与字节、以及对应的 `uint32` 哈希数组。
4. 对齐与只读共享：紧凑表加载器在输入切片首地址满足对齐要求时直接零拷贝引用底层字节，否则复制到对齐切片。调用方不得在加载后修改传入的字节切片。`SNM1` 与前缀树节点 dump 含原生字节序与内存布局，构建与加载环境需保持兼容。

## 默认属性与旧属性处理顺序

缺参输入（如省略部分属性的方块）通过 `Canon` 补齐默认属性后再匹配规则。然而 `Canon` 会删除目标版本中不存在的键，这些键在旧版本输入中往往携带关键语义（例如旧石头的 `stone_type=granite` 或旧台阶的 `top_slot_bit=true`）。

因此，生成与运行时均须遵守固定顺序：

- 生成转入表时，若 `Canon` 删除了输入的键且结果与映射不同，该原始输入必须写入转入表；仅补齐默认值的输入不写入，交给运行时 `Canon`。
- 运行时 `BlockUpdater.Convert` 顺序：目标全集直击，然后历史映射查表，最后 `Canon` 后查目标全集。
- 运行时 `BlockConverter.Convert` 顺序：原始输入查映射表，未命中再用 `Canon` 后的状态查映射表。

## 哈希与编解码不变量

方块哈希复用 `neomega-nbt`：将 `name` 和 `states` 表达为 NBT 操作流，以小端二进制格式送入 FNV-1a 32 位写入器，而非直接哈希 IR 文本。调用 `Hash` 前应确保输入已完成 `Tidy`。`minecraft:unknown` 固定返回 `^uint32(1)`。

`encoder-bedrock-block-props` 使用 `unsafe.Slice(unsafe.StringData(s), len(s))` 避免额外拷贝，严禁使用旧式的 `*(*[]byte)(unsafe.Pointer(&s))` 转换。

## 验证命令

在仓库根目录执行：

```sh
GOWORK=off go test -count=1 -race ./...
GOWORK=off go vet ./...
```

更改离线生成逻辑时，还需验证：

```sh
GOWORK=off go build ./resourcegen/compile
```

跨版本回归测试默认会在临时目录生成 Java 26.3 和 Bedrock 26.60 的完整输入（需要 `uv`）。已有同版本资源时可设置环境变量 `NEOMEGA_BLOCK_TABLES` 指向该目录以复用。分发生成资源时须保留 `resourcegen/pymc/NOTICE.md`。
