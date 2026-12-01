package chains

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/asn1"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/vedhavyas/go-subkey/v2/sr25519"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"BTC":        Bitcoin,
		"bch":        BitcoinCash,
		"algo":       Algorand,
		"eth":        Ethereum,
		"Sol":        Solana,
		"ripple":     XRP,
		"apt":        Aptos,
		"dot":        Polkadot,
		"polk":       Polkadot,
		"atom":       Cosmos,
		"trx":        Tron,
		"xlm":        Stellar,
		"strk":       Starknet,
		"uchain":     Ultima,
		" ethereum ": Ethereum,
	}
	for input, expected := range cases {
		actual, err := Normalize(input)
		if err != nil {
			t.Fatalf("Normalize(%q) returned error: %v", input, err)
		}
		if actual != expected {
			t.Fatalf("Normalize(%q) = %q, want %q", input, actual, expected)
		}
	}

	if _, err := Normalize("dogecoin"); err == nil {
		t.Fatal("Normalize should reject unsupported chains")
	}
}

func TestGenerateAllChains(t *testing.T) {
	for _, chain := range Supported() {
		chain := chain
		t.Run(chain, func(t *testing.T) {
			keyPair, err := Generate(chain)
			if err != nil {
				t.Fatalf("Generate(%q): %v", chain, err)
			}
			if keyPair.Chain != chain {
				t.Fatalf("key pair chain = %q, want %q", keyPair.Chain, chain)
			}
			if len(keyPair.PrivateKey) == 0 {
				t.Fatal("empty private key")
			}
			if keyPair.Address == "" {
				t.Fatal("empty address")
			}

			// Address must be reproducible from the private key.
			address, err := AddressFromPrivateKey(chain, keyPair.PrivateKey)
			if err != nil {
				t.Fatalf("AddressFromPrivateKey(%q): %v", chain, err)
			}
			if address != keyPair.Address {
				t.Fatalf("address mismatch: generated %q, derived %q", keyPair.Address, address)
			}
			assertAddressFormat(t, chain, keyPair.Address)
		})
	}
}

func assertAddressFormat(t *testing.T, chain, address string) {
	t.Helper()
	switch chain {
	case Algorand:
		if len(address) != 58 || strings.ToUpper(address) != address {
			t.Fatalf("unexpected algorand address %q", address)
		}
	case Bitcoin:
		if !strings.HasPrefix(address, "1") || len(address) < 26 || len(address) > 35 {
			t.Fatalf("unexpected bitcoin address %q", address)
		}
	case BitcoinCash:
		if !strings.HasPrefix(address, "bitcoincash:q") || len(address) != 54 {
			t.Fatalf("unexpected bitcoin cash address %q", address)
		}
	case Ethereum:
		if len(address) != 42 || !strings.HasPrefix(address, "0x") {
			t.Fatalf("unexpected ethereum address %q", address)
		}
	case Solana:
		if len(address) < 32 || len(address) > 44 {
			t.Fatalf("unexpected solana address %q", address)
		}
	case XRP:
		if !strings.HasPrefix(address, "r") || len(address) < 25 || len(address) > 35 {
			t.Fatalf("unexpected xrp address %q", address)
		}
	case Sui, Aptos:
		if len(address) != 66 || !strings.HasPrefix(address, "0x") {
			t.Fatalf("unexpected %s address %q", chain, address)
		}
	case Polkadot:
		if !strings.HasPrefix(address, "1") || len(address) < 45 || len(address) > 49 {
			t.Fatalf("unexpected polkadot address %q", address)
		}
	case Cosmos:
		if !strings.HasPrefix(address, "cosmos1") || len(address) != 45 {
			t.Fatalf("unexpected cosmos address %q", address)
		}
	case Starknet:
		if len(address) != 66 || !strings.HasPrefix(address, "0x") {
			t.Fatalf("unexpected starknet address %q", address)
		}
	case Stellar:
		if len(address) != 56 || !strings.HasPrefix(address, "G") {
			t.Fatalf("unexpected stellar address %q", address)
		}
	case TON:
		if len(address) != 48 || (!strings.HasPrefix(address, "UQ") && !strings.HasPrefix(address, "EQ")) {
			t.Fatalf("unexpected ton address %q", address)
		}
	case Tron:
		if !strings.HasPrefix(address, "T") || len(address) != 34 {
			t.Fatalf("unexpected tron address %q", address)
		}
	case Ultima:
		if !strings.HasPrefix(address, "UC") || len(address) != 35 {
			t.Fatalf("unexpected ultima address %q", address)
		}
	default:
		t.Fatalf("no format assertion for chain %q", chain)
	}
}

