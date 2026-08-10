package crypto_test

import (
	"testing"

	ncrypto "fruit-music/services/api/internal/crypto"
)

func TestWeapiAndEapiShape(t *testing.T) {
	w := ncrypto.Weapi(map[string]any{"foo": "bar", "csrf_token": ""})
	if w["params"] == "" || w["encSecKey"] == "" {
		t.Fatalf("weapi missing fields: %#v", w)
	}
	e := ncrypto.Eapi("/api/search/get", map[string]any{"s": "test"})
	if e["params"] == "" {
		t.Fatalf("eapi missing params")
	}
}

func TestMD5Hex(t *testing.T) {
	if ncrypto.MD5Hex("hello") != "5d41402abc4b2a76b9719d911017c592" {
		t.Fatal("md5 mismatch")
	}
}
