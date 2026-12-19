# resourcegen 资源生成说明

`resourcegen` 是 `neomega-blocks` 的离线方块表构建管线。应用通过 `--topic` 选择所需主题，指定目标版本与 `--out` 输出目录。生成器先由 Python 从 PyMCTranslate 导出带类型的方块状态，再由 Go 编译成运行时所需的紧凑二进制表或文本表。默认中间文件保存在临时目录；传入 `--work` 可保留中间候选映射用于逐条核对。

以下命令均在仓库根目录执行。单侧主题只需指定对应一侧版本；跨侧转换与旧 Schematic 主题需要同时指定两侧版本。可重复传入 `--topic`，省略时生成全部主题。

```sh
tables=$(mktemp -d)
uv run --locked python resourcegen/generate.py --topic java-to-bedrock \
    --java 26.3 --bedrock 26.60 --out "$tables"
```

## 主题与产物

| 主题 | 输入与构建逻辑 | 产物文件 |
| --- | --- | --- |
| `hash-to-block` | 枚举所选一侧 specification 中属性取值的笛卡尔积；Bedrock 保留 NBT 数值类型，Java 单层全集剥离 `waterlogged` | `bedrock_hash_to_block.bin`；Java 侧生成 `java_states.list` 与 `java_hash_to_block.bin` |
| `canon` | Bedrock 读取目标版本默认属性；Java 同名属性采用较新版本默认值以兼容旧输入 | `bedrock_default_properties.json`、`java_default_properties.json` |
| `block-updater` | 历史版本经 Universal 中间表示映射到目标版本，同源状态取最近解释；Java 侧在单层方块上生成 | `bedrock_block_upgrades.bin` 或 `java_compatibility.list`，以及目标状态表 |
| `java-to-bedrock` | 将 Java 当前与历史写法映射到目标 Bedrock 状态，包含墙与悬挂告示牌的特殊规则 | `java_default_properties.json`、`java_hash_to_bedrock_hash.bin`、`bedrock_hash_to_block.bin` |
| `bedrock-to-java` | 从 Bedrock 输入独立生成映射，并校验目标哈希可还原为预期的 Java 单层状态 | `bedrock_default_properties.json`、`bedrock_hash_to_java_hash.bin`、`java_hash_to_block.bin` |
| `java-schema` | 读取目标 Java 版本的属性取值域与默认值 | `java_block_schema.list` |
| `legacy-aux` | 读取 `resourcegen/legacy-aux/block_palette.json` 中的历史 `aux` 编号与对应状态 | `bedrock_legacy_name_aux_to_hash.bin`、`bedrock_legacy_palette_by_hash.bin` |
| `schematic` | 读取 `resourcegen/schematic/schematic.json` 中旧数字 ID 对应的 Java 状态，复用 Java 历史与跨侧映射 | `schematic_id_meta_to_bedrock_hash.bin`、`schematic_id_meta_to_java_block.json.gz` 及其依赖表 |

## 常用示例

为 Java 1.21.4 生成严格哈希查询表并用示例程序验证：

```sh
uv run --locked python resourcegen/generate.py --topic hash-to-block --java 1.21.4 --out "$tables"
GOWORK=off go run ./examples/hash-to-block -table "$tables/java_hash_to_block.bin"
```

保留中间 Java 完整状态并分析往返转换损失：

```sh
work=$(mktemp -d)
uv run --locked python resourcegen/generate.py --topic java-to-bedrock --topic bedrock-to-java \
    --java 26.3 --bedrock 26.60 --work "$work" --out "$tables"
GOWORK=off go run ./examples/java-roundtrip -states "$work/hub_java_states.list" -tables "$tables"
```

## 目录说明

- `resourcegen/files.go`：定义 `Directories`、`Must` 等共用路径与读写辅助函数。
- `resourcegen/compile`：汇总各主题 Go 编译步骤的入口程序。
- `resourcegen/generate.py`：顶层 Python 调度脚本。
- `resourcegen/pymc/NOTICE.md`：PyMCTranslate 的来源声明与许可文本，随生成资源一同分发。