func TestKnownAddressVectors(t *testing.T) {
	privateKeyOne := make([]byte, 32)
	privateKeyOne[31] = 1

	ethereumAddress, err := AddressFromPrivateKey(Ethereum, privateKeyOne)
	if err != nil {
		t.Fatal(err)
	}
	if ethereumAddress != "0x7E5F4552091A69125d5DfCb7b8C2659029395Bdf" {
		t.Fatalf("ethereum address = %q", ethereumAddress)
	}

	bitcoinAddress, err := AddressFromPrivateKey(Bitcoin, privateKeyOne)
	if err != nil {
		t.Fatal(err)
	}
	if bitcoinAddress != "1BgGZ9tcN4rm9KBzDn7KprQz87SZ26SAMH" {
		t.Fatalf("bitcoin address = %q", bitcoinAddress)
	}

	xrpAddress, err := AddressFromPrivateKey(XRP, privateKeyOne)
	if err != nil {
		t.Fatal(err)
	}
	if xrpAddress != "rBgGZ9tc4him9KBzD8fKFiQz3fSZpaSwMH" {
		t.Fatalf("xrp address = %q", xrpAddress)
	}

	cosmosAddress, err := AddressFromPrivateKey(Cosmos, privateKeyOne)
	if err != nil {
		t.Fatal(err)
	}
	if cosmosAddress != "cosmos1w508d6qejxtdg4y5r3zarvary0c5xw7k6ah60c" {
		t.Fatalf("cosmos address = %q", cosmosAddress)
	}

	tronAddress, err := AddressFromPrivateKey(Tron, privateKeyOne)
	if err != nil {
		t.Fatal(err)
	}
	if tronAddress != "TMVQGm1qAQYVdetCeGRRkTWYYrLXuHK2HC" {
		t.Fatalf("tron address = %q", tronAddress)
	}

	ultimaPrivateKey, _ := hex.DecodeString("d95a24029a083e65563a438f987e810d2b662da748988069619b5124a74bd4c4")
	ultimaAddress, err := AddressFromPrivateKey(Ultima, ultimaPrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	if ultimaAddress != "UCTo3erAwNWi5vpwmQy8M7xckYu1uDqbgez" {
		t.Fatalf("ultima address = %q", ultimaAddress)
	}

	zeroPublicKey := make([]byte, 32)
	algorandAddress, err := AddressFromPublicKey(Algorand, zeroPublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if algorandAddress != "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAY5HFKQ" {
		t.Fatalf("algorand address = %q", algorandAddress)
	}

	stellarAddress, err := AddressFromPublicKey(Stellar, zeroPublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if stellarAddress != "GAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAWHF" {
		t.Fatalf("stellar address = %q", stellarAddress)
	}

	cashAddr, err := cashAddrEncode("bitcoincash", 0x00, mustDecodeHex("76a04053bda0a88bda5177b86a15c3b29f559873"))
	if err != nil {
		t.Fatal(err)
	}
	if cashAddr != "bitcoincash:qpm2qsznhks23z7629mms6s4cwef74vcwvy22gdx6a" {
		t.Fatalf("bitcoin cash cashaddr = %q", cashAddr)
	}

	// RFC 8032 ed25519 test vector.
	seed, _ := hex.DecodeString("9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60")
	publicKey, _ := hex.DecodeString("d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a")
	solanaAddress, err := AddressFromPublicKey(Solana, publicKey)
	if err != nil {
		t.Fatal(err)
	}
	if solanaAddress != "FVen3X669xLzsi6N2V91DoiyzHzg1uAgqiT8jZ9nS96Z" {
		t.Fatalf("solana address = %q", solanaAddress)
	}

	derivedPublicKey, err := PublicKeyFromPrivateKey(Solana, seed)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(derivedPublicKey) != hex.EncodeToString(publicKey) {
		t.Fatalf("ed25519 public key mismatch: %x", derivedPublicKey)
	}

	suiAddress, err := AddressFromPublicKey(Sui, make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	if suiAddress != "0xd8908c165dee785924e7421a0fd0418a19d5daeec395fd505a92a0fd3117e428" {
		t.Fatalf("sui address = %q", suiAddress)
	}

	aptosAddress, err := AddressFromPublicKey(Aptos, make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	if aptosAddress != "0xdc33296e4d20f0ef35ff9fd449e23ebbaa5a049a17779db3c2fe194b499aaf74" {
		t.Fatalf("aptos address = %q", aptosAddress)
	}
}

func TestTONKnownVector(t *testing.T) {
	publicKey, _ := hex.DecodeString("7843fd9de6cd858154d9a914b8c3cd0bf1dc5af3a0c1dd273586568fc4d1c002")

	raw, err := tonRawAddress(publicKey)
	if err != nil {
		t.Fatal(err)
	}
	if raw != "0:8f2983152d1480ba6af25e087d672232080b294dc8992525e35e4ff6d601f405" {
		t.Fatalf("ton raw address = %q", raw)
	}

	address, err := AddressFromPublicKey(TON, publicKey)
	if err != nil {
		t.Fatal(err)
	}
	if address != "UQCPKYMVLRSAumryXgh9ZyIyCAspTciZJSXjXk_21gH0BTYt" {
		t.Fatalf("ton address = %q", address)
	}
}

func TestSignAllChains(t *testing.T) {
	message := []byte("enclave-in-web3 multi-chain signing")
	digest := sha256.Sum256(message)

	for _, chain := range Supported() {
		chain := chain
		t.Run(chain, func(t *testing.T) {
			keyPair, err := Generate(chain)
			if err != nil {
				t.Fatal(err)
			}

			payload := message
			if RequiresDigest(chain) {
				payload = digest[:]
			}

			signature, err := Sign(chain, keyPair.PrivateKey, payload)
			if err != nil {
				t.Fatalf("Sign(%q): %v", chain, err)
			}
			if len(signature) == 0 {
				t.Fatal("empty signature")
			}
			assertSignature(t, chain, keyPair.PublicKey, keyPair.PrivateKey, message, digest[:], signature)
		})
	}
}

func assertSignature(t *testing.T, chain string, publicKey, privateKey, message, digest, signature []byte) {
	t.Helper()
	switch chain {
	case Bitcoin, BitcoinCash, XRP, Ultima:
		verifyDER(t, publicKey, digest, signature, chain)
	case Ethereum:
		if len(signature) != 65 {
			t.Fatalf("%s signature length = %d", chain, len(signature))
		}
		if signature[64] > 1 {
			t.Fatalf("%s recovery id = %d", chain, signature[64])
		}
		if !crypto.VerifySignature(publicKey, digest, signature[:64]) {
			t.Fatalf("%s signature verification failed", chain)
		}
	case Cosmos:
		if len(signature) != 64 {
			t.Fatalf("%s signature length = %d", chain, len(signature))
		}
		if !crypto.VerifySignature(publicKey, digest, signature) {
			t.Fatalf("%s signature verification failed", chain)
		}
	case Tron:
		if len(signature) != 65 {
			t.Fatalf("%s signature length = %d", chain, len(signature))
		}
		if signature[64] != 27 && signature[64] != 28 {
			t.Fatalf("%s v = %d", chain, signature[64])
		}
		if !crypto.VerifySignature(publicKey, digest, signature[:64]) {
			t.Fatalf("%s signature verification failed", chain)
		}
	case Algorand, Solana, Stellar, Sui, Aptos, TON:
		if len(signature) != ed25519.SignatureSize {
			t.Fatalf("%s signature length = %d", chain, len(signature))
		}
		if !ed25519.Verify(ed25519.PublicKey(publicKey), message, signature) {
			t.Fatalf("%s signature verification failed", chain)
		}
	case Starknet:
		if len(signature) != 64 {
			t.Fatalf("%s signature length = %d", chain, len(signature))
		}
		privateKeyStruct, err := starknetPrivateKey(privateKey)
		if err != nil {
			t.Fatal(err)
		}
		ok, err := privateKeyStruct.PublicKey.Verify(signature, digest, nil)
		if err != nil {
			t.Fatalf("%s signature verification: %v", chain, err)
		}
		if !ok {
			t.Fatalf("%s signature verification failed", chain)
		}
	case Polkadot:
		if len(signature) != 64 {
			t.Fatalf("%s signature length = %d", chain, len(signature))
		}
		verifier, err := (sr25519.Scheme{}).FromPublicKey(publicKey)
		if err != nil {
			t.Fatal(err)
		}
		if !verifier.Verify(message, signature) {
			t.Fatalf("%s signature verification failed", chain)
		}
	default:
		t.Fatalf("no signature assertion for chain %q", chain)
	}
}

func TestSecpChainsRejectNonDigestPayload(t *testing.T) {
	for _, chain := range []string{Bitcoin, BitcoinCash, Ethereum, XRP, Cosmos, Tron, Ultima, Starknet} {
		keyPair, err := Generate(chain)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Sign(chain, keyPair.PrivateKey, []byte("too short")); err == nil {
			t.Fatalf("Sign(%q) should reject a non-32-byte payload", chain)
		}
	}
}

func verifyDER(t *testing.T, publicKey, digest, signature []byte, chain string) {
	t.Helper()

	type ecdsaSignature struct {
		R, S *big.Int
	}
	parsed := ecdsaSignature{}
	if _, err := asn1.Unmarshal(signature, &parsed); err != nil {
		t.Fatalf("%s DER decode: %v", chain, err)
	}

	key, err := crypto.DecompressPubkey(publicKey)
	if err != nil {
		t.Fatal(err)
	}
	if !ecdsa.Verify(key, digest, parsed.R, parsed.S) {
		t.Fatalf("%s signature verification failed", chain)
	}
}

func TestStarknetComputeAddressVector(t *testing.T) {
	classHash, ok := new(big.Int).SetString("951442054899045155353616354734460058868858519055082696003992725251069061570", 10)
	if !ok {
		t.Fatal("invalid class hash vector")
	}
	expected, ok := new(big.Int).SetString("1357105550695717639826158786311415599375114169232402161465584707209611368775", 10)
	if !ok {
		t.Fatal("invalid address vector")
	}

	actual := starknetComputeAddress(classHash, big.NewInt(1111), []*big.Int{big.NewInt(21), big.NewInt(37)})
	if actual.Cmp(expected) != 0 {
		t.Fatalf("starknet address = %s, want %s", actual, expected)
	}
}
