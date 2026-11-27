"""按各侧的来源版本生成规范化所需的默认属性。"""

import json
from pathlib import Path

from pymc.states import translations


def defaults(platform: str, version: tuple[int, ...]) -> dict[str, dict[str, str]]:
    translator = translations.get_version(platform, version).block
    return {
        f"minecraft:{name}": translator.get_specification(
            namespace="minecraft", base_name=name, force_blockstate=True
        ).get("defaults", {})
        for name in translator.base_names(namespace="minecraft", force_blockstate=True)
    }


def generate(
    *, bedrock: tuple[int, ...] | None, java_sources: list[tuple[int, ...]], work: Path
) -> None:
    # 默认值依赖目标版本。按旧到新的顺序覆盖，使同名方块保留最新解释。
    java_defaults: dict[str, dict[str, str]] = {}
    for version in sorted(java_sources):
        java_defaults.update(defaults("java", version))
    if java_sources:
        (work / "java_defaults.json").write_text(json.dumps(java_defaults, sort_keys=True) + "\n")
    if bedrock is not None:
        values = defaults("bedrock", bedrock)
        (work / "bedrock_defaults.json").write_text(json.dumps(values, sort_keys=True) + "\n")
