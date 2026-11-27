package integration_test

import (
	"testing"

	"neomega-blocks/ir"
)

func TestMissingPropertiesUseCanonicalDefaults(t *testing.T) {
	cases := []struct {
		name    string
		input   ir.IRBlock
		canon   func(ir.IRBlock) (ir.IRBlock, bool)
		convert func(ir.IRBlock) (ir.IRBlock, bool)
	}{
		{"java", `minecraft:jungle_fence_gate ["open"="true"]`, cross.JavaDefaults.Convert, cross.ConvertFromJava},
		{"bedrock", `minecraft:dropper ["facing_direction"=0]`, cross.BedrockDefaults.Convert, updater.Convert},
		{"to java", `minecraft:orange_glazed_terracotta []`, cross.BedrockDefaults.Convert, cross.ConvertToJava},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			full, ok := tc.canon(tc.input)
			if !ok {
				t.Fatal("missing defaults")
			}
			got, ok := tc.convert(tc.input)
			if !ok {
				t.Fatal("missing-property input rejected")
			}
			want, ok := tc.convert(full)
			if !ok || got != want {
				t.Fatalf("partial: %s; complete: %s (%v)", got, want, ok)
			}
		})
	}
}

func TestWallPostRoundTrip(t *testing.T) {
	for _, post := range []string{"true", "false"} {
		source := ir.IRBlock(`minecraft:cobblestone_wall ["wall_post_bit"=` + post + `]`)
		java, ok := cross.ConvertToJava(source)
		if !ok {
			t.Fatal("wall conversion failed")
		}
		if got := java.States().GetDefault("up", nil); got != post {
			t.Fatalf("got up=%v, want %s", got, post)
		}
		back, ok := cross.ConvertFromJava(java)
		if !ok {
			t.Fatal("wall reverse conversion failed")
		}
		want, _ := cross.BedrockDefaults.Convert(source)
		if back != want {
			t.Fatalf("got %s, want %s", back, want)
		}
	}
}
