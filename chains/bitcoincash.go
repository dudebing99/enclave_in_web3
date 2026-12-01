package chains

import "fmt"

// bitcoinCashAddress returns a Bitcoin Cash CashAddr P2PKH address with the
// "bitcoincash:" prefix.
func bitcoinCashAddress(publicKey []byte) (string, error) {
	if err := validateSecpPublicKey(publicKey); err != nil {
		return "", fmt.Errorf("bitcoin cash address: %w", err)
	}
	return cashAddrEncode("bitcoincash", 0x00, hash160(publicKey))
}
