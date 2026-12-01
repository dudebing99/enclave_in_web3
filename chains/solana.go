package chains

import "fmt"

// solanaAddress returns the base58 encoding of the 32-byte ed25519 public key.
func solanaAddress(publicKey []byte) (string, error) {
	if len(publicKey) != 32 {
		return "", fmt.Errorf("solana address: invalid ed25519 public key length %d", len(publicKey))
	}
	return base58Encode(publicKey), nil
}
