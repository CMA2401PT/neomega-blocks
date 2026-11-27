# 从目标版本生成方块表

应用通过 `--topic` 选择需要的查询能力，指定版本和 `--out` 目录。生成器从 PyMCTranslate 导出带类型的方块状态，再用 Go 将查询所需的数据编译成索引。中间文件默认放在临时目录，使用 `--work` 可以保留候选映射，逐条检查转换结果。

下面的命令从 neomega-blocks 根目录执行。指定单侧能力时只传所需一侧的版本，跨侧转换和旧 Schematic 需要两侧版本。可以重复指定 `--topic`；省略时生成全套能力。

```sh
tables=$(mktemp -d)
uv run --locked python resourcegen/generate.py --topic java-to-bedrock \
    --java 26.3 --bedrock 26.60 --out "$tables"
```

| 主题 | 从哪里生成、为什么需要这些输入 | 可交给应用的文件 |
| --- | --- | --- |
| `hash-to-block` | 枚举所选一侧 specification 中属性的笛卡尔积。Bedrock 保留 NBT 数值类型，Java 单层全集剥离含水属性。 | Bedrock 的 `bedrock_hash_to_block.bin`；Java 的 `java_states.list`，选择此主题时也生成 `java_hash_to_block.bin`。 |
| `canon` | Bedrock 读取目标版本的默认属性。Java 同名属性采用较新版本的默认值，以便识别旧输入。 | `bedrock_default_properties.json`、`java_default_properties.json` |
| `block-updater` | 历史版本经 Universal 中间表示转到本侧目标。相同的源状态采用最近的解释。Java 的映射在单层方块上生成。 | Bedrock 的 `bedrock_block_upgrades.bin` 或 Java 的 `java_compatibility.list`，以及所需的目标状态表。 |
| [java-to-bedrock](java-to-bedrock) | 将 Java 当前和历史写法映射到选定的 Bedrock 状态，包含墙和悬挂告示牌的规则。 | `java_default_properties.json`、`java_hash_to_bedrock_hash.bin`、`bedrock_hash_to_block.bin` |
| [bedrock-to-java](bedrock-to-java) | 从 Bedrock 输入独立生成映射，并核对目标哈希可以还原成预期的 Java 单层状态。 | `bedrock_default_properties.json`、`bedrock_hash_to_java_hash.bin`、`java_hash_to_block.bin` |
| `java-schema` | 读取所选 Java 版本的属性取值域。独立水层由调用方处理。 | `java_block_schema.list` |
| `legacy-aux` | 读取本目录下 [legacy-aux/block_palette.json](legacy-aux/block_palette.json) 中的历史 aux 编号及对应状态。这个编号来自原调色板，单靠枚举目标版本的属性无法还原。 | `bedrock_legacy_name_aux_to_hash.bin`、`bedrock_legacy_palette_by_hash.bin` |
| `schematic` | 从 [schematic/schematic.json](schematic/schematic.json) 读取旧数字编号对应的 Java 状态。复用 Java 历史映射和跨侧映射，分别生成直达 Java 和转入 Bedrock 的结果。 | `schematic_id_meta_to_bedrock_hash.bin`、`schematic_id_meta_to_java_block.json.gz` 及其依赖表。 |

例如，只为 Java 1.21.4 生成严格哈希查询表后，可以直接用库自带的查询示例读取它。两侧共用一个构造函数。

```sh
uv run --locked python resourcegen/generate.py --topic hash-to-block --java 1.21.4 --out "$tables"
go run ./examples/hash-to-block -table "$tables/java_hash_to_block.bin"
```

需要检查往返损失时，保留生成过程中的 Java 完整状态。下面的程序逐项比对同一套资源的输入和往返结果。

```sh
work=$(mktemp -d)
uv run --locked python resourcegen/generate.py --topic java-to-bedrock --topic bedrock-to-java \
    --java 26.3 --bedrock 26.60 --work "$work" --out "$tables"
go run ./examples/java-roundtrip -states "$work/hub_java_states.list" -tables "$tables"
```

各应用在自己的 `resources/versions.json` 中选择版本，并在应用目录运行 `go generate ./resources` 重新生成发布资源。PyMCTranslate 的来源和许可随[共用的提取代码](pymc/NOTICE.md)保存。
