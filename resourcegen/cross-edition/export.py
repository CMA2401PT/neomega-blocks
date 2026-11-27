from pathlib import Path
from pymc.states import all_blocks, iter_full_blocks, block_to_blockstr, translations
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

    output_translator, output_iter = all_blocks("java", java)
    with (work / "fan_out_java_allowed.list").open("w") as f:
        for java_block, _ in output_iter:
            f.write(f"{block_to_blockstr(java_block)}\n")

    input_translator, input_iter = all_blocks("bedrock", bedrock)
    with (work / "fan_out_java.mapping").open("w") as f:
        for bedrock_block, block_with_default in input_iter:
            input_str: str = block_to_blockstr(bedrock_block)
            uni_block, _, ok = input_translator.to_universal(
                block_with_default,
                force_blockstate=True,
            )
            out_block, _, ok = output_translator.from_universal(
                uni_block,
                force_blockstate=True,
            )
            output_str = block_to_blockstr(out_block)
            f.write(f"{input_str}#{output_str}\n")
