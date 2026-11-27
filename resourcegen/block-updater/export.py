from pathlib import Path
from pymc.history import gen_fan_in
from pymc.states import translations


def generate(
    *, target: tuple[int, ...], sources: list[tuple[int, ...]], work: Path
) -> None:
    gen_fan_in(
        output_file=work / "fan_in_bedrock.mapping",
        platform="bedrock",
        output_translator=translations.get_version("bedrock", target).block,
        versions=sources,
    )
