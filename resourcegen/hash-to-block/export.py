from pathlib import Path
from pymc.states import Block, block_to_blockstr, iter_full_blocks


def generate(
    *, java: tuple[int, ...] | None, bedrock: tuple[int, ...] | None, work: Path, out: Path
) -> None:
    # 单层全集将水交给独立层表达；完整含水状态另供往返分析。
    if java is not None:
        dry_states: set[str] = {
            block_to_blockstr(
                Block(
                    block.namespace,
                    block.base_name,
                    {
                        key: value
                        for key, value in block.properties.items()
                        if key != "waterlogged"
                    },
                )
            )
            for block in iter_full_blocks("java", java)
        }
        (out / "java_states.list").write_text(
            "".join(f"{state}\n" for state in sorted(dry_states))
        )
    # Bedrock 的原始 NBT 类型随 specification 保留，Go 用它计算网络哈希。
    if bedrock is None:
        return
    with (work / "bedrock_states.list").open("w") as f:
        for block in iter_full_blocks("bedrock", bedrock):
            f.write(f"{block_to_blockstr(block)}\n")
