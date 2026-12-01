package chains

import "fmt"

// stellarAccountVersionByte is the StrKey version byte for ed25519 public keys
// (6 << 3). Account IDs therefore start with "G".
const stellarAccountVersionByte byte = 6 << 3

// stellarAddress returns the Stellar StrKey account ID (G...).
func stellarAddress(publicKey []byte) (string, error) {
	if len(publicKey) != 32 {
		return "", fmt.Errorf("stellar address: invalid ed25519 public key length %d", len(publicKey))
	}

	payload := make([]byte, 0, 35)
	payload = append(payload, stellarAccountVersionByte)
	payload = append(payload, publicKey...)

	// StrKey uses CRC16-XMODEM appended in little-endian byte order.
	checksum := crc16XMODEM(payload)
	payload = append(payload, byte(checksum), byte(checksum>>8))
	return base32NoPadding.EncodeToString(payload), nil
}
