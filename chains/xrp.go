package chains

import "fmt"

// xrpAddress returns a classic XRP address (r...) using the Ripple base58
// alphabet and a double-SHA256 checksum.
func xrpAddress(publicKey []byte) (string, error) {
	if err := validateSecpPublicKey(publicKey); err != nil {
		return "", fmt.Errorf("xrp address: %w", err)
	}

	payload := make([]byte, 21)
	payload[0] = 0x00 // account address type
	copy(payload[1:], hash160(publicKey))

	checksum := doubleSHA256(payload)[:4]
	return base58EncodeAlphabet(append(payload, checksum...), rippleAlphabet), nil
}
