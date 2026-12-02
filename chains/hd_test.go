package chains

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

func TestEntropyID(t *testing.T) {
	entropy := make([]byte, 32)
	for i := range entropy {
		entropy[i] = byte(i)
	}
	expected := "630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd"
	if actual := EntropyID(entropy); actual != expected {
		t.Fatalf("EntropyID = %s, want %s", actual, expected)
	}
}

func TestParseDerivationPath(t *testing.T) {
	cases := map[string]string{
		"":                      "m",
		"m":                     "m",
		"M":                     "m",
		"m/44'/60'/0'/0/0":      "m/44'/60'/0'/0/0",
		"44h/60H/0'/0/0":        "m/44'/60'/0'/0/0",
		"m/0/1/2":               "m/0/1/2",
		"m/2147483647'":         "m/2147483647'",
		" m/44'/60'/0'/0/0 ":    "m/44'/60'/0'/0/0",
		"m/0000000000000000001": "m/1",
	}
	for input, expected := range cases {
		path, err := ParseDerivationPath(input)
		if err != nil {
			t.Fatalf("ParseDerivationPath(%q): %v", input, err)
		}
		if path.String() != expected {
			t.Fatalf("ParseDerivationPath(%q) = %q, want %q", input, path.String(), expected)
		}
	}

	invalid := []string{
		"m/", "m//0", "m/-1", "m/2147483648", "m/abc", "m/1''",
	}
	for _, input := range invalid {
		if _, err := ParseDerivationPath(input); err == nil {
			t.Fatalf("ParseDerivationPath(%q) should fail", input)
		}
	}
}

func TestHDKeyID(t *testing.T) {
	path, err := ParseDerivationPath("m/44'/60'/0'/0/0")
	if err != nil {
		t.Fatal(err)
	}
	expected := "ba9b4504ea84b81247350e368cec999c682e62d77140347c840a135e3e42c8ee"
	if actual := HDKeyID("abc", path); actual != expected {
		t.Fatalf("HDKeyID = %s, want %s", actual, expected)
	}

	// Entropy id is a fixed-length hex string, so the ID is stable across
	// aliases after the path is normalized.
	aliasPath, _ := ParseDerivationPath("44h/60H/0'/0/0")
	aliasID := HDKeyID("ABC", aliasPath)
	if aliasID != HDKeyID("abc", path) {
		t.Fatal("HDKeyID should normalize entropy id and path")
	}
}

func TestBIP32MasterXPub(t *testing.T) {
	seed := mustDecodeHex("000102030405060708090a0b0c0d0e0f")
	path, _ := ParseDerivationPath("m")
	result, err := GetLastHardenedPublicKey(Ethereum, seed, path)
	if err != nil {
		t.Fatal(err)
	}
	expected := "xpub661MyMwAqRbcFtXgS5sYJABqqG9YLmC4Q1Rdap9gSE8NqtwybGhePY2gZ29ESFjqJoCu1Rupje8YtGqsefD265TMg7usUDFdp6W1EGMcet8"
	if result.XPub != expected {
		t.Fatalf("master xpub = %s, want %s", result.XPub, expected)
	}
	if result.HardenedPath != "m" || result.RemainingPath != "" {
		t.Fatalf("unexpected path split: %q / %q", result.HardenedPath, result.RemainingPath)
	}
}

func TestBIP32LastHardenedXPub(t *testing.T) {
	seed := mustDecodeHex("000102030405060708090a0b0c0d0e0f")
	path, _ := ParseDerivationPath("m/0'/1/2'/2/1000000000")
	result, err := GetLastHardenedPublicKey(Ethereum, seed, path)
	if err != nil {
		t.Fatal(err)
	}
	if result.HardenedPath != "m/0'/1/2'" {
		t.Fatalf("hardened path = %q", result.HardenedPath)
	}
	if result.RemainingPath != "2/1000000000" {
		t.Fatalf("remaining path = %q", result.RemainingPath)
	}
	expected := "xpub6D4BDPcP2GT577Vvch3R8wDkScZWzQzMMUm3PWbmWvVJrZwQY4VUNgqFJPMM3No2dFDFGTsxxpG5uJh7n7epu4trkrX7x7DogT5Uv6fcLW5"
	if result.XPub != expected {
		t.Fatalf("hardened xpub = %s, want %s", result.XPub, expected)
	}
	if len(result.PublicKey) != 33 {
		t.Fatalf("unexpected public key length: %d", len(result.PublicKey))
	}
}

