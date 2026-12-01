package chains

import "fmt"

// Ultima (UChain) mainnet address prefix: 0x0f50. Base58Check encoding of this
// prefix produces addresses beginning with "UC".
var ultimaAddressPrefix = []byte{0x0f, 0x50}

// ultimaAddress returns the Base58Check UChain address (UC...) from a
// compressed secp256k1 public key.
func ultimaAddress(publicKey []byte) (string, error) {
	if err := validateSecpPublicKey(publicKey); err != nil {
		return "", fmt.Errorf("ultima address: %w", err)
	}

	payload := make([]byte, 0, len(ultimaAddressPrefix)+20)
	payload = append(payload, ultimaAddressPrefix...)
	payload = append(payload, hash160(publicKey)...)
	return base58CheckEncode(payload), nil
}
