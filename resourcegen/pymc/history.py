from pathlib import Path
import PyMCTranslate
from pymc.states import all_blocks, block_to_blockstr


def gen_fan_in(
    output_file: Path,
    platform: str,
    output_translator: PyMCTranslate.BlockTranslator,
    versions: list[tuple[int, ...]],
):
    exist: set[str] = set()
    with open(output_file, "w") as f:
        for version_number in sorted(versions, reverse=True):
            # 相同输入在多个版本出现时，保留最新的解释。
            print(version_number)
            translater, block_iter = all_blocks(platform, version_number)
            for block, block_with_default in block_iter:
                blk_str: str = block_to_blockstr(block)
                if blk_str in exist:
                    continue
                exist.add(blk_str)
                uni_block = translater.to_universal(
                    block_with_default,
                    force_blockstate=True,
                )[0]
                out_block = output_translator.from_universal(
                    uni_block,
                    force_blockstate=True,
                )[0]
                out_str = block_to_blockstr(out_block)
                f.write(f"{blk_str}#{out_str}\n")
