package canon

import "testing"

func TestCanonicalizeSortsKeys(t *testing.T) {
	input := []byte(`{"b":1,"a":{"z":2,"y":3}}`)
	got, err := Canonicalize(input, Options{Indent: 2})
	if err != nil {
		t.Fatalf("Canonicalize: %v", err)
	}
	want := "{\n  \"a\": {\n    \"y\": 3,\n    \"z\": 2\n  },\n  \"b\": 1\n}\n"
	if string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestNormalizeNumber(t *testing.T) {
	cases := []struct{ in, want string }{
		{"1.0", "1"},
		{"-0", "0"},
		{"1e3", "1000"},
		{"1.2300e2", "123"},
		{"0.0012", "0.0012"},
		{"1e21", "1e21"},
		{"1e-7", "1e-7"},
		{"123456789012345678901234567890", "1.2345678901234567890123456789e29"},
	}
	for _, tc := range cases {
		got, err := normalizeNumber(tc.in)
		if err != nil {
			t.Fatalf("normalizeNumber(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("normalizeNumber(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCanonicalizeCompact(t *testing.T) {
	got, err := Canonicalize([]byte(`{"b":1,"a":2}`), Options{Compact: true})
	if err != nil {
		t.Fatalf("Canonicalize: %v", err)
	}
	if string(got) != "{\"a\":2,\"b\":1}\n" {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestCanonicalizeRejectsTrailingData(t *testing.T) {
	if _, err := Canonicalize([]byte(`{"a":1} {"b":2}`), Options{}); err == nil {
		t.Fatal("expected error for trailing data")
	}
}
