package chains

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// ethereumAddress returns an EIP-55 checksummed 0x-prefixed address.
func ethereumAddress(publicKey []byte) (string, error) {
	uncompressed, err := uncompressedSecpPublicKey(publicKey)
	if err != nil {
		return "", fmt.Errorf("ethereum address: %w", err)
	}

	hash := crypto.Keccak256(uncompressed[1:])
	return common.BytesToAddress(hash[12:]).Hex(), nil
}

func uncompressedSecpPublicKey(publicKey []byte) ([]byte, error) {
	switch len(publicKey) {
	case 65:
		return publicKey, nil
	case 33:
		uncompressed, err := crypto.DecompressPubkey(publicKey)
		if err != nil {
			return nil, err
		}
		return crypto.FromECDSAPub(uncompressed), nil
	default:
		return nil, fmt.Errorf("invalid secp256k1 public key length %d", len(publicKey))
	}
}
