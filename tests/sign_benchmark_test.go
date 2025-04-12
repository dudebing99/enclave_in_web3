package tests

import (
	"enclave_in_web3/key_manage"
	"encoding/hex"
	"testing"
)

func BenchmarkSign(b *testing.B) {
	hash, _ := hex.DecodeString("0x1075797ba87c4cacf7bc34c658471ba6c766993fd05150d77521d5f454e9a0cd")

	for n := 0; n < b.N; n++ {
		key_manage.Sign("aead75071f4a9437df36d08acdcbb78b8dca55d02f0631f33f72274e9ee45a98", hash)
	}
}
