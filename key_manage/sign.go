package key_manage

import (
	"encoding/hex"
	"github.com/ethereum/go-ethereum/crypto"
)

// 签名中不同语言库存在差异, 解决方案参考资料如下:
// 1. golang 签名 v 始终为 0 或 1:	https://pkg.go.dev/github.com/ethereum/go-ethereum/crypto#Sign
// 2. 与 Java 不兼容, 解决方案:		https://ethereum.stackexchange.com/questions/45580/validating-go-ethereum-key-signature-with-ecrecover
// 3. 常用签名验证方案:				https://github.com/storyicon/sigverify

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
