package chains

import (
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/sha3"
)

// aptosAddress returns 0x + SHA3-256(ed25519_public_key || 0x00). The trailing
// 0x00 is the Aptos authentication key scheme identifier for ed25519.
func aptosAddress(publicKey []byte) (string, error) {
	if len(publicKey) != 32 {
		return "", fmt.Errorf("aptos address: invalid ed25519 public key length %d", len(publicKey))
	}

	hasher := sha3.New256()
	_, _ = hasher.Write(publicKey)
	_, _ = hasher.Write([]byte{0x00})
	return "0x" + hex.EncodeToString(hasher.Sum(nil)), nil
}
