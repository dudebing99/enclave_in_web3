package chains

import (
	"crypto/ed25519"
	"encoding/asn1"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/crypto"
)

// signSecp256k1 signs a 32-byte digest and returns the chain native signature
// encoding.
func signSecp256k1(chain string, privateKey, digest []byte) ([]byte, error) {
	if len(digest) != 32 {
		return nil, fmt.Errorf("%s signature payload must be a 32-byte digest, got %d bytes", chain, len(digest))
	}

	key, err := crypto.ToECDSA(privateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid secp256k1 private key: %w", err)
	}

	// go-ethereum returns [R || S || V] with a canonical (low-S) signature
	// and V being the recovery id (0 or 1).
	signature, err := crypto.Sign(digest, key)
	if err != nil {
		return nil, fmt.Errorf("sign %s digest: %w", chain, err)
	}

	switch chain {
	case Ethereum:
		// Ethereum uses the raw 65-byte [R || S || V] form returned by
		// go-ethereum. V is the recovery id (0 or 1). Callers that need the
		// 27/28 personal_sign or EIP-155 transaction form can adjust V.
		return signature, nil
	case Bitcoin, BitcoinCash, XRP, Ultima:
		// Bitcoin, Bitcoin Cash, XRP and Ultima use DER encoded ECDSA
		// signatures.
		return derEncodeSignature(signature[:64])
	case Cosmos:
		// Cosmos SDK uses the raw 64-byte r || s form.
		return signature[:64], nil
	case Tron:
		// TRON uses 65 bytes with v in {27, 28}.
		signature[64] += 27
		return signature, nil
	default:
		return nil, fmt.Errorf("unsupported secp256k1 chain %q", chain)
	}
}

// signEd25519 signs the payload as-is. Private key material may either be the
// 32-byte seed or a 64-byte expanded ed25519 private key.
func signEd25519(privateKey, payload []byte) ([]byte, error) {
	key, err := ed25519PrivateKey(privateKey)
	if err != nil {
		return nil, err
	}
	return ed25519.Sign(key, payload), nil
}

func ed25519PrivateKey(privateKey []byte) (ed25519.PrivateKey, error) {
	switch len(privateKey) {
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(privateKey), nil
	case ed25519.PrivateKeySize:
		return privateKey, nil
	default:
		return nil, fmt.Errorf("invalid ed25519 private key length %d, expected %d (seed) or %d (expanded)",
			len(privateKey), ed25519.SeedSize, ed25519.PrivateKeySize)
	}
}

// derEncodeSignature converts a 64-byte r || s signature to ASN.1 DER.
func derEncodeSignature(signature []byte) ([]byte, error) {
	if len(signature) != 64 {
		return nil, fmt.Errorf("invalid compact signature length %d", len(signature))
	}
	type ecdsaSignature struct {
		R, S *big.Int
	}
	return asn1.Marshal(ecdsaSignature{
		R: new(big.Int).SetBytes(signature[:32]),
		S: new(big.Int).SetBytes(signature[32:64]),
	})
}
