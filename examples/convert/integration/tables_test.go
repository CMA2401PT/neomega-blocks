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
	cross         *blockconv.CrossEdition
	updater       *blockconv.BlockUpdater[uint32, ir.IRBlock]
	schematic     *blockconv.SchematicBedrock
	directJava    blockconv.SchematicJava
	legacyPalette *blockconv.LegacyPalette
	waterlogged   *blockconv.WaterloggedStates
	schema        blockconv.Schema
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
	cross = tables.CrossEdition()
	updater = exampletables.Must(blockconv.NewBlockUpdater(tables.Read("2_bedrock_fan_in.bin"), cross.Bedrock, cross.BedrockDefaults))
	schematic = exampletables.Must(blockconv.NewSchematicBedrock(tables.Read("6_schematic_fan_in.bin"), cross.Bedrock))
	directJava = exampletables.Must(blockconv.NewSchematicJava(tables.Read("7_schematic_to_java.json.gz")))
	legacyPalette = exampletables.Must(blockconv.NewLegacyPalette(tables.Read("4_block_data.bin"), tables.Read("5_legacy_blocks.bin")))
	waterlogged = blockconv.NewWaterloggedStates(tables.Read("java_states.list"), tables.Read("java_compatibility.list"))
	schema = blockconv.NewSchema(tables.Read("java_block_schema.list"))
	code := m.Run()
	if temporary != "" {
		os.RemoveAll(temporary)
	}
	os.Exit(code)
}
