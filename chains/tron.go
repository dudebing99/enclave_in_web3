package chains

import (
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
)

// tronAddress returns a T... address: Base58Check(0x41 || last 20 bytes of
// Keccak-256(uncompressed public key without the 0x04 prefix)).
func tronAddress(publicKey []byte) (string, error) {
	uncompressed, err := uncompressedSecpPublicKey(publicKey)
	if err != nil {
		return "", fmt.Errorf("tron address: %w", err)
	}

	hash := crypto.Keccak256(uncompressed[1:])
	payload := make([]byte, 21)
	payload[0] = 0x41 // TRON mainnet address prefix
	copy(payload[1:], hash[12:])
	return base58CheckEncode(payload), nil
}
