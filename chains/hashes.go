package chains

import (
	"crypto/sha256"

	"golang.org/x/crypto/ripemd160" //nolint:staticcheck // required by Bitcoin/XRP/Cosmos address formats
)

func hash160(data []byte) []byte {
	sha := sha256.Sum256(data)
	ripemd := ripemd160.New()
	_, _ = ripemd.Write(sha[:])
	return ripemd.Sum(nil)
}
