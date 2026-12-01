package chains

import (
	"fmt"

	"github.com/vedhavyas/go-subkey/v2/sr25519"
)

// polkadotNetwork is the SS58 network identifier for Polkadot.
const polkadotNetwork uint16 = 0

// polkadotAddress returns the SS58 (prefix 0) address of a sr25519 public key.
func polkadotAddress(publicKey []byte) (string, error) {
	if len(publicKey) != 32 {
		return "", fmt.Errorf("polkadot address: invalid sr25519 public key length %d", len(publicKey))
	}
	return SS58Address(publicKey, polkadotNetwork), nil
}

// signSr25519 signs the payload with the substrate signing context.
func signSr25519(privateKey, payload []byte) ([]byte, error) {
	pair, err := (sr25519.Scheme{}).FromSeed(privateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid sr25519 private key: %w", err)
	}
	return pair.Sign(payload)
}
