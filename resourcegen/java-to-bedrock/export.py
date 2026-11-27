from pathlib import Path
from pymc.states import iter_full_blocks, block_to_blockstr, translations
from pymc.history import gen_fan_in


def generate(
    *,
    java: tuple[int, ...],
    bedrock: tuple[int, ...],
    sources: list[tuple[int, ...]],
    work: Path,
) -> None:
    gen_fan_in(
        output_file=work / "fan_in_java.mapping",
        platform="java",
        output_translator=translations.get_version("bedrock", bedrock).block,
        versions=sources,
    )
    with (work / "hub_java_states.list").open("w") as f:
        for java_block in iter_full_blocks("java", java):
            f.write(f"{block_to_blockstr(java_block)}\n")