func TestBIP32NoHardenedPath(t *testing.T) {
	seed := mustDecodeHex("000102030405060708090a0b0c0d0e0f")
	path, _ := ParseDerivationPath("m/0/1")
	result, err := GetLastHardenedPublicKey(Bitcoin, seed, path)
	if err != nil {
		t.Fatal(err)
	}
	if result.HardenedPath != "m" || result.RemainingPath != "0/1" {
		t.Fatalf("unexpected split: %q / %q", result.HardenedPath, result.RemainingPath)
	}
}

func TestSLIP10KnownVector(t *testing.T) {
	seed := mustDecodeHex("000102030405060708090a0b0c0d0e0f")

	masterPath, _ := ParseDerivationPath("m")
	masterKey, err := DeriveHDPrivateKey(Solana, seed, masterPath)
	if err != nil {
		t.Fatal(err)
	}
	if actual := hex.EncodeToString(masterKey); actual != "2b4be7f19ee27bbf30c667b642d5f4aa69fd169872f8fc3059c08ebae2eb19e7" {
		t.Fatalf("slip10 master key = %s", actual)
	}

	childPath, _ := ParseDerivationPath("m/0'")
	childKey, err := DeriveHDPrivateKey(Solana, seed, childPath)
	if err != nil {
		t.Fatal(err)
	}
	if actual := hex.EncodeToString(childKey); actual != "68e0fe46dfb67e368c75379acec591dad19df3cde26e63b93a8e704f1dade7a3" {
		t.Fatalf("slip10 child key = %s", actual)
	}

	if _, err := DeriveHDPrivateKey(Solana, seed, mustPath(t, "m/0")); err == nil {
		t.Fatal("SLIP-0010 derivation should reject non-hardened components")
	}
}

func TestPublicDerivationRejectsNonSecpChains(t *testing.T) {
	seed := mustDecodeHex("000102030405060708090a0b0c0d0e0f")
	path, _ := ParseDerivationPath("m/0'")
	if _, err := GetLastHardenedPublicKey(Solana, seed, path); err == nil {
		t.Fatal("public derivation should reject ed25519 chains")
	}
}

func TestHDDerivationRejectsStarknetNonHardenedPath(t *testing.T) {
	seed := mustDecodeHex("000102030405060708090a0b0c0d0e0f")
	path, _ := ParseDerivationPath("m/44'/9004'/0'/0/0")
	if _, err := DeriveHDPrivateKey(Starknet, seed, path); err == nil {
		t.Fatal("starknet HD derivation should require hardened components")
	}
}

func TestHDDerivationAllChains(t *testing.T) {
	seed := make([]byte, 64)
	for i := range seed {
		seed[i] = byte(i)
	}

	for _, chain := range Supported() {
		pathString := "m/44'/60'/0'/0/0"
		if !strings.HasPrefix(chain, "bitcoin") && !strings.HasPrefix(chain, "ethereum") &&
			chain != XRP && chain != Cosmos && chain != Tron && chain != Ultima {
			pathString = "m/44'/60'/0'/0'"
		}

		path, err := ParseDerivationPath(pathString)
		if err != nil {
			t.Fatal(err)
		}
		privateKey, err := DeriveHDPrivateKey(chain, seed, path)
		if err != nil {
			t.Fatalf("DeriveHDPrivateKey(%s): %v", chain, err)
		}
		if len(privateKey) == 0 {
			t.Fatalf("empty private key for %s", chain)
		}
		keyPair, err := KeyPairFromPrivateKey(chain, privateKey)
		if err != nil {
			t.Fatalf("KeyPairFromPrivateKey(%s): %v", chain, err)
		}
		if keyPair.Address == "" {
			t.Fatalf("empty address for %s", chain)
		}

		again, err := DeriveHDPrivateKey(chain, seed, path)
		if err != nil {
			t.Fatal(err)
		}
		if hex.EncodeToString(privateKey) != hex.EncodeToString(again) {
			t.Fatalf("non-deterministic derivation for %s", chain)
		}
	}
}

