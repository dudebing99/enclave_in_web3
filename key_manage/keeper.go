package key_manage

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"enclave_in_web3/chains"

	"github.com/tyler-smith/go-bip39"
)

// ErrEntropyNotFound is returned when an entropy id is not held in memory.
var ErrEntropyNotFound = errors.New("entropy not found")

type entropyRecord struct {
	// BIP39 seed derived from the 32-byte entropy / 24-word mnemonic.
	seed []byte
}

// Keeper holds BIP39 seeds in memory only and derives private keys on demand.
//
// Derived private keys are never stored or cached: every address and signature
// request re-derives the key from the seed. There is deliberately no
// persistence layer, so shutting the keeper down discards every registered
// entropy.
type Keeper struct {
	// entropy_id -> BIP39 seed
	entropies sync.Map
}

// NewKeeper creates an empty in-memory keeper.
func NewKeeper() *Keeper {
	return &Keeper{}
}

// SetEntropy converts 32-byte BIP39 entropy into a 24-word mnemonic, derives
// the BIP39 seed, and stores the seed in memory. It returns SHA-256(entropy) as
// the entropy id. The entropy, mnemonic and seed are never returned by the API.
func (k *Keeper) SetEntropy(entropy []byte) (string, error) {
	if len(entropy) != 32 {
		return "", fmt.Errorf("entropy must be exactly 32 bytes, got %d", len(entropy))
	}

	entropyID := chains.EntropyID(entropy)
	if _, ok := k.entropies.Load(entropyID); ok {
		return entropyID, nil
	}

	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		return "", fmt.Errorf("generate mnemonic: %w", err)
	}
	seed := bip39.NewSeed(mnemonic, "")

	record := entropyRecord{seed: append([]byte(nil), seed...)}
	k.entropies.LoadOrStore(entropyID, record)
	return entropyID, nil
}

// GetSeed returns the BIP39 seed for an entropy id.
func (k *Keeper) GetSeed(entropyID string) ([]byte, error) {
	entropyID = strings.ToLower(strings.TrimSpace(entropyID))
	value, ok := k.entropies.Load(entropyID)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrEntropyNotFound, entropyID)
	}
	record := value.(entropyRecord)
	return append([]byte(nil), record.seed...), nil
}

// DeriveKeys derives one key pair per path from a single BIP39 seed lookup.
// The private keys are returned for immediate use and are not retained by the
// keeper; callers should clear them after use.
func (k *Keeper) DeriveKeys(chain, entropyID string, paths []chains.DerivationPath) ([]*chains.KeyPair, error) {
	if len(paths) == 0 {
		return nil, errors.New("at least one derivation path is required")
	}
	canonical, err := chains.Normalize(chain)
	if err != nil {
		return nil, err
	}

	seed, err := k.GetSeed(entropyID)
	if err != nil {
		return nil, err
	}

	keys := make([]*chains.KeyPair, 0, len(paths))
	for _, path := range paths {
		privateKey, err := chains.DeriveHDPrivateKey(canonical, seed, path)
		if err != nil {
			clearKeyPairs(keys)
			return nil, err
		}
		keyPair, err := chains.KeyPairFromPrivateKey(canonical, privateKey)
		if err != nil {
			clearKeyPairs(keys)
			return nil, err
		}
		keys = append(keys, keyPair)
	}
	return keys, nil
}

// DeriveKey derives the key pair for a single derivation path.
func (k *Keeper) DeriveKey(chain, entropyID string, path chains.DerivationPath) (*chains.KeyPair, error) {
	keys, err := k.DeriveKeys(chain, entropyID, []chains.DerivationPath{path})
	if err != nil {
		return nil, err
	}
	return keys[0], nil
}

// clearKeyPairs wipes private key material that will not be returned.
func clearKeyPairs(keys []*chains.KeyPair) {
	for _, key := range keys {
		if key != nil {
			clear(key.PrivateKey)
		}
	}
}

// LastHardenedPublicKey returns the BIP32 extended public key at the last
// hardened component of a path.
func (k *Keeper) LastHardenedPublicKey(chain, entropyID string, path chains.DerivationPath) (*chains.HardenedPublicKey, error) {
	seed, err := k.GetSeed(entropyID)
	if err != nil {
		return nil, err
	}
	return chains.GetLastHardenedPublicKey(chain, seed, path)
}

// Sign derives the key for chain/entropyID/path and signs payload. The derived
// private key exists only for the duration of the call.
func (k *Keeper) Sign(chain, entropyID string, path chains.DerivationPath, payload []byte) ([]byte, error) {
	keyPair, err := k.DeriveKey(chain, entropyID, path)
	if err != nil {
		return nil, err
	}
	defer clear(keyPair.PrivateKey)

	return chains.Sign(keyPair.Chain, keyPair.PrivateKey, payload)
}
