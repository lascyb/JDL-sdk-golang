package jdl

import (
	"errors"
	"testing"
)

func TestSign(t *testing.T) {
	content := []byte("abc")
	const secret = "key"
	cases := []struct {
		alg  Algorithm
		want string
	}{
		{AlgorithmMD5Salt, "900150983cd24fb0d6963f7d28e17f72"},
		{AlgorithmHMacMD5, "0v6YBj+HawMZOvtJtJeVkQ=="},
		{AlgorithmHMacSHA1, "T9CyFSdu8S8rPkyOysKBFJi2Vvw="},
		{AlgorithmHMacSHA256, "nBluMtwBdfhvSxy4konWYZ3mvuaZ5MN45oMJ7Zehpqs="},
		{AlgorithmHMacSHA512, "OSaiB8jEKwxBeSy9PhoaqvX3olcE9i38k5xJh9184GAAnFuxwkRzVbMhbxC1N+mvp7ZKTlORsNYxFy0Hk54Ieg=="},
	}
	for _, tc := range cases {
		t.Run(string(tc.alg), func(t *testing.T) {
			got, err := Sign(tc.alg, content, secret)
			if err != nil {
				t.Fatalf("Sign: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestSignUnsupported(t *testing.T) {
	for _, alg := range []Algorithm{"sha256", "sm3-salt"} {
		if _, err := Sign(alg, []byte("abc"), "key"); !errors.Is(err, ErrUnsupportedAlgorithm) {
			t.Fatalf("%s: err = %v, want ErrUnsupportedAlgorithm", alg, err)
		}
	}
}

func TestBuildSignContent(t *testing.T) {
	got := string(buildSignContent("S", "T", "K", "/p", []byte(`{"a":1}`), "2020-01-01 00:00:00"))
	want := `Saccess_tokenTapp_keyKmethod/pparam_json{"a":1}timestamp2020-01-01 00:00:00v2.0S`
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}

	got = string(buildSignContent("S", "", "K", "/p", []byte(`[]`), "2020-01-01 00:00:00"))
	want = `Saccess_tokenapp_keyKmethod/pparam_json[]timestamp2020-01-01 00:00:00v2.0S`
	if got != want {
		t.Fatalf("partner app: got  %s\nwant %s", got, want)
	}
}
