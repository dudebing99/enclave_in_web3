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

// DeriveKey derives the key pair for a chain and derivation path from the
// stored BIP39 seed. The private key is returned for immediate use and is not
// retained by the keeper; callers should clear it after use.
func (k *Keeper) DeriveKey(chain, entropyID string, path chains.DerivationPath) (*chains.KeyPair, error) {
	if _, err := chains.Normalize(chain); err != nil {
		return nil, err
	}

	seed, err := k.GetSeed(entropyID)
	if err != nil {
		return nil, err
	}

	privateKey, err := chains.DeriveHDPrivateKey(chain, seed, path)
	if err != nil {
		return nil, err
	}
	return chains.KeyPairFromPrivateKey(chain, privateKey)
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
