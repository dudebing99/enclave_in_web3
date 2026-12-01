// Package chains implements address generation and signing for the public
// blockchains supported by the enclave keeper.
//
// Every chain is identified by a canonical name (see the constants below).
// A few common aliases are accepted as well, for example "btc" for bitcoin,
// "eth" for ethereum, "dot"/"polk" for polkadot and "atom" for cosmos.
package chains

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/vedhavyas/go-subkey/v2"
	"github.com/vedhavyas/go-subkey/v2/sr25519"
)

// Canonical chain names.
const (
	Algorand    = "algorand"
	Bitcoin     = "bitcoin"
	BitcoinCash = "bitcoincash"
	Ethereum    = "ethereum"
	Solana      = "solana"
	XRP         = "xrp"
	Sui         = "sui"
	Aptos       = "aptos"
	Polkadot    = "polkadot"
	Cosmos      = "cosmos" // Cosmos Hub / ATOM
	Starknet    = "starknet"
	Stellar     = "stellar" // XLM
	TON         = "ton"
	Tron        = "tron"
	Ultima      = "ultima"
)

// KeyPair is the result of key/address generation.
//
// PrivateKey is the raw key material encoded in the natural format of the
// chain:
//   - secp256k1 chains: 32-byte big-endian private key
//   - ed25519 chains:   32-byte seed (a 64-byte expanded key is also accepted
//     when signing)
//   - polkadot:         32-byte sr25519 mini secret (or 64-byte secret key)
type KeyPair struct {
	Chain      string
	PrivateKey []byte
	PublicKey  []byte
	Address    string
}

// PrivateKeyHex returns the private key as a lower-case hex string.
func (k *KeyPair) PrivateKeyHex() string { return hex.EncodeToString(k.PrivateKey) }

// PublicKeyHex returns the public key as a lower-case hex string.
func (k *KeyPair) PublicKeyHex() string { return hex.EncodeToString(k.PublicKey) }

var aliases = map[string]string{
	"algorand":    Algorand,
	"algo":        Algorand,
	"bitcoin":     Bitcoin,
	"btc":         Bitcoin,
	"bitcoincash": BitcoinCash,
	"bch":         BitcoinCash,
	"ethereum":    Ethereum,
	"eth":         Ethereum,
	"solana":      Solana,
	"sol":         Solana,
	"xrp":         XRP,
	"ripple":      XRP,
	"sui":         Sui,
	"aptos":       Aptos,
	"apt":         Aptos,
	"polkadot":    Polkadot,
	"polk":        Polkadot,
	"dot":         Polkadot,
	"cosmos":      Cosmos,
	"atom":        Cosmos,
	"starknet":    Starknet,
	"stark":       Starknet,
	"strk":        Starknet,
	"stellar":     Stellar,
	"xlm":         Stellar,
	"ton":         TON,
	"tron":        Tron,
	"trx":         Tron,
	"ultima":      Ultima,
	"uc":          Ultima,
	"uchain":      Ultima,
}

var supported = []string{
	Algorand, Bitcoin, BitcoinCash, Ethereum, Solana, XRP, Sui, Aptos,
	Polkadot, Cosmos, Starknet, Stellar, TON, Tron, Ultima,
}

// Supported returns the canonical chain names in alphabetical order.
func Supported() []string {
	out := make([]string, len(supported))
	copy(out, supported)
	sort.Strings(out)
	return out
}

// Normalize maps a chain name or alias to its canonical name.
func Normalize(name string) (string, error) {
	key := strings.ToLower(strings.TrimSpace(name))
	if canonical, ok := aliases[key]; ok {
		return canonical, nil
	}
	return "", fmt.Errorf("unsupported chain %q, supported chains: %s", name, strings.Join(Supported(), ", "))
}

func isSecp256k1(chain string) bool {
	switch chain {
	case Bitcoin, BitcoinCash, Ethereum, XRP, Cosmos, Tron, Ultima:
		return true
	}
	return false
}

func isEd25519(chain string) bool {
	switch chain {
	case Algorand, Solana, Stellar, Sui, Aptos, TON:
		return true
	}
	return false
}

// RequiresDigest reports whether signing expects a 32-byte digest. For the
// secp256k1 based chains the caller is responsible for hashing the payload
// according to the chain rules first. ed25519/sr25519 chains sign the payload
// bytes as-is.
func RequiresDigest(chain string) bool {
	canonical, err := Normalize(chain)
	if err != nil {
		return false
	}
	return isSecp256k1(canonical) || canonical == Starknet
}

