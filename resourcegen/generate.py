"""按主题生成调用方所选版本的方块查询表。"""

from __future__ import annotations

import argparse
from pathlib import Path
import runpy
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
TOPICS = (
    "hash-to-block",
    "canon",
    "java-schema",
    "block-updater",
    "java-to-bedrock",
    "bedrock-to-java",
    "legacy-aux",
    "schematic",
)


def version(text: str) -> tuple[int, ...]:
    parts = tuple(map(int, text.split(".")))
    return parts + (0,) * (3 - len(parts))


# 一个方向的运行时输入只有源默认属性、方向映射和目标哈希索引。
JAVA_TO_BEDROCK = {
    "java_default_properties.json",
    "java_hash_to_bedrock_hash.bin",
    "bedrock_hash_to_block.bin",
}
BEDROCK_TO_JAVA = {
    "bedrock_default_properties.json",
    "bedrock_hash_to_java_hash.bin",
    "java_hash_to_block.bin",
}


def output_files(*, topics: set[str], java: bool, bedrock: bool) -> set[str]:
    files = set()
    if "java-to-bedrock" in topics:
        files.update(JAVA_TO_BEDROCK)
    if "bedrock-to-java" in topics:
        files.update(BEDROCK_TO_JAVA)
    if "schematic" in topics:
        files.update(JAVA_TO_BEDROCK)
        files.update(
            (
                "java_states.list",
                "java_compatibility.list",
                "schematic_id_meta_to_bedrock_hash.bin",
                "schematic_id_meta_to_java_block.json.gz",
            )
        )
    if "legacy-aux" in topics:
        files.update(
            (
                "bedrock_legacy_name_aux_to_hash.bin",
                "bedrock_legacy_palette_by_hash.bin",
            )
        )
    if "java-schema" in topics:
        files.add("java_block_schema.list")
    if "hash-to-block" in topics:
        if bedrock:
            files.add("bedrock_hash_to_block.bin")
        if java:
            files.update(("java_hash_to_block.bin", "java_states.list"))
    if "canon" in topics:
        if bedrock:
            files.add("bedrock_default_properties.json")
        if java:
            files.add("java_default_properties.json")
    if "block-updater" in topics:
        if bedrock:
            files.update(
                (
                    "bedrock_block_upgrades.bin",
                    "bedrock_default_properties.json",
                    "bedrock_hash_to_block.bin",
                )
            )
        if java:
            files.update(("java_states.list", "java_compatibility.list"))
    return files


def generate(
    *,
    java: tuple[int, ...] | None,
    bedrock: tuple[int, ...] | None,
    topics: set[str],
    work: Path,
    out: Path,
) -> None:
    # Schematic 的两种输出分别依赖跨侧转换和 Java 单层升级。
    from_java = bool(topics & {"java-to-bedrock", "schematic"})
    to_java = "bedrock-to-java" in topics
    cross = from_java or to_java
    if cross and (java is None or bedrock is None):
        raise ValueError("跨侧和 Schematic 转换需要同时指定 --java 和 --bedrock")
    if "java-schema" in topics and java is None:
        raise ValueError("Java 属性域需要指定 --java")
    if topics - {"legacy-aux"} and java is None and bedrock is None:
        raise ValueError("请指定所需一侧的目标版本 --java 或 --bedrock")
    history = {}
    for side, target in (("java", java), ("bedrock", bedrock)):
        if target is not None:
            from pymc.states import translations

            versions = translations.version_numbers(side)
            if target not in versions:
                raise ValueError(f"PyMCTranslate 没有 {side} {target} 的状态定义")
            history[side] = [v for v in versions if v <= target]

    work.mkdir(parents=True, exist_ok=True)
    out.mkdir(parents=True, exist_ok=True)
    # 编译还会读取源候选和另一侧的默认属性。只有使用者选定的产物会交付到 out。
    compiled = work / "compiled"
    compiled.mkdir(exist_ok=True)
    compile_steps = []

    def export(script: str, **options) -> None:
        runpy.run_path(str(ROOT / "resourcegen" / script))["generate"](**options)

    if cross or topics & {"hash-to-block", "block-updater"}:
        export(
            "hash-to-block/export.py",
            java=java
            if to_java or topics & {"hash-to-block", "block-updater", "schematic"}
            else None,
            bedrock=bedrock,
            work=work,
            out=compiled,
        )
        if bedrock is not None and (
            from_java or topics & {"hash-to-block", "block-updater"}
        ):
            compile_steps.append("bedrock-hashes")
        if java is not None and (to_java or "hash-to-block" in topics):
            compile_steps.append("java-hashes")
    if (
        cross
        or "canon" in topics
        or ("block-updater" in topics and bedrock is not None)
    ):
        export(
            "canon/export.py",
            bedrock=bedrock,
            java_sources=history.get("java", []),
            work=work,
        )
        if bedrock is not None:
            compile_steps.append("bedrock-defaults")
        if java is not None and (from_java or "canon" in topics):
            compile_steps.append("java-defaults")
    if "java-schema" in topics:
        export("java-schema/export.py", version=java, out=compiled)
    if java is not None and topics & {"schematic", "block-updater"}:
        export(
            "block-updater/java.py",
            target_version=java,
            sources=history["java"],
            output=compiled / "java_compatibility.list",
            report_path=work / "java_compatibility_report.json",
        )
    if bedrock is not None and "block-updater" in topics:
        export(
            "block-updater/export.py",
            target=bedrock,
            sources=history["bedrock"],
            work=work,
        )
        compile_steps.append("block-updater")
    if from_java:
        export(
            "java-to-bedrock/export.py",
            java=java,
            bedrock=bedrock,
            sources=history["java"],
            work=work,
        )
        compile_steps.append("java-to-bedrock")
    if to_java:
        export("bedrock-to-java/export.py", java=java, bedrock=bedrock, work=work)
        compile_steps.append("bedrock-to-java")
    compile_steps.extend(
        topic for topic in ("legacy-aux", "schematic") if topic in topics
    )
    if compile_steps:
        subprocess.run(
            [
                "go",
                "run",
                "./resourcegen/compile",
                "-work",
                work,
                "-out",
                compiled,
                *compile_steps,
            ],
            cwd=ROOT,
            check=True,
        )
    for name in sorted(
        output_files(topics=topics, java=java is not None, bedrock=bedrock is not None)
    ):
        shutil.copyfile(compiled / name, out / name)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--java", type=version)
    parser.add_argument("--bedrock", type=version)
    parser.add_argument("--topic", action="append", choices=TOPICS)
    parser.add_argument("--out", required=True, type=Path)
    parser.add_argument("--work", type=Path, help="保留候选映射和完整状态清单以供检查")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as temporary:
        generate(
            java=args.java,
            bedrock=args.bedrock,
            topics=set(args.topic or TOPICS),
            work=(args.work or Path(temporary)).resolve(),
            out=args.out.resolve(),
        )
