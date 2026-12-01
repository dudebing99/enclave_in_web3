package tests

import (
	"encoding/hex"
	"testing"

	"enclave_in_web3/chains"
)

func BenchmarkSign(b *testing.B) {
	hash, _ := hex.DecodeString("1075797ba87c4cacf7bc34c658471ba6c766993fd05150d77521d5f454e9a0cd")

	for n := 0; n < b.N; n++ {
		_, _ = chains.Sign(chains.Ethereum, mustDecodeHex("aead75071f4a9437df36d08acdcbb78b8dca55d02f0631f33f72274e9ee45a98"), hash)
	}
}

func mustDecodeHex(value string) []byte {
	decoded, err := hex.DecodeString(value)
	if err != nil {
		panic(err)
	}
	return decoded
}
