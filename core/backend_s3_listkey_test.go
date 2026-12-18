package core

import "testing"

func TestDecodeListKey(t *testing.T) {
	for in, want := range map[string]string{
		"ninja+2.1.0.apk": "ninja 2.1.0.apk", // S3 encodes a space as '+'
		"a%2Bb.txt":       "a+b.txt",         // and a literal '+' as %2B
		"dir/%0B.bin":     "dir/\v.bin",
		"bad%zz":          "bad%zz", // undecodable: kept raw
	} {
		if got := decodeListKey(in); got != want {
			t.Errorf("decodeListKey(%q) = %q, want %q", in, got, want)
		}
	}
}
