package key_manage

import (
	"encoding/hex"
	"github.com/ethereum/go-ethereum/crypto"
)

// Sign 签名
func Sign(keyBytes string, hash []byte) (string, error) {
	privateKey, err := crypto.HexToECDSA(keyBytes)
	if err != nil {
		return "", err
	}

	signature, err := crypto.Sign(hash, privateKey)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(signature), nil
}
