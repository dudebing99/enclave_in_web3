package chains

import "fmt"

// bitcoinAddress returns a mainnet P2PKH address (Base58Check) from a
// compressed secp256k1 public key.
func bitcoinAddress(publicKey []byte) (string, error) {
	if err := validateSecpPublicKey(publicKey); err != nil {
		return "", fmt.Errorf("bitcoin address: %w", err)
	}

	payload := make([]byte, 21)
	payload[0] = 0x00 // mainnet P2PKH version byte
	copy(payload[1:], hash160(publicKey))
	return base58CheckEncode(payload), nil
}

func validateSecpPublicKey(publicKey []byte) error {
	// Addresses are always derived from the compressed form so that the same
	// private key always maps to the same address.
	if len(publicKey) != 33 {
		return fmt.Errorf("invalid compressed secp256k1 public key length %d", len(publicKey))
	}
	return nil
}