func mustPath(t *testing.T, value string) DerivationPath {
	t.Helper()
	path, err := ParseDerivationPath(value)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestEntropyIDIsSHA256(t *testing.T) {
	entropy := mustDecodeHex("000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f")
	sum := sha256.Sum256(entropy)
	if EntropyID(entropy) != hex.EncodeToString(sum[:]) {
		t.Fatal("EntropyID does not match sha256")
	}
}

func TestBIP32PublicDerivationMatchesPrivateDerivation(t *testing.T) {
	seed := mustDecodeHex("000102030405060708090a0b0c0d0e0f")
	path := mustPath(t, "m/0'/1/2'/2/1000000000")

	result, err := GetLastHardenedPublicKey(Ethereum, seed, path)
	if err != nil {
		t.Fatal(err)
	}

	remaining, err := ParseDerivationPath(result.RemainingPath)
	if err != nil {
		t.Fatal(err)
	}
	publicKey, chainCode := parseXPub(t, result.XPub)
	for _, index := range remaining.Indices {
		publicKey, chainCode, err = derivePublicChild(publicKey, chainCode, index)
		if err != nil {
			t.Fatal(err)
		}
	}

	privateKey, err := DeriveHDPrivateKey(Ethereum, seed, path)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := PublicKeyFromPrivateKey(Ethereum, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(publicKey) != hex.EncodeToString(expected) {
		t.Fatalf("public derivation mismatch: got %x want %x", publicKey, expected)
	}
}

func derivePublicChild(publicKey, chainCode []byte, index uint32) ([]byte, []byte, error) {
	if index >= FirstHardenedChild {
		return nil, nil, fmt.Errorf("cannot derive hardened child from public key")
	}

	mac := hmac.New(sha512.New, chainCode)
	if _, err := mac.Write(publicKey); err != nil {
		return nil, nil, err
	}
	if _, err := mac.Write(serializeUint32(index)); err != nil {
		return nil, nil, err
	}
	sum := mac.Sum(nil)

	left := new(big.Int).SetBytes(sum[:32])
	if left.Cmp(crypto.S256().Params().N) >= 0 {
		return nil, nil, fmt.Errorf("invalid child key")
	}

	x, y := crypto.S256().ScalarBaseMult(left.Bytes())
	parent, err := crypto.DecompressPubkey(publicKey)
	if err != nil {
		return nil, nil, err
	}
	childX, childY := crypto.S256().Add(x, y, parent.X, parent.Y)
	child := crypto.CompressPubkey(&ecdsa.PublicKey{Curve: crypto.S256(), X: childX, Y: childY})
	return child, sum[32:], nil
}

func TestXPubDerivedAddressMatchesDirectAddress(t *testing.T) {
	seed := make([]byte, 64)
	for i := range seed {
		seed[i] = byte(i)
	}

	secpChains := []string{Bitcoin, BitcoinCash, Ethereum, XRP, Cosmos, Tron, Ultima}
	paths := []string{
		"m/44'/60'/0'/0/0",
		"m/0/1/2",
	}

	for _, chain := range secpChains {
		chain := chain
		for _, pathString := range paths {
			pathString := pathString
			t.Run(chain+"/"+pathString, func(t *testing.T) {
				path := mustPath(t, pathString)

				privateKey, err := DeriveHDPrivateKey(chain, seed, path)
				if err != nil {
					t.Fatal(err)
				}
				direct, err := KeyPairFromPrivateKey(chain, privateKey)
				if err != nil {
					t.Fatal(err)
				}

				hardened, err := GetLastHardenedPublicKey(chain, seed, path)
				if err != nil {
					t.Fatal(err)
				}
				publicKey, chainCode := parseXPub(t, hardened.XPub)

				remaining, err := ParseDerivationPath(hardened.RemainingPath)
				if err != nil {
					t.Fatal(err)
				}
				for _, index := range remaining.Indices {
					publicKey, chainCode, err = derivePublicChild(publicKey, chainCode, index)
					if err != nil {
						t.Fatal(err)
					}
				}

				address, err := AddressFromPublicKey(chain, publicKey)
				if err != nil {
					t.Fatal(err)
				}
				if address != direct.Address {
					t.Fatalf("xpub address = %s, direct address = %s", address, direct.Address)
				}
			})
		}
	}
}

func parseXPub(t *testing.T, extendedKey string) (publicKey, chainCode []byte) {
	t.Helper()

	raw, err := base58Decode(extendedKey)
	if err != nil {
		t.Fatalf("decode xpub: %v", err)
	}
	if len(raw) != 82 {
		t.Fatalf("xpub length = %d, want 82", len(raw))
	}
	payload := raw[:78]
	checksum := raw[78:]
	if !bytes.Equal(doubleSHA256(payload)[:4], checksum) {
		t.Fatal("invalid xpub checksum")
	}
	if !bytes.Equal(payload[:4], []byte{0x04, 0x88, 0xB2, 0x1E}) {
		t.Fatalf("unexpected xpub version: %x", payload[:4])
	}
	if payload[45] != 0x02 && payload[45] != 0x03 {
		t.Fatalf("unexpected public key prefix: %x", payload[45])
	}

	return append([]byte(nil), payload[45:78]...), append([]byte(nil), payload[13:45]...)
}
