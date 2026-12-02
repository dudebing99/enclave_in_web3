package chains

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"

	"github.com/consensys/gnark-crypto/ecc/stark-curve/fr"
)

// EntropyID returns SHA-256(entropy) as a lower-case hex string. The entropy
// itself is never included in API responses.
func EntropyID(entropy []byte) string {
	sum := sha256.Sum256(entropy)
	return hex.EncodeToString(sum[:])
}

// HDKeyID returns SHA-256(entropy_id || normalized_path) as a lower-case hex
// string. entropy_id is fixed-length hex, so the concatenation is unambiguous.
func HDKeyID(entropyID string, path DerivationPath) string {
	sum := sha256.Sum256([]byte(strings.ToLower(entropyID) + path.String()))
	return hex.EncodeToString(sum[:])
}

// HardenedPublicKey describes the BIP32 extended public key at the last
// hardened path component.
type HardenedPublicKey struct {
	Chain         string
	Path          DerivationPath
	HardenedPath  string
	RemainingPath string
	PublicKey     []byte
	XPub          string
}

// DeriveHDPrivateKey derives the raw private key material for a chain from a
// BIP39 seed and a derivation path.
//
// secp256k1 chains use BIP32 and allow arbitrary paths. ed25519 chains use
// SLIP-0010 and therefore require all path components to be hardened. Polkadot
// uses the SLIP-0010 seed as its sr25519 mini secret. Starknet maps the
// SLIP-0010 seed to a valid Stark scalar.
func DeriveHDPrivateKey(chain string, seed []byte, path DerivationPath) ([]byte, error) {
	canonical, err := Normalize(chain)
	if err != nil {
		return nil, err
	}
	if len(seed) == 0 {
		return nil, fmt.Errorf("BIP39 seed is required")
	}

	switch {
	case isSecp256k1(canonical):
		master, err := newBIP32Master(seed)
		if err != nil {
			return nil, err
		}
		node, err := master.derivePath(path)
		if err != nil {
			return nil, err
		}
		return append([]byte(nil), node.key...), nil

	case isEd25519(canonical):
		key, chainCode, err := newSlip10Master(seed)
		if err != nil {
			return nil, err
		}
		return deriveSlip10(key, chainCode, path)

	case canonical == Polkadot:
		key, chainCode, err := newSlip10Master(seed)
		if err != nil {
			return nil, err
		}
		// Substrate sr25519 accepts a 32-byte mini secret. Using the hardened
		// SLIP-0010 seed keeps the derivation deterministic while retaining
		// the chain's native sr25519 keys.
		return deriveSlip10(key, chainCode, path)

	case canonical == Starknet:
		key, chainCode, err := newSlip10Master(seed)
		if err != nil {
			return nil, err
		}
		seed, err := deriveSlip10(key, chainCode, path)
		if err != nil {
			return nil, err
		}
		return starknetScalarFromHDSeed(seed)
	}

	return nil, fmt.Errorf("unsupported chain %q", canonical)
}

// GetLastHardenedPublicKey returns the BIP32 extended public key at the last
// hardened component of path. Only secp256k1 chains support BIP32 public
// derivation.
func GetLastHardenedPublicKey(chain string, seed []byte, path DerivationPath) (*HardenedPublicKey, error) {
	canonical, err := Normalize(chain)
	if err != nil {
		return nil, err
	}
	if !isSecp256k1(canonical) {
		return nil, fmt.Errorf("public derivation is only supported for secp256k1 chains")
	}

	master, err := newBIP32Master(seed)
	if err != nil {
		return nil, err
	}
	prefix, remaining := path.HardenedPrefix()
	node, err := master.derivePath(prefix)
	if err != nil {
		return nil, err
	}
	publicKey, err := node.publicKey()
	if err != nil {
		return nil, err
	}
	xpub, err := node.serializedPublicKey()
	if err != nil {
		return nil, err
	}

	return &HardenedPublicKey{
		Chain:         canonical,
		Path:          path,
		HardenedPath:  prefix.String(),
		RemainingPath: remaining,
		PublicKey:     publicKey,
		XPub:          xpub,
	}, nil
}

// starknetScalarFromHDSeed deterministically maps a 32-byte HD seed to a valid
// Stark-curve scalar. If the seed is already in range it is used directly;
// otherwise a SHA-256 counter loop is used.
func starknetScalarFromHDSeed(seed []byte) ([]byte, error) {
	order := fr.Modulus()
	value := new(big.Int).SetBytes(seed)
	if value.Sign() > 0 && value.Cmp(order) < 0 {
		return append([]byte(nil), seed...), nil
	}

	for counter := uint32(0); counter < 1_000_000; counter++ {
		hasher := sha256.New()
		_, _ = hasher.Write([]byte("enclave-starknet-hd"))
		_, _ = hasher.Write(seed)
		var buf [4]byte
		binary.BigEndian.PutUint32(buf[:], counter)
		_, _ = hasher.Write(buf[:])
		candidate := hasher.Sum(nil)

		candidateValue := new(big.Int).SetBytes(candidate)
		if candidateValue.Sign() > 0 && candidateValue.Cmp(order) < 0 {
			return candidate, nil
		}
	}
	return nil, fmt.Errorf("failed to derive a valid starknet scalar")
}

// KeyPairFromPrivateKey builds a KeyPair from existing raw private key material.
func KeyPairFromPrivateKey(name string, privateKey []byte) (*KeyPair, error) {
	chain, err := Normalize(name)
	if err != nil {
		return nil, err
	}
	publicKey, err := PublicKeyFromPrivateKey(chain, privateKey)
	if err != nil {
		return nil, err
	}
	address, err := addressFor(chain, publicKey)
	if err != nil {
		return nil, err
	}
	return &KeyPair{
		Chain:      chain,
		PrivateKey: append([]byte(nil), privateKey...),
		PublicKey:  publicKey,
		Address:    address,
	}, nil
}
