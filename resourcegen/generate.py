"""按主题生成调用方所选版本的方块查询表。"""

from __future__ import annotations

import argparse
from pathlib import Path
import runpy
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
TOPICS = ("hash-to-block", "canon", "java-schema", "block-updater", "cross-edition", "legacy-aux", "schematic")


def version(text: str) -> tuple[int, ...]:
    parts = tuple(map(int, text.split(".")))
    return parts + (0,) * (3 - len(parts))


def generate(*, java: tuple[int, ...] | None, bedrock: tuple[int, ...] | None,
             topics: set[str], work: Path, out: Path) -> None:
    # Schematic 的两种输出分别依赖跨侧转换和 Java 单层升级。
    cross = bool(topics & {"cross-edition", "schematic"})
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
    compile_steps = []

    def export(script: str, **options) -> None:
        runpy.run_path(str(ROOT / "resourcegen" / script))["generate"](**options)

    if cross or topics & {"hash-to-block", "block-updater"}:
        export("hash-to-block/export.py", java=java, bedrock=bedrock, work=work, out=out)
        if bedrock is not None:
            compile_steps.append("bedrock-hashes")
        if java is not None and "hash-to-block" in topics:
            compile_steps.append("java-hashes")
    if cross or "canon" in topics or ("block-updater" in topics and bedrock is not None):
        export("canon/export.py", bedrock=bedrock, java_sources=history.get("java", []), work=work)
        if bedrock is not None:
            compile_steps.append("bedrock-defaults")
        if java is not None:
            compile_steps.append("java-defaults")
    if "java-schema" in topics:
        export("java-schema/export.py", version=java, out=out)
    if java is not None and topics & {"schematic", "block-updater"}:
        export("block-updater/java.py", target_version=java, sources=history["java"],
               output=out / "java_compatibility.list", report_path=work / "java_compatibility_report.json")
    if bedrock is not None and "block-updater" in topics:
        export("block-updater/export.py", target=bedrock, sources=history["bedrock"], work=work)
        compile_steps.append("block-updater")
    if cross:
        export("cross-edition/export.py", java=java, bedrock=bedrock, sources=history["java"], work=work)
        compile_steps.append("cross-edition")
    compile_steps.extend(topic for topic in ("legacy-aux", "schematic") if topic in topics)
    if compile_steps:
        subprocess.run(
            ["go", "run", "./resourcegen/compile", "-work", work, "-out", out, *compile_steps],
            cwd=ROOT, check=True,
        )


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--java", type=version)
    parser.add_argument("--bedrock", type=version)
    parser.add_argument("--topic", action="append", choices=TOPICS)
    parser.add_argument("--out", required=True, type=Path)
    parser.add_argument("--work", type=Path, help="保留候选映射和完整状态清单以供检查")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as temporary:
        generate(java=args.java, bedrock=args.bedrock, topics=set(args.topic or TOPICS),
                 work=(args.work or Path(temporary)).resolve(), out=args.out.resolve())
