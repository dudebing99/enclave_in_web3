package chains

import (
	"crypto/hmac"
	"crypto/sha512"
	"fmt"
)

// newSlip10Master derives the SLIP-0010 ed25519 master key and chain code.
func newSlip10Master(seed []byte) (key, chainCode []byte, err error) {
	mac := hmac.New(sha512.New, []byte("ed25519 seed"))
	if _, err := mac.Write(seed); err != nil {
		return nil, nil, fmt.Errorf("slip10 master hmac: %w", err)
	}
	sum := mac.Sum(nil)
	return append([]byte(nil), sum[:32]...), append([]byte(nil), sum[32:]...), nil
}

// deriveSlip10 derives a SLIP-0010 ed25519 private key. SLIP-0010 only defines
// hardened derivation for ed25519, so every path component must be hardened.
func deriveSlip10(key, chainCode []byte, path DerivationPath) ([]byte, error) {
	currentKey := append([]byte(nil), key...)
	currentChainCode := append([]byte(nil), chainCode...)

	for _, index := range path.Indices {
		if index < FirstHardenedChild {
			return nil, fmt.Errorf("slip10 ed25519 derivation requires hardened path components")
		}

		data := make([]byte, 0, 37)
		data = append(data, 0x00)
		data = append(data, currentKey...)
		data = append(data, serializeUint32(index)...)

		mac := hmac.New(sha512.New, currentChainCode)
		if _, err := mac.Write(data); err != nil {
			return nil, fmt.Errorf("slip10 child hmac: %w", err)
		}
		sum := mac.Sum(nil)
		currentKey = append([]byte(nil), sum[:32]...)
		currentChainCode = append([]byte(nil), sum[32:]...)
	}

	return currentKey, nil
}
