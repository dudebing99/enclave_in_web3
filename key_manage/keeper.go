package key_manage

import (
	"crypto/ecdsa"
	"enclave_in_web3/utils"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/crypto"
	hdwallet "github.com/miguelmota/go-ethereum-hdwallet"
	"github.com/spf13/viper"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

type EnclaveManagedKey struct {
	KeyId         string
	Address       string
	PrivateKey    string
	HdWalletIndex uint32
}

type Keeper struct {
	// 私钥保管箱
	keeper sync.Map
	number uint32

	seeds         []string
	encryptionKey []byte

	hdWalletIndex uint32
	count         int
	minSeedLen    int
	maxSeedLen    int

	mtx sync.Mutex
}

func NewKeeper() *Keeper {
	fromPathIndex := viper.GetUint32("keeper.seed.from-path-index")
	count := viper.GetInt("keeper.seed.count")
	minSeedLen := viper.GetInt("keeper.seed.minSeedLen-seed-len")
	maxSeedLen := viper.GetInt("keeper.seed.maxSeedLen-seed-len")

	return &Keeper{
		number: 0,

		hdWalletIndex: fromPathIndex,
		count:         count,
		minSeedLen:    minSeedLen,
		maxSeedLen:    maxSeedLen,
	}
}

func (k *Keeper) AddKey(enclaveManagedKey EnclaveManagedKey, ignoreExisted bool) error {
	keyId := enclaveManagedKey.KeyId

	// 设置存储私钥阈值，超过阈值不处理
	if k.number >= utils.MaxPrivateKeys {
		return errors.New("too much private keys")
	}

	// 是否已存在
	if _, ok := k.keeper.Load(keyId); ok {
		// 如果存在，是否接受忽略
		if ignoreExisted {
			return nil
		} else {
			return errors.New("private key referred to the key id exists")
		}
	}

	k.keeper.Store(keyId, enclaveManagedKey)

	atomic.AddUint32(&k.number, 1)

	return nil
}

func (k *Keeper) Get(keyId string) (privateKey string, err error) {
	if v, ok := k.keeper.Load(keyId); ok {
		return v.(EnclaveManagedKey).PrivateKey, nil
	}

	return "", errors.New(fmt.Sprintf("%s not found", keyId))
}

func (k *Keeper) GenerateKey() (EnclaveManagedKey, error) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		return EnclaveManagedKey{}, err
	}

	uuid := utils.GenerateUUID()

	key := &keystore.Key{
		Id:         uuid,
		Address:    crypto.PubkeyToAddress(privateKey.PublicKey),
		PrivateKey: privateKey,
	}

	enclaveManagedKey := EnclaveManagedKey{
		KeyId:      key.Id.String(),
		Address:    key.Address.Hex(),
		PrivateKey: hex.EncodeToString(crypto.FromECDSA(key.PrivateKey)),
	}

	return enclaveManagedKey, nil
}

func (k *Keeper) GenerateAddress(isHdWallet bool) (EnclaveManagedKey, error) {
	var privateKey *ecdsa.PrivateKey

	hdWalletIndex := uint32(0)

	if isHdWallet {
		if err := k.isReady(); err != nil {
			return EnclaveManagedKey{}, err
		}

		wallet, err := hdwallet.NewFromSeed(k.encryptionKey)
		if err != nil {
			return EnclaveManagedKey{}, err
		}

		hdWalletIndex = atomic.AddUint32(&k.hdWalletIndex, 1) - 1

		path := fmt.Sprintf("%s%d", utils.HdPathPrefix, hdWalletIndex)
		derivationPath := hdwallet.MustParseDerivationPath(path)

		account, err := wallet.Derive(derivationPath, false)
		if err != nil {
			return EnclaveManagedKey{}, err
		}

		privateKey, err = wallet.PrivateKey(account)
		if err != nil {
			return EnclaveManagedKey{}, err
		}
	} else {
		var err error
		privateKey, err = crypto.GenerateKey()
		if err != nil {
			return EnclaveManagedKey{}, err
		}
	}

	uuid := utils.GenerateUUID()

	key := &keystore.Key{
		Id:         uuid,
		Address:    crypto.PubkeyToAddress(privateKey.PublicKey),
		PrivateKey: privateKey,
	}

	enclaveManagedKey := EnclaveManagedKey{
		KeyId:         key.Id.String(),
		Address:       key.Address.Hex(),
		PrivateKey:    hex.EncodeToString(crypto.FromECDSA(key.PrivateKey)),
		HdWalletIndex: hdWalletIndex,
	}

	return enclaveManagedKey, nil
}

