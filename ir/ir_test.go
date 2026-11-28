package ir

import "testing"

func TestName(t *testing.T) {
	blk := IRBlock("minecraft:block []")
	if blk.NameWithNameSpace() != "minecraft:block" {
		t.FailNow()
	}
	blk = IRBlock("minecraft:block")
	if blk.NameWithNameSpace() != "minecraft:block" {
		t.FailNow()
	}
	blk = IRBlock("minecraft:block")
	if blk.ShortName() != "block" {
		t.FailNow()
	}
	blk = IRBlock("block")
	if blk.ShortName() != "block" {
		t.FailNow()
	}

	blk = IRBlock("minecraft:block []")
	if blk.ShortName() != "block" {
		t.FailNow()
	}
	blk = IRBlock("block []")
	if blk.ShortName() != "block" {
		t.FailNow()
	}

	blk = IRBlock("minecraft:block")
	if blk.NameSpace() != "minecraft" {
		t.FailNow()
	}
	blk = IRBlock("block")
	if blk.NameSpace() != "" {
		t.FailNow()
	}

	blk = IRBlock("minecraft:block []")
	if blk.NameSpace() != "minecraft" {
		t.FailNow()
	}
	blk = IRBlock("block []")
	if blk.NameSpace() != "" {
		t.FailNow()
	}

	blk = IRBlock("block")
	if blk.States() != "[]" {
		t.FailNow()
	}

	blk = IRBlock(`block ["key1"="???"]`)
	if blk.States() != `["key1"="???"]` {
		t.FailNow()
	}
}

func TestIRStatesIsTidy(t *testing.T) {
	cases := []struct {
		states IRStates
		want   bool
	}{
		{states: `[]`, want: true},
		{states: `["a"=1,"b"=2]`, want: true},
		{states: `["a"="x y","b"=false]`, want: true},
		{states: `["a"=1,"a"=2]`, want: true},
		{states: `["b"=2,"a"=1]`, want: false},
		{states: `[ "a"=1]`, want: false},
		{states: `["a" =1]`, want: false},
		{states: `["a"= 1]`, want: false},
		{states: `["a"=1 ]`, want: false},
		{states: `["a"=1, "b"=2]`, want: false},
		{states: `["a"=]`, want: false},
	}

	for _, c := range cases {
		got := c.states.IsTidy()
		if got != c.want {
			t.Fatalf("IsTidy(%q) = %v, want %v", c.states, got, c.want)
		}
	}
}

func TestIRStatesIsValid(t *testing.T) {
	cases := []struct {
		states IRStates
		want   bool
	}{
		{states: `[]`, want: true},
		{states: `[ ]`, want: true},
		{states: `[
		]`, want: true},
		{states: `["a"=1]`, want: true},
		{states: `["b"=2,"a"=1]`, want: true},
		{states: `["a"=1,"b"=true,"c"=false]`, want: true},
		{states: `["a"=1,"b"="x","c"=-12]`, want: true},
		{states: `["a"=1,]`, want: true},
		{states: `["a"=1 , ]`, want: true},
		{states: `["a"=1,"b"=2,]`, want: true},
		{states: ` [ "a" = 1 , "b" = false , ] `, want: true},
		{states: `["a"="x\\\"y"]`, want: true},
		{states: `["a"="x,y"]`, want: true},
		{states: `["a"=""]`, want: true},
		{states: `["a"=-2147483648]`, want: true},
		{states: `["a"=true,"b"=false]`, want: true},
		{states: `["a"=2147483647]`, want: true},
		{states: `["a"=2147483648]`, want: false},
		{states: `["a"=-2147483649]`, want: false},
		{states: `["a"=]`, want: false},
		{states: `["a"=x]`, want: false},
		{states: `["a"=True]`, want: false},
		{states: `["a"=1,,]`, want: false},
		{states: `["a"=1,, "b"=2]`, want: false},
		{states: `["a"=1 "b"=2]`, want: false},
		{states: `["a"=1, "b"=]`, want: false},
		{states: `["a"="x]`, want: false},
		{states: `["a"="x\q"]`, want: false},
		{states: `[a=1]`, want: false},
		{states: `[""=1]`, want: true},
		{states: `["a"=01]`, want: true},
		{states: `a=1`, want: false},
	}

	for _, c := range cases {
		got := c.states.IsValid()
		if got != c.want {
			t.Fatalf("IsValid(%q) = %v, want %v", c.states, got, c.want)
		}
	}
}

