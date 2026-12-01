package chains

import (
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/blake2b"
)

// suiAddress returns 0x + blake2b-256(0x00 || ed25519_public_key). The 0x00
// byte is the Sui signature scheme flag for ed25519.
func suiAddress(publicKey []byte) (string, error) {
	if len(publicKey) != 32 {
		return "", fmt.Errorf("sui address: invalid ed25519 public key length %d", len(publicKey))
	}

	input := make([]byte, 0, 33)
	input = append(input, 0x00) // ed25519 scheme flag
	input = append(input, publicKey...)
	digest := blake2b.Sum256(input)
	return "0x" + hex.EncodeToString(digest[:]), nil
}
