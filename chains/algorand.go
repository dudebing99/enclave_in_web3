package chains

import (
	"crypto/sha512"
	"encoding/base32"
	"fmt"
)

var base32NoPadding = base32.StdEncoding.WithPadding(base32.NoPadding)

// algorandAddress returns the Algorand address: base32(publicKey || checksum),
// where checksum is the last 4 bytes of SHA-512/256(publicKey).
func algorandAddress(publicKey []byte) (string, error) {
	if len(publicKey) != 32 {
		return "", fmt.Errorf("algorand address: invalid ed25519 public key length %d", len(publicKey))
	}

	checksum := sha512.Sum512_256(publicKey)
	payload := make([]byte, 0, 36)
	payload = append(payload, publicKey...)
	payload = append(payload, checksum[len(checksum)-4:]...)
	return base32NoPadding.EncodeToString(payload), nil
}
