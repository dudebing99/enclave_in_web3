package key_manage

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"enclave_in_web3/chains"
	"enclave_in_web3/utils"

	"github.com/spf13/viper"
	"github.com/tyler-smith/go-bip39"
)

// ErrEntropyNotFound is returned when an entropy id is not held in memory.
var ErrEntropyNotFound = errors.New("entropy not found")

// EnclaveManagedKey is a key held by the in-memory keeper.
type EnclaveManagedKey struct {
	KeyId          string
	Chain          string
	Address        string
	PublicKey      string
	PrivateKey     string // hex encoded raw private key material
	EntropyId      string
	DerivationPath string
}

type entropyRecord struct {
	// BIP39 seed derived from the 32-byte entropy / 24-word mnemonic.
	seed []byte
}

// Keeper keeps private keys in memory only. There is deliberately no
// persistence layer: shutting the keeper down discards every key.
type Keeper struct {
	// 私钥保管箱
	keeper sync.Map
	// entropy_id -> BIP39 seed
	entropies sync.Map
	number    uint32
	maxKeys   uint32
}

// NewKeeper creates an empty in-memory keeper.
func NewKeeper() *Keeper {
	maxKeys := viper.GetUint32("keeper.max-private-keys")
	if maxKeys == 0 || maxKeys > utils.MaxPrivateKeys {
		maxKeys = utils.MaxPrivateKeys
	}
	return &Keeper{maxKeys: maxKeys}
}

// AddKey stores a key. When ignoreExisted is true an already present key id is
// treated as success.
func (k *Keeper) AddKey(key EnclaveManagedKey, ignoreExisted bool) error {
	if key.KeyId == "" {
		return errors.New("key id is required")
	}

	if _, ok := k.keeper.Load(key.KeyId); ok {
		if ignoreExisted {
			return nil
		}
		return errors.New("private key referred to the key id exists")
	}

	if atomic.LoadUint32(&k.number) >= k.maxKeys {
		return errors.New("too many private keys")
	}

	k.keeper.Store(key.KeyId, key)
	atomic.AddUint32(&k.number, 1)
	return nil
}

// Get returns a key by id.
func (k *Keeper) Get(keyId string) (EnclaveManagedKey, error) {
	if value, ok := k.keeper.Load(keyId); ok {
		return value.(EnclaveManagedKey), nil
	}
	return EnclaveManagedKey{}, fmt.Errorf("key id: %s not found", keyId)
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
	if _, loaded := k.entropies.LoadOrStore(entropyID, record); loaded {
		return entropyID, nil
	}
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

// GenerateHDKey derives a key from entropy and a derivation path, stores it in
// memory, and returns it. The key id is deterministic:
// SHA-256(entropy_id || normalized_path).
func (k *Keeper) GenerateHDKey(chain, entropyID, rawPath string) (EnclaveManagedKey, error) {
	canonical, err := chains.Normalize(chain)
	if err != nil {
		return EnclaveManagedKey{}, err
	}
	path, err := chains.ParseDerivationPath(rawPath)
	if err != nil {
		return EnclaveManagedKey{}, err
	}
	entropyID = strings.ToLower(strings.TrimSpace(entropyID))
	seed, err := k.GetSeed(entropyID)
	if err != nil {
		return EnclaveManagedKey{}, err
	}

	privateKey, err := chains.DeriveHDPrivateKey(canonical, seed, path)
	if err != nil {
		return EnclaveManagedKey{}, err
	}
	keyPair, err := chains.KeyPairFromPrivateKey(canonical, privateKey)
	if err != nil {
		return EnclaveManagedKey{}, err
	}

	keyID := chains.HDKeyID(entropyID, path)
	key := EnclaveManagedKey{
		KeyId:          keyID,
		Chain:          canonical,
		Address:        keyPair.Address,
		PublicKey:      keyPair.PublicKeyHex(),
		PrivateKey:     keyPair.PrivateKeyHex(),
		EntropyId:      entropyID,
		DerivationPath: path.String(),
	}

	if existing, ok := k.keeper.Load(keyID); ok {
		existingKey := existing.(EnclaveManagedKey)
		if existingKey.Chain != key.Chain || existingKey.Address != key.Address {
			return EnclaveManagedKey{}, fmt.Errorf("key id collision for %s", keyID)
		}
		return existingKey, nil
	}

	if err := k.AddKey(key, false); err != nil {
		return EnclaveManagedKey{}, err
	}
	return key, nil
}

// LastHardenedPublicKey returns the BIP32 extended public key at the last
// hardened component of a path.
func (k *Keeper) LastHardenedPublicKey(chain, entropyID, rawPath string) (*chains.HardenedPublicKey, error) {
	seed, err := k.GetSeed(entropyID)
	if err != nil {
		return nil, err
	}
	path, err := chains.ParseDerivationPath(rawPath)
	if err != nil {
		return nil, err
	}
	return chains.GetLastHardenedPublicKey(chain, seed, path)
}

// Sign signs payload with a stored key.
func (k *Keeper) Sign(key EnclaveManagedKey, payload []byte) ([]byte, error) {
	privateKey, err := hex.DecodeString(key.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("decode private key: %w", err)
	}
	return chains.Sign(key.Chain, privateKey, payload)
}

// Count returns the number of keys currently held in memory.
func (k *Keeper) Count() uint32 {
	return atomic.LoadUint32(&k.number)
}
