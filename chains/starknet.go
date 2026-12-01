package chains

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"

	starkcurve "github.com/consensys/gnark-crypto/ecc/stark-curve"
	"github.com/consensys/gnark-crypto/ecc/stark-curve/ecdsa"
	"github.com/consensys/gnark-crypto/ecc/stark-curve/fp"
	"github.com/consensys/gnark-crypto/ecc/stark-curve/fr"
	pedersen "github.com/consensys/gnark-crypto/ecc/stark-curve/pedersen-hash"
)

// starknetAccountClassHashHex is the OpenZeppelin account class hash used to
// derive a counterfactual account address. It can be replaced when a keeper is
// expected to manage accounts deployed with a different class.
const starknetAccountClassHashHex = "0x061dac032f228abef9c6626f995015233097ae253a7f72d68552db02f2971b8f"

var (
	// "STARKNET_CONTRACT_ADDRESS" as a field element.
	starknetContractAddressPrefix = mustParseBigIntHex("535441524b4e45545f434f4e54524143545f41444452455353")
	starknetAccountClassHash      = mustParseBigIntHex(starknetAccountClassHashHex[2:])
	// L2_ADDRESS_UPPER_BOUND = 2**251 - 256.
	starknetL2AddressUpperBound = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 251), big.NewInt(256))
)

func mustParseBigIntHex(value string) *big.Int {
	parsed, ok := new(big.Int).SetString(value, 16)
	if !ok {
		panic("invalid starknet constant")
	}
	return parsed
}

// generateStarknet creates a Stark-curve key pair and its counterfactual
// account address.
func generateStarknet() (*KeyPair, error) {
	privateKey, err := ecdsa.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate starknet key: %w", err)
	}

	// PrivateKey.Bytes() is publicKey(32) || scalar(32).
	encoded := privateKey.Bytes()
	if len(encoded) != 64 {
		return nil, fmt.Errorf("unexpected starknet private key length %d", len(encoded))
	}
	scalar := append([]byte{}, encoded[32:]...)
	publicKey := privateKey.PublicKey.A.X.Bytes()

	address, err := starknetAddress(publicKey[:])
	if err != nil {
		return nil, err
	}
	return &KeyPair{
		Chain:      Starknet,
		PrivateKey: scalar,
		PublicKey:  append([]byte{}, publicKey[:]...),
		Address:    address,
	}, nil
}

// starknetAddress derives the counterfactual OpenZeppelin account address for
// a Stark public key. salt is fixed to 0 and the deployer address is 0.
func starknetAddress(publicKey []byte) (string, error) {
	if len(publicKey) != 32 {
		return "", fmt.Errorf("starknet address: invalid Stark public key length %d", len(publicKey))
	}

	publicKeyX := new(big.Int).SetBytes(publicKey)
	address := starknetComputeAddress(starknetAccountClassHash, big.NewInt(0), []*big.Int{publicKeyX})
	return "0x" + hex.EncodeToString(address.FillBytes(make([]byte, 32))), nil
}

// starknetComputeAddress implements the contract address formula:
//
//	hash(prefix, deployer, salt, class_hash, hash(calldata)) % (2**251 - 256)
func starknetComputeAddress(classHash, salt *big.Int, calldata []*big.Int) *big.Int {
	calldataHash := starknetHashOnElements(calldata)
	rawAddress := starknetHashOnElements([]*big.Int{
		starknetContractAddressPrefix,
		big.NewInt(0), // deployer address
		salt,
		classHash,
		calldataHash,
	})
	return new(big.Int).Mod(rawAddress, starknetL2AddressUpperBound)
}

// starknetHashOnElements implements Starknet's Pedersen hash chain:
// h(h(h(0, data[0]), data[1]), ..., len(data)).
func starknetHashOnElements(elements []*big.Int) *big.Int {
	accumulator := big.NewInt(0)
	for _, element := range elements {
		accumulator = starknetPedersen(accumulator, element)
	}
	return starknetPedersen(accumulator, big.NewInt(int64(len(elements))))
}

func starknetPedersen(left, right *big.Int) *big.Int {
	var leftElement, rightElement fp.Element
	leftElement.SetBigInt(left)
	rightElement.SetBigInt(right)

	result := pedersen.Pedersen(&leftElement, &rightElement)
	var out big.Int
	result.BigInt(&out)
	return &out
}

func starknetScalar(privateKey []byte) (*big.Int, error) {
	if len(privateKey) != 32 {
		return nil, fmt.Errorf("invalid starknet private key length %d", len(privateKey))
	}
	scalar := new(big.Int).SetBytes(privateKey)
	if scalar.Sign() == 0 || scalar.Cmp(fr.Modulus()) >= 0 {
		return nil, fmt.Errorf("starknet private key is outside the curve order")
	}
	return scalar, nil
}

func starknetPrivateKey(privateKey []byte) (*ecdsa.PrivateKey, error) {
	scalar, err := starknetScalar(privateKey)
	if err != nil {
		return nil, err
	}

	var point starkcurve.G1Affine
	point.ScalarMultiplicationBase(scalar)
	publicKeyBytes := point.Bytes()

	var publicKey ecdsa.PublicKey
	if _, err := publicKey.SetBytes(publicKeyBytes[:]); err != nil {
		return nil, fmt.Errorf("invalid starknet public key: %w", err)
	}

	input := make([]byte, 0, 64)
	input = append(input, publicKey.Bytes()...)
	input = append(input, privateKey...)

	var result ecdsa.PrivateKey
	if _, err := result.SetBytes(input); err != nil {
		return nil, fmt.Errorf("invalid starknet private key: %w", err)
	}
	return &result, nil
}

func starknetPublicKeyFromPrivate(privateKey []byte) ([]byte, error) {
	scalar, err := starknetScalar(privateKey)
	if err != nil {
		return nil, err
	}

	var point starkcurve.G1Affine
	point.ScalarMultiplicationBase(scalar)
	publicKey := point.X.Bytes()
	return append([]byte{}, publicKey[:]...), nil
}

// signStarknet signs a 32-byte Starknet message hash and returns r || s.
func signStarknet(privateKey, payload []byte) ([]byte, error) {
	if len(payload) != 32 {
		return nil, fmt.Errorf("starknet signature payload must be a 32-byte hash, got %d bytes", len(payload))
	}
	privateKeyStruct, err := starknetPrivateKey(privateKey)
	if err != nil {
		return nil, err
	}
	return privateKeyStruct.Sign(payload, nil)
}