// Generate creates a new key pair for the given chain and derives its address.
func Generate(name string) (*KeyPair, error) {
	chain, err := Normalize(name)
	if err != nil {
		return nil, err
	}

	switch {
	case isSecp256k1(chain):
		privateKey, err := crypto.GenerateKey()
		if err != nil {
			return nil, fmt.Errorf("generate secp256k1 key: %w", err)
		}
		publicKey := crypto.CompressPubkey(&privateKey.PublicKey)
		address, err := addressFor(chain, publicKey)
		if err != nil {
			return nil, err
		}
		return &KeyPair{
			Chain:      chain,
			PrivateKey: crypto.FromECDSA(privateKey),
			PublicKey:  publicKey,
			Address:    address,
		}, nil

	case isEd25519(chain):
		publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("generate ed25519 key: %w", err)
		}
		address, err := addressFor(chain, publicKey)
		if err != nil {
			return nil, err
		}
		return &KeyPair{
			Chain:      chain,
			PrivateKey: privateKey.Seed(),
			PublicKey:  publicKey,
			Address:    address,
		}, nil

	case chain == Polkadot:
		pair, err := (sr25519.Scheme{}).Generate()
		if err != nil {
			return nil, fmt.Errorf("generate sr25519 key: %w", err)
		}
		return &KeyPair{
			Chain:      chain,
			PrivateKey: pair.Seed(),
			PublicKey:  pair.Public(),
			Address:    pair.SS58Address(0),
		}, nil

	case chain == Starknet:
		return generateStarknet()
	}

	return nil, fmt.Errorf("unsupported chain %q", chain)
}

// AddressFromPublicKey derives the chain address from a public key. Public
// keys use the same encoding returned by Generate: compressed secp256k1
// (33 bytes), ed25519 (32 bytes), sr25519 (32 bytes) or the 32-byte Stark
// public key x coordinate.
func AddressFromPublicKey(name string, publicKey []byte) (string, error) {
	chain, err := Normalize(name)
	if err != nil {
		return "", err
	}
	return addressFor(chain, publicKey)
}

// PublicKeyFromPrivateKey derives the public key from raw private key bytes.
func PublicKeyFromPrivateKey(name string, privateKey []byte) ([]byte, error) {
	chain, err := Normalize(name)
	if err != nil {
		return nil, err
	}

	switch {
	case isSecp256k1(chain):
		key, err := crypto.ToECDSA(privateKey)
		if err != nil {
			return nil, fmt.Errorf("invalid secp256k1 private key: %w", err)
		}
		return crypto.CompressPubkey(&key.PublicKey), nil

	case isEd25519(chain):
		key, err := ed25519PrivateKey(privateKey)
		if err != nil {
			return nil, err
		}
		return []byte(key.Public().(ed25519.PublicKey)), nil

	case chain == Polkadot:
		pair, err := (sr25519.Scheme{}).FromSeed(privateKey)
		if err != nil {
			return nil, fmt.Errorf("invalid sr25519 private key: %w", err)
		}
		return pair.Public(), nil

	case chain == Starknet:
		return starknetPublicKeyFromPrivate(privateKey)
	}

	return nil, fmt.Errorf("unsupported chain %q", chain)
}

// AddressFromPrivateKey derives the chain address directly from raw private
// key bytes.
func AddressFromPrivateKey(name string, privateKey []byte) (string, error) {
	chain, err := Normalize(name)
	if err != nil {
		return "", err
	}
	publicKey, err := PublicKeyFromPrivateKey(chain, privateKey)
	if err != nil {
		return "", err
	}
	return addressFor(chain, publicKey)
}

// Sign signs payload with the raw private key material of the given chain.
//
// secp256k1 chains and Starknet require payload to be a 32-byte digest. ed25519
// and sr25519 chains sign payload as-is.
func Sign(name string, privateKey, payload []byte) ([]byte, error) {
	chain, err := Normalize(name)
	if err != nil {
		return nil, err
	}

	switch {
	case isSecp256k1(chain):
		return signSecp256k1(chain, privateKey, payload)
	case isEd25519(chain):
		return signEd25519(privateKey, payload)
	case chain == Polkadot:
		return signSr25519(privateKey, payload)
	case chain == Starknet:
		return signStarknet(privateKey, payload)
	}

	return nil, fmt.Errorf("unsupported chain %q", chain)
}

func addressFor(chain string, publicKey []byte) (string, error) {
	switch chain {
	case Algorand:
		return algorandAddress(publicKey)
	case Bitcoin:
		return bitcoinAddress(publicKey)
	case BitcoinCash:
		return bitcoinCashAddress(publicKey)
	case Ethereum:
		return ethereumAddress(publicKey)
	case Solana:
		return solanaAddress(publicKey)
	case XRP:
		return xrpAddress(publicKey)
	case Sui:
		return suiAddress(publicKey)
	case Aptos:
		return aptosAddress(publicKey)
	case Polkadot:
		return polkadotAddress(publicKey)
	case Cosmos:
		return cosmosAddress(publicKey)
	case Starknet:
		return starknetAddress(publicKey)
	case Stellar:
		return stellarAddress(publicKey)
	case TON:
		return tonAddress(publicKey)
	case Tron:
		return tronAddress(publicKey)
	case Ultima:
		return ultimaAddress(publicKey)
	}
	return "", fmt.Errorf("unsupported chain %q", chain)
}

// SS58Address is a convenience wrapper for Substrate based address encoding.
func SS58Address(publicKey []byte, network uint16) string {
	return subkey.SS58Encode(publicKey, network)
}
