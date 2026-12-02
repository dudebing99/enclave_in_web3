package chains

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/binary"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/crypto"
)

const bip32HardenedOffset = uint32(0x80000000)

// bip32ExtendedKey is the private BIP32 node state.
type bip32ExtendedKey struct {
	key               []byte // 32-byte secp256k1 private key
	chainCode         []byte // 32-byte chain code
	depth             byte
	parentFingerprint [4]byte
	childNumber       uint32
}

func newBIP32Master(seed []byte) (*bip32ExtendedKey, error) {
	mac := hmac.New(sha512.New, []byte("Bitcoin seed"))
	if _, err := mac.Write(seed); err != nil {
		return nil, fmt.Errorf("bip32 master hmac: %w", err)
	}
	sum := mac.Sum(nil)

	key := append([]byte(nil), sum[:32]...)
	if err := validateBIP32PrivateKey(key); err != nil {
		return nil, err
	}
	return &bip32ExtendedKey{
		key:       key,
		chainCode: append([]byte(nil), sum[32:]...),
	}, nil
}

func (k *bip32ExtendedKey) derive(index uint32) (*bip32ExtendedKey, error) {
	if k.depth == 255 {
		return nil, fmt.Errorf("bip32 derivation depth exceeds 255")
	}

	data := make([]byte, 0, 37)
	if index >= bip32HardenedOffset {
		data = append(data, 0x00)
		data = append(data, k.key...)
	} else {
		publicKey, err := compressedSecpPublicKey(k.key)
		if err != nil {
			return nil, err
		}
		data = append(data, publicKey...)
	}
	data = append(data, serializeUint32(index)...)

	mac := hmac.New(sha512.New, k.chainCode)
	if _, err := mac.Write(data); err != nil {
		return nil, fmt.Errorf("bip32 child hmac: %w", err)
	}
	sum := mac.Sum(nil)

	left := new(big.Int).SetBytes(sum[:32])
	order := crypto.S256().Params().N
	if left.Cmp(order) >= 0 {
		return nil, fmt.Errorf("bip32 child key is out of range")
	}

	parent := new(big.Int).SetBytes(k.key)
	child := new(big.Int).Add(parent, left)
	child.Mod(child, order)
	if child.Sign() == 0 {
		return nil, fmt.Errorf("bip32 child key is zero")
	}

	parentPublicKey, err := compressedSecpPublicKey(k.key)
	if err != nil {
		return nil, err
	}
	fingerprint := hash160(parentPublicKey)
	var parentFingerprint [4]byte
	copy(parentFingerprint[:], fingerprint[:4])

	return &bip32ExtendedKey{
		key:               child.FillBytes(make([]byte, 32)),
		chainCode:         append([]byte(nil), sum[32:]...),
		depth:             k.depth + 1,
		parentFingerprint: parentFingerprint,
		childNumber:       index,
	}, nil
}

func (k *bip32ExtendedKey) derivePath(path DerivationPath) (*bip32ExtendedKey, error) {
	current := k
	for _, index := range path.Indices {
		next, err := current.derive(index)
		if err != nil {
			return nil, err
		}
		current = next
	}
	return current, nil
}

func (k *bip32ExtendedKey) publicKey() ([]byte, error) {
	return compressedSecpPublicKey(k.key)
}

// serializedPublicKey returns a standard BIP32 xpub (mainnet version bytes).
func (k *bip32ExtendedKey) serializedPublicKey() (string, error) {
	publicKey, err := k.publicKey()
	if err != nil {
		return "", err
	}

	payload := make([]byte, 0, 78)
	payload = append(payload, 0x04, 0x88, 0xB2, 0x1E) // xpub
	payload = append(payload, k.depth)
	payload = append(payload, k.parentFingerprint[:]...)
	payload = append(payload, serializeUint32(k.childNumber)...)
	payload = append(payload, k.chainCode...)
	payload = append(payload, publicKey...)
	return base58CheckEncode(payload), nil
}

func compressedSecpPublicKey(privateKey []byte) ([]byte, error) {
	key, err := crypto.ToECDSA(privateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid secp256k1 private key: %w", err)
	}
	return crypto.CompressPubkey(&key.PublicKey), nil
}

func validateBIP32PrivateKey(privateKey []byte) error {
	value := new(big.Int).SetBytes(privateKey)
	if value.Sign() == 0 || value.Cmp(crypto.S256().Params().N) >= 0 {
		return fmt.Errorf("bip32 private key is out of range")
	}
	return nil
}

func serializeUint32(value uint32) []byte {
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], value)
	return buf[:]
}
