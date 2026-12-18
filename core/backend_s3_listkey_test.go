package core

import "testing"

func TestDecodeListKey(t *testing.T) {
	for in, want := range map[string]string{
		"ninja+2.1.0.apk": "ninja 2.1.0.apk", // S3 encodes a space as '+'
		"a%2Bb.txt":       "a+b.txt",         // and a literal '+' as %2B
		"dir/%0B.bin":     "dir/\v.bin",
		"bad%zz":          "bad%zz", // undecodable: kept raw
		"a+b%2Bc":         "a b+c",
		"a%20b":           "a b",
		"100%2525":        "100%25", // decoded once, not twice
	} {
		if got := decodeListKey(in); got != want {
			t.Errorf("decodeListKey(%q) = %q, want %q", in, got, want)
		}
	}
}
