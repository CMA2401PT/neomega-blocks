from pymc.states import iter_block_schema, schema_line
from pathlib import Path


def generate(*, version: tuple[int, ...], out: Path) -> None:
    with (out / "java_block_schema.list").open("w") as f:
        for name, properties, defaults in iter_block_schema("java", version):
            f.write(f"{schema_line(name, properties, defaults)}\n")


if __name__ == "__main__":
    import argparse
    from pymc.states import translations

    parser = argparse.ArgumentParser(
        description="导出指定 Java 版本的属性，用于验证块物品。"
    )
    parser.add_argument("--java", required=True)
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    parts = tuple(map(int, args.java.split(".")))
    version = parts + (0,) * (3 - len(parts))
    if version not in translations.version_numbers("java"):
        raise ValueError(f"PyMCTranslate 没有 Java {args.java} 的状态定义")
    args.out.mkdir(parents=True, exist_ok=True)
    generate(version=version, out=args.out)
