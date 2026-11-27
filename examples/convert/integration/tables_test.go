package integration_test

import (
	"os"
	"os/exec"
	"testing"

	"neomega-blocks/blockconv"
	"neomega-blocks/examples/internal/exampletables"
	"neomega-blocks/ir"
)

var (
	javaToBedrock, bedrockToJava  *blockconv.BlockConverter
	javaDefaults, bedrockDefaults *blockconv.CanonBlock[ir.IRBlock]
	bedrockTarget                 *blockconv.HashToBlock[uint32, ir.IRBlock]
	updater                       *blockconv.BlockUpdater[uint32, ir.IRBlock]
	schematic                     *blockconv.SchematicBedrock
	directJava                    blockconv.SchematicJava
	legacyPalette                 *blockconv.LegacyPalette
	waterlogged                   *blockconv.WaterloggedStates
	schema                        blockconv.Schema
)

func TestMain(m *testing.M) {
	dir := os.Getenv("NEOMEGA_BLOCK_TABLES")
	temporary := ""
	if dir == "" {
		var err error
		dir, err = os.MkdirTemp("", "neomega-block-tests-")
		if err != nil {
			panic(err)
		}
		temporary = dir
		command := exec.Command("uv", "run", "--locked", "--project", "../../..", "python", "../../../resourcegen/generate.py", "--java", "26.3", "--bedrock", "26.60", "--out", dir)
		command.Stderr = os.Stderr
		if err := command.Run(); err != nil {
			os.RemoveAll(temporary)
			panic(err)
		}
	}
	tables := exampletables.Directory(dir)
	bedrockTarget = exampletables.Must(blockconv.NewHashToBlock[uint32, ir.IRBlock](tables.Read("bedrock_hash_to_block.bin")))
	javaTarget := exampletables.Must(blockconv.NewHashToBlock[uint32, ir.IRBlock](tables.Read("java_hash_to_block.bin")))
	javaDefaults = exampletables.Must(blockconv.NewCanonBlock[ir.IRBlock](tables.Read("java_default_properties.json")))
	bedrockDefaults = exampletables.Must(blockconv.NewCanonBlock[ir.IRBlock](tables.Read("bedrock_default_properties.json")))
	javaToBedrock = exampletables.Must(blockconv.NewBlockConverter(tables.Read("java_hash_to_bedrock_hash.bin"), javaDefaults, bedrockTarget))
	bedrockToJava = exampletables.Must(blockconv.NewBlockConverter(tables.Read("bedrock_hash_to_java_hash.bin"), bedrockDefaults, javaTarget))
	updater = exampletables.Must(blockconv.NewBlockUpdater(tables.Read("bedrock_block_upgrades.bin"), bedrockTarget, bedrockDefaults))
	schematic = exampletables.Must(blockconv.NewSchematicBedrock(tables.Read("schematic_id_meta_to_bedrock_hash.bin"), bedrockTarget))
	directJava = exampletables.Must(blockconv.NewSchematicJava(tables.Read("schematic_id_meta_to_java_block.json.gz")))
	legacyPalette = exampletables.Must(blockconv.NewLegacyPalette(tables.Read("bedrock_legacy_name_aux_to_hash.bin"), tables.Read("bedrock_legacy_palette_by_hash.bin")))
	waterlogged = blockconv.NewWaterloggedStates(tables.Read("java_states.list"), tables.Read("java_compatibility.list"))
	schema = blockconv.NewSchema(tables.Read("java_block_schema.list"))
	code := m.Run()
	if temporary != "" {
		os.RemoveAll(temporary)
	}
	os.Exit(code)
}
