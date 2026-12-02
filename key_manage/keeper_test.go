package key_manage

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"

	"enclave_in_web3/chains"

	"github.com/tyler-smith/go-bip39"
)

func TestSetEntropyDerivesBIP39Seed(t *testing.T) {
	keeper := NewKeeper()
	entropy := make([]byte, 32)

	entropyID, err := keeper.SetEntropy(entropy)
	if err != nil {
		t.Fatal(err)
	}
	if entropyID != chains.EntropyID(entropy) {
		t.Fatalf("entropy id = %s, want %s", entropyID, chains.EntropyID(entropy))
	}

	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		t.Fatal(err)
	}
	if len(strings.Fields(mnemonic)) != 24 {
		t.Fatalf("expected 24 words, got %d", len(strings.Fields(mnemonic)))
	}
	expectedSeed := bip39.NewSeed(mnemonic, "")

	seed, err := keeper.GetSeed(entropyID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(seed, expectedSeed) {
		t.Fatalf("seed does not match BIP39 seed")
	}

	// Registering the same entropy must be idempotent.
	again, err := keeper.SetEntropy(entropy)
	if err != nil {
		t.Fatal(err)
	}
	if again != entropyID {
		t.Fatalf("entropy id changed: %s -> %s", entropyID, again)
	}
}

func TestSetEntropyRejectsWrongLength(t *testing.T) {
	keeper := NewKeeper()
	for _, length := range []int{0, 16, 31, 33, 64} {
		if _, err := keeper.SetEntropy(make([]byte, length)); err == nil {
			t.Fatalf("SetEntropy(%d bytes) should fail", length)
		}
	}
}

func TestEntropyToAddressFlowUsesBIP39(t *testing.T) {
	keeper := NewKeeper()
	entropy := make([]byte, 32)

	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		t.Fatal(err)
	}
	const expectedMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon art"
	if mnemonic != expectedMnemonic {
		t.Fatalf("mnemonic = %q", mnemonic)
	}

	const expectedSeedHex = "408b285c123836004f4b8842c89324c1f01382450c0d439af345ba7fc49acf705489c6fc77dbd4e3dc1dd8cc6bc9f043db8ada1e243c4a0eafb290d399480840"
	if actual := hex.EncodeToString(bip39.NewSeed(mnemonic, "")); actual != expectedSeedHex {
		t.Fatalf("BIP39 seed = %s", actual)
	}

	entropyID, err := keeper.SetEntropy(entropy)
	if err != nil {
		t.Fatal(err)
	}
	seed, err := keeper.GetSeed(entropyID)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(seed) != expectedSeedHex {
		t.Fatalf("keeper seed = %x", seed)
	}

	key, err := keeper.GenerateHDKey(chains.Ethereum, entropyID, "m/44'/60'/0'/0/0")
	if err != nil {
		t.Fatal(err)
	}
	const expectedAddress = "0xf278cf59f82edcf871d630f28ecc8056f25c1cdb"
	if !strings.EqualFold(key.Address, expectedAddress) {
		t.Fatalf("address = %s, want %s", key.Address, expectedAddress)
	}
}

func TestKeeperHDAddressMatchesDirectDerivation(t *testing.T) {
	keeper := NewKeeper()
	entropy := make([]byte, 32)
	for i := range entropy {
		entropy[i] = byte(i)
	}

	entropyID, err := keeper.SetEntropy(entropy)
	if err != nil {
		t.Fatal(err)
	}
	seed, err := keeper.GetSeed(entropyID)
	if err != nil {
		t.Fatal(err)
	}

	for index, chain := range chains.Supported() {
		chain := chain
		pathString := fmt.Sprintf("m/44'/60'/0'/0'/%d'", index)
		path, err := chains.ParseDerivationPath(pathString)
		if err != nil {
			t.Fatal(err)
		}

		key, err := keeper.GenerateHDKey(chain, entropyID, pathString)
		if err != nil {
			t.Fatalf("GenerateHDKey(%s): %v", chain, err)
		}

		privateKey, err := chains.DeriveHDPrivateKey(chain, seed, path)
		if err != nil {
			t.Fatalf("DeriveHDPrivateKey(%s): %v", chain, err)
		}
		direct, err := chains.KeyPairFromPrivateKey(chain, privateKey)
		if err != nil {
			t.Fatalf("KeyPairFromPrivateKey(%s): %v", chain, err)
		}

		if key.Address != direct.Address {
			t.Fatalf("%s address: keeper=%s direct=%s", chain, key.Address, direct.Address)
		}
		if key.PublicKey != direct.PublicKeyHex() {
			t.Fatalf("%s public key: keeper=%s direct=%s", chain, key.PublicKey, direct.PublicKeyHex())
		}
	}
}
