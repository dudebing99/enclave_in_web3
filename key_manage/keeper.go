package key_manage

import (
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"enclave_in_web3/chains"
	"enclave_in_web3/utils"

	"github.com/spf13/viper"
)

// EnclaveManagedKey is a key held by the in-memory keeper.
type EnclaveManagedKey struct {
	KeyId      string
	Chain      string
	Address    string
	PublicKey  string
	PrivateKey string // hex encoded raw private key material
}

// Keeper keeps private keys in memory only. There is deliberately no
// persistence layer: shutting the keeper down discards every key.
type Keeper struct {
	// 私钥保管箱
	keeper  sync.Map
	number  uint32
	maxKeys uint32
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

// Generate creates and stores a new key for the given chain.
func (k *Keeper) Generate(chain string) (EnclaveManagedKey, error) {
	keyPair, err := chains.Generate(chain)
	if err != nil {
		return EnclaveManagedKey{}, err
	}

	key := EnclaveManagedKey{
		KeyId:      utils.GenerateKeyId(),
		Chain:      keyPair.Chain,
		Address:    keyPair.Address,
		PublicKey:  keyPair.PublicKeyHex(),
		PrivateKey: keyPair.PrivateKeyHex(),
	}
	if err := k.AddKey(key, false); err != nil {
		return EnclaveManagedKey{}, err
	}
	return key, nil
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