func TestIRStatesTidy(t *testing.T) {
	cases := []struct {
		in   IRStates
		want IRStates
	}{
		{in: `[]`, want: `[]`},
		{in: `[ ]`, want: `[]`},
		{in: ` [ ] `, want: ` [ ] `}, // invalid (leading/trailing outside brackets), keep original
		{in: `["b"=2,"a"=1]`, want: `["a"=1,"b"=2]`},
		{in: ` [ "b" = 2 , "a" = 1 ] `, want: ` [ "b" = 2 , "a" = 1 ] `}, // invalid, keep original
		{in: `["b" = 2 , "a" = 1]`, want: `["a"=1,"b"=2]`},
		{in: `[" k e y " = " v a l " ]`, want: `[" k e y "=" v a l "]`},
		{in: `["b"= true ,"a"= false]`, want: `["a"=false,"b"=true]`},
		{in: `["a"=1,]`, want: `["a"=1]`},
	}

	for _, c := range cases {
		got := c.in.Tidy()
		if got != c.want {
			t.Fatalf("Tidy(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestIRStatesCanon(t *testing.T) {
	cases := []struct {
		name string
		in   IRStates
		std  IRStates
		want IRStates
	}{
		{
			name: "keep overlap add missing remove extra",
			in:   `["a"=2,"x"=9]`,
			std:  `["a"=1,"b"=false]`,
			want: `["a"=2,"b"=false]`,
		},
		{
			name: "fill from std when missing",
			in:   `[]`,
			std:  `["b"=false,"a"=1]`,
			want: `["a"=1,"b"=false]`,
		},
		{
			name: "std empty means remove all",
			in:   `["a"=1,"b"=2]`,
			std:  `[]`,
			want: `[]`,
		},
		{
			name: "accept non tidy order",
			in:   `["b"=true,"a"=2]`,
			std:  `["a"=1,"b"=false]`,
			want: `["a"=2,"b"=true]`,
		},
		{
			name: "coerce string number to int32",
			in:   `["a"="3"]`,
			std:  `["a"=1]`,
			want: `["a"=3]`,
		},
		{
			name: "coerce string true to int32",
			in:   `["a"="true"]`,
			std:  `["a"=7]`,
			want: `["a"=1]`,
		},
		{
			name: "coerce string true to bool-int8",
			in:   `["a"="true"]`,
			std:  `["a"=false]`,
			want: `["a"=true]`,
		},
		{
			name: "coerce int32 one to bool-int8",
			in:   `["a"=1]`,
			std:  `["a"=false]`,
			want: `["a"=true]`,
		},
		{
			name: "fallback to orig when coercion fails",
			in:   `["a"="abc"]`,
			std:  `["a"=5]`,
			want: `["a"="abc"]`,
		},
		{
			name: "invalid states keep original",
			in:   `bad`,
			std:  `["a"=1]`,
			want: `bad`,
		},
		{
			name: "invalid std keep original",
			in:   `["a"=2]`,
			std:  `bad`,
			want: `["a"=2]`,
		},
	}

	for _, c := range cases {
		if got := c.in.Canon(c.std); got != c.want {
			t.Fatalf("%s: Canon(%q, %q) = %q, want %q", c.name, c.in, c.std, got, c.want)
		}
	}
}

func TestIRStatesIterKeyValueString(t *testing.T) {
	states := IRStates(`["a"=1,"b"="x\\\"y","c"=true]`)
	got := ""
	for k, v := range states.KeyValueStrings {
		if got != "" {
			got += ";"
		}
		got += k + "=" + v
	}
	want := `a=1;b="x\\\"y";c=true`
	if got != want {
		t.Fatalf("IterKeyValueString() got %q, want %q", got, want)
	}
}

func TestIRStatesKeyValues(t *testing.T) {
	states := IRStates(`["n"=123,"b1"=true,"b0"=false,"s"="x\\\"y"]`)
	got := map[string]any{}
	states.KeyValues(func(k string, v any) bool {
		got[k] = v
		return true
	})

	if v, ok := got["n"].(int32); !ok || v != 123 {
		t.Fatalf(`key "n" type/value mismatch: %#v`, got["n"])
	}
	if v, ok := got["b1"].(int8); !ok || v != 1 {
		t.Fatalf(`key "b1" type/value mismatch: %#v`, got["b1"])
	}
	if v, ok := got["b0"].(int8); !ok || v != 0 {
		t.Fatalf(`key "b0" type/value mismatch: %#v`, got["b0"])
	}
	if v, ok := got["s"].(string); !ok || v != `x\"y` {
		t.Fatalf(`key "s" type/value mismatch: %#v`, got["s"])
	}
}

func TestIRStatesGet(t *testing.T) {
	states := IRStates(`["n"=123,"b1"=true,"b0"=false,"s"="x\\\"y"]`)

	if v, ok := states.Get("n"); !ok {
		t.Fatalf(`key "n" should be found`)
	} else if iv, ok := v.(int32); !ok || iv != 123 {
		t.Fatalf(`key "n" type/value mismatch: %#v`, v)
	}

	if v, ok := states.Get("b1"); !ok {
		t.Fatalf(`key "b1" should be found`)
	} else if bv, ok := v.(int8); !ok || bv != 1 {
		t.Fatalf(`key "b1" type/value mismatch: %#v`, v)
	}

	if v, ok := states.Get("s"); !ok {
		t.Fatalf(`key "s" should be found`)
	} else if sv, ok := v.(string); !ok || sv != `x\"y` {
		t.Fatalf(`key "s" type/value mismatch: %#v`, v)
	}

	if v, ok := states.Get("missing"); ok || v != nil {
		t.Fatalf(`missing key should return (nil,false), got (%#v,%v)`, v, ok)
	}
}

func TestIRStatesCheckKey(t *testing.T) {
	s := IRStates(`["n"=3,"b"=true,"s"="x"]`)

	if !s.CheckKey("n", int32(3)) {
		t.Fatalf(`CheckKey("n", int32(3)) = false, want true`)
	}
	if !s.CheckKey("n", "3") {
		t.Fatalf(`CheckKey("n", "3") = false, want true`)
	}
	if !s.CheckKey("b", "true") {
		t.Fatalf(`CheckKey("b", "true") = false, want true`)
	}
	if !s.CheckKey("b", int8(1)) {
		t.Fatalf(`CheckKey("b", int8(1)) = false, want true`)
	}
	if !s.CheckKey("b", true) {
		t.Fatalf(`CheckKey("b", int8(1)) = false, want true`)
	}
	if !s.CheckKey("s", "x") {
		t.Fatalf(`CheckKey("s", "x") = false, want true`)
	}
	if s.CheckKey("missing", "x") {
		t.Fatalf(`CheckKey("missing", "x") = true, want false`)
	}
	if s.CheckKey("n", "4") {
		t.Fatalf(`CheckKey("n", "4") = true, want false`)
	}
}

func TestIRStatesSet(t *testing.T) {
	cases := []struct {
		in    IRStates
		key   string
		value any
		want  IRStates
	}{
		{in: `[]`, key: "a", value: int32(1), want: `["a"=1]`},
		{in: `["b"=2]`, key: "a", value: int32(1), want: `["a"=1,"b"=2]`},
		{in: `["a"=1,"b"=2]`, key: "b", value: int32(3), want: `["a"=1,"b"=3]`},
		{in: `["a"=1,"b"=2,]`, key: "c", value: int32(4), want: `["a"=1,"b"=2,"c"=4]`},
		{in: `["a"=1]`, key: "s", value: `x"y`, want: `["a"=1,"s"="x\"y"]`},
		{in: `["a"=1]`, key: "b1", value: int8(1), want: `["a"=1,"b1"=true]`},
		{in: `["a"=1]`, key: "b0", value: int8(0), want: `["a"=1,"b0"=false]`},
		{in: `["a"=1]`, key: "bb", value: true, want: `["a"=1,"bb"=true]`},
	}
	for _, c := range cases {
		if got := c.in.Set(c.key, c.value); got != c.want {
			t.Fatalf("Set(%q, %q, %#v) = %q, want %q", c.in, c.key, c.value, got, c.want)
		}
	}
}

func TestIRStatesDelete(t *testing.T) {
	cases := []struct {
		in   IRStates
		key  string
		want IRStates
	}{
		{in: `["a"=1,"b"=2]`, key: "a", want: `["b"=2]`},
		{in: `["a"=1,"b"=2]`, key: "b", want: `["a"=1]`},
		{in: `["a"=1]`, key: "a", want: `[]`},
		{in: `["a"=1,"b"=2,]`, key: "a", want: `["b"=2]`},
		{in: `["a"=1]`, key: "missing", want: `["a"=1]`},
	}
	for _, c := range cases {
		if got := c.in.Delete(c.key); got != c.want {
			t.Fatalf("Delete(%q, %q) = %q, want %q", c.in, c.key, got, c.want)
		}
	}
}

func TestIRStatesCastToString(t *testing.T) {
	cases := []struct {
		in   IRStates
		want IRStates
	}{
		{
			in:   `["n"=123,"t"=true,"f"=false,"s"="x\\\"y"]`,
			want: `["f"="0","n"="123","s"="x\\\"y","t"="1"]`,
		},
		{
			in:   `[]`,
			want: `[]`,
		},
		{
			in:   `bad`,
			want: `bad`,
		},
	}

	for _, c := range cases {
		if got := c.in.CastToString(); got != c.want {
			t.Fatalf("CastToString(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestIRStatesUpdate(t *testing.T) {
	t.Run("rename and rewrite value", func(t *testing.T) {
		in := IRStates(`["a"=1,"b"=false,"c"="x"]`)
		got := in.Update(func(k string, v any) (string, any) {
			return "p_" + k, v
		})
		want := IRStates(`["p_a"=1,"p_b"=false,"p_c"="x"]`)
		if got != want {
			t.Fatalf("Update rename got %q, want %q", got, want)
		}
	})

	t.Run("key collision keeps last seen value", func(t *testing.T) {
		in := IRStates(`["a"=1,"b"=2]`)
		got := in.Update(func(k string, v any) (string, any) {
			return "x", v
		})
		want := IRStates(`["x"=2]`)
		if got != want {
			t.Fatalf("Update collision got %q, want %q", got, want)
		}
	})

	t.Run("invalid input keeps original", func(t *testing.T) {
		in := IRStates(`bad`)
		got := in.Update(func(k string, v any) (string, any) {
			return k, v
		})
		if got != in {
			t.Fatalf("Update invalid input got %q, want %q", got, in)
		}
	})

	t.Run("invalid transformed key keeps original", func(t *testing.T) {
		in := IRStates(`["a"=1]`)
		got := in.Update(func(k string, v any) (string, any) {
			return "", v
		})
		if got != in {
			t.Fatalf("Update invalid key got %q, want %q", got, in)
		}
	})
}

func TestIRStatesFuzzyCompare(t *testing.T) {
	t.Run("exactly same", func(t *testing.T) {
		s := IRStates(`["a"=1,"b"=true]`)
		got := s.FuzzyCompare(s)
		if !got.ExactlySame {
			t.Fatalf("ExactlySame = false, want true")
		}
		if got.Same != 0 || got.Different != 0 || got.Missing != 0 || got.Extra != 0 {
			t.Fatalf("unexpected non-zero counters: %#v", got)
		}
	})

	t.Run("same after cast", func(t *testing.T) {
		s1 := IRStates(`["a"=1,"b"=true,"c"="x"]`)
		s2 := IRStates(`["a"="1","b"="1","c"="x"]`)
		got := s1.FuzzyCompare(s2)
		if got.ExactlySame {
			t.Fatalf("ExactlySame = true, want false")
		}
		if got.Same != 3 || got.Different != 0 || got.Missing != 0 || got.Extra != 0 {
			t.Fatalf("FuzzyCompare result mismatch: %#v", got)
		}
	})

	t.Run("different missing extra", func(t *testing.T) {
		s1 := IRStates(`["a"=1,"b"=true,"c"=3]`)
		s2 := IRStates(`["a"="1","b"="0","d"="3"]`)
		got := s1.FuzzyCompare(s2)
		if got.ExactlySame {
			t.Fatalf("ExactlySame = true, want false")
		}
		if got.Same != 1 || got.Different != 1 || got.Missing != 1 || got.Extra != 1 {
			t.Fatalf("FuzzyCompare result mismatch: %#v", got)
		}
	})
}

func TestIRBlockIsTidy(t *testing.T) {
	cases := []struct {
		in   IRBlock
		want bool
	}{
		{in: IRBlock(`minecraft:block []`), want: true},
		{in: IRBlock(`minecraft:block ["a"=1]`), want: true},
		{in: IRBlock(`block []`), want: false},
		{in: IRBlock(`minecraft:block`), want: false},
		{in: IRBlock(`minecraft:block  []`), want: false},
		{in: IRBlock(`minecraft:block [ ]`), want: false},
		{in: IRBlock(`minecraft: []`), want: false},
	}
	for _, c := range cases {
		if got := c.in.IsTidy(); got != c.want {
			t.Fatalf("IRBlock.IsTidy(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestIRBlockTidy(t *testing.T) {
	cases := []struct {
		in   IRBlock
		want IRBlock
	}{
		{in: IRBlock(`minecraft:block []`), want: IRBlock(`minecraft:block []`)},
		{in: IRBlock(`block []`), want: IRBlock(`minecraft:block []`)},
		{in: IRBlock(`block`), want: IRBlock(`minecraft:block []`)},
		{in: IRBlock(`minecraft:block`), want: IRBlock(`minecraft:block []`)},
		{in: IRBlock(`minecraft:block  [ "b" = 2 , "a" = 1 ]`), want: IRBlock(`minecraft:block ["a"=1,"b"=2]`)},
		{in: IRBlock(`minecraft:block ???`), want: IRBlock(`minecraft:block []`)},
	}
	for _, c := range cases {
		if got := c.in.Tidy(); got != c.want {
			t.Fatalf("IRBlock.Tidy(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestIRBlockIsValid(t *testing.T) {
	cases := []struct {
		in   IRBlock
		want bool
	}{
		{in: IRBlock(`block`), want: true},
		{in: IRBlock(`block []`), want: true},
		{in: IRBlock(`minecraft:block []`), want: true},
		{in: IRBlock(`minecraft:block ["a"=1]`), want: true},
		{in: IRBlock(`minecraft:block [ ]`), want: true},
		{in: IRBlock(` []`), want: false},
		{in: IRBlock(`minecraft: []`), want: false},
		{in: IRBlock(`block ["a"=1,]`), want: true},
		{in: IRBlock(`block [x]`), want: false},
	}
	for _, c := range cases {
		if got := c.in.IsValid(); got != c.want {
			t.Fatalf("IRBlock.IsValid(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

// 属性名或属性值里的冒号不能成为方块名的命名空间分隔符。
func TestNameWithColonInStates(t *testing.T) {
	for _, block := range []IRBlock{
		`oak_slab ["minecraft:vertical_half"="bottom"]`,
		`oak_slab ["variant"="example:bottom"]`,
	} {
		if got := block.ShortName(); got != "oak_slab" {
			t.Fatalf("%s 的短名称为 %q", block, got)
		}
		if got := block.NameSpace(); got != "" {
			t.Fatalf("%s 的命名空间为 %q", block, got)
		}
	}
}

// 略过无关键时仍须在非法属性处停止；命中重复键时保留第一次出现的值。
func TestGetSkipsOnlyValidValues(t *testing.T) {
	for _, states := range []IRStates{`["a"=12e3,"b"=1]`, `["a"="\q","b"=1]`, `["b"=9999999999]`} {
		if got, ok := states.Get("b"); ok || got != nil {
			t.Fatalf("%s 中读到了 %v", states, got)
		}
	}
	states := IRStates(`["a"="\u4e2d","b"=-2,"b"=4]`)
	if got, ok := states.Get("b"); !ok || got != int32(-2) {
		t.Fatalf("%s 中读到了 %v", states, got)
	}
}

// 修改任一属性时，其他属性的重复键、转义和非标准整数写法也要按原约定整理。
func TestEditCanonicalizesOtherProperties(t *testing.T) {
	states := IRStates(`["b"=+01,"a"="x","a"="\u0061","d"="换行\n"]`)
	if got := states.Set("c", true); got != `["a"="a","b"=1,"c"=true,"d"="换行\n"]` {
		t.Fatal(got)
	}
	if got := states.Delete("a"); got != `["b"=1,"d"="换行\n"]` {
		t.Fatal(got)
	}
	if got := states.Delete("换行"); got != states {
		t.Fatal(got)
	}
}
