package chains

import "fmt"

// cosmosHRP is the Bech32 human readable part for Cosmos Hub (ATOM) accounts.
const cosmosHRP = "cosmos"

// cosmosAddress returns a Cosmos Hub bech32 address from a compressed
// secp256k1 public key.
func cosmosAddress(publicKey []byte) (string, error) {
	if err := validateSecpPublicKey(publicKey); err != nil {
		return "", fmt.Errorf("cosmos address: %w", err)
	}
	return bech32Encode(cosmosHRP, hash160(publicKey))
}