func (k *Keeper) GenerateHdWalletAddressWithIndex(hdWalletIndex uint32) (EnclaveManagedKey, error) {
	if err := k.isReady(); err != nil {
		return EnclaveManagedKey{}, err
	}

	wallet, err := hdwallet.NewFromSeed(k.encryptionKey)
	if err != nil {
		return EnclaveManagedKey{}, err
	}

	path := fmt.Sprintf("%s%d", utils.HdPathPrefix, hdWalletIndex)
	derivationPath := hdwallet.MustParseDerivationPath(path)

	account, err := wallet.Derive(derivationPath, false)
	if err != nil {
		return EnclaveManagedKey{}, err
	}

	privateKey, err := wallet.PrivateKey(account)
	if err != nil {
		return EnclaveManagedKey{}, err
	}

	uuid := utils.GenerateUUID()

	key := &keystore.Key{
		Id:         uuid,
		Address:    crypto.PubkeyToAddress(privateKey.PublicKey),
		PrivateKey: privateKey,
	}

	enclaveManagedKey := EnclaveManagedKey{
		KeyId:         key.Id.String(),
		Address:       key.Address.Hex(),
		PrivateKey:    hex.EncodeToString(crypto.FromECDSA(key.PrivateKey)),
		HdWalletIndex: hdWalletIndex,
	}

	return enclaveManagedKey, nil
}

func (k *Keeper) isReady() (err error) {
	if len(k.encryptionKey) == 0 {
		err = errors.New(fmt.Sprintf("encryption seeds absent, expected %d, got %d", k.count, len(k.seeds)))
		return
	}

	return
}

func (k *Keeper) SetEncryptionSeed(seed string) error {
	k.mtx.Lock()
	defer k.mtx.Unlock()

	if len(k.seeds) >= k.count {
		return errors.New("seeds is exceeded")
	}

	if len(seed) > k.maxSeedLen || len(seed) < k.minSeedLen {
		return errors.New(fmt.Sprintf("key's length should between %d and %d", k.minSeedLen, k.maxSeedLen))
	}

	k.seeds = append(k.seeds, seed)

	// 生成加密 key
	if len(k.seeds) == k.count {
		// 对种子排序，设置种子不需要关注顺序
		sort.Slice(k.seeds, func(i, j int) bool {
			return strings.Compare(k.seeds[i], k.seeds[j]) >= 0
		})

		seedsStr := ""
		for i := 0; i < len(k.seeds); i++ {
			seedsStr += k.seeds[i]
		}

		k.encryptionKey = utils.GenerateSHA256(seedsStr)
		//fmt.Println("encryption key: ", hex.EncodeToString(encryptionKey))
	}

	return nil
}

func (k *Keeper) EncryptPrivateKey(privateKey string) (hexedEncrypted string, err error) {
	err = k.isReady()
	if err != nil {
		return
	}

	encrypted, err := AesEncrypt([]byte(privateKey), k.encryptionKey)
	if err != nil {
		return
	}
	hexedEncrypted = hex.EncodeToString(encrypted)

	//fmt.Println("encrypted: ", hexedEncrypted)

	return
}

func (k *Keeper) DecryptPrivateKey(hexedEncrypted string) (decrypted string, err error) {
	err = k.isReady()
	if err != nil {
		return
	}

	encrypted, err := hex.DecodeString(hexedEncrypted)
	if err != nil {
		return
	}

	decryptedBytes, err := AesDecrypt(encrypted, k.encryptionKey)
	if err != nil {
		return
	}

	decrypted = string(decryptedBytes)
	//fmt.Println("decrypted: ", decrypted)

	return
}
