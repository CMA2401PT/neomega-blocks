// Package blockconv 使用调用方提供的方块表执行运行时状态查询、默认属性归一化、
// 同侧版本升级、跨侧（Java 与 Bedrock）转换、含水状态还原、旧版物品 aux 解码与原理图转换。
//
// 核心入口类型：
//   - NewHashToBlock：展开 BNS2 紧凑名称表为只读 map[H]B，供多个转换器共享。
//   - CanonBlock / NewCanonBlock：按目标版本默认属性补齐缺参并清理多余键。
//   - BlockUpdater / NewBlockUpdater：同侧历史状态升级（先目标直击、再历史映射、最后 Canon）。
//   - BlockConverter / NewBlockConverter：单向跨侧转换（先原始查表、再 Canon 查表）。
//   - WaterloggedStates / NewWaterloggedStates：按哈希还原含水状态或归一化为干态。
//   - Schema / NewSchema：查询方块属性取值域与默认值。
//   - LegacyPalette / NewLegacyPalette：解释旧版 Bedrock 物品名称与 aux 编号。
//   - SchematicJava / SchematicBedrock：解释旧版 Schematic 数字 ID 与 meta。
//
// 同一进程可同时加载多个目标版本；构造后的查询对象与目标索引应只读共享。
package blockconv
