package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"enclave_in_web3/chains"
	"enclave_in_web3/enclave"
	pb "enclave_in_web3/proto"

	"google.golang.org/protobuf/encoding/protojson"
)

const testDerivationPath = "m/44'/60'/0'/0'"

func testPathForChain(index int) string {
	return fmt.Sprintf("m/44'/60'/0'/0'/%d'", index)
}

func newTestServer() *EnclaveServer {
	return &EnclaveServer{Keeper: enclave.NewKeeper()}
}

func testEntropy() []byte {
	entropy := make([]byte, 32)
	for i := range entropy {
		entropy[i] = byte(i)
	}
	return entropy
}

func setTestEntropy(t *testing.T, s *EnclaveServer) string {
	t.Helper()
	response, err := s.SetEntropy(context.Background(), &pb.SetEntropyReq{
		Entropy: hex.EncodeToString(testEntropy()),
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_OK {
		t.Fatalf("set entropy error: %v", response.GetError())
	}
	return response.GetEntropyId()
}

func TestHealth(t *testing.T) {
	s := newTestServer()
	response, err := s.Health(context.Background(), &pb.HealthReq{Echo: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_OK {
		t.Fatalf("health error: %v", response.GetError())
	}
	if response.GetEcho() != "hello" {
		t.Fatalf("echo = %q", response.GetEcho())
	}
	if !reflect.DeepEqual(response.GetChains(), chains.Supported()) {
		t.Fatalf("chains = %v, want %v", response.GetChains(), chains.Supported())
	}
}

func TestSetEntropy(t *testing.T) {
	s := newTestServer()
	entropy := testEntropy()

	response, err := s.SetEntropy(context.Background(), &pb.SetEntropyReq{
		Entropy: "0x" + hex.EncodeToString(entropy),
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_OK {
		t.Fatalf("set entropy error: %v", response.GetError())
	}
	if response.GetEntropyId() != chains.EntropyID(entropy) {
		t.Fatalf("entropy id = %q, want %q", response.GetEntropyId(), chains.EntropyID(entropy))
	}

	invalid, err := s.SetEntropy(context.Background(), &pb.SetEntropyReq{
		Entropy: "0102",
	})
	if err != nil {
		t.Fatal(err)
	}
	if invalid.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_INVALID_PARAM {
		t.Fatalf("expected invalid param, got %v", invalid.GetError())
	}
}

func TestGenerateAddressAndSign(t *testing.T) {
	s := newTestServer()
	ctx := context.Background()
	entropyID := setTestEntropy(t, s)

	for chainIndex, chain := range chains.Supported() {
		chain := chain
		pathString := testPathForChain(chainIndex)

		t.Run(chain, func(t *testing.T) {
			generated, err := s.GenerateAddress(ctx, &pb.GenerateAddressReq{
				Chain:          chain,
				EntropyId:      entropyID,
				DerivationPath: []string{pathString},
			})
			if err != nil {
				t.Fatal(err)
			}
			if generated.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_OK {
				t.Fatalf("generate address error: %v", generated.GetError())
			}

			addresses := generated.GetAddresses()
			if len(addresses) != 1 {
				t.Fatalf("addresses = %d, want 1", len(addresses))
			}
			address := addresses[0]
			if address.GetChain() != chain {
				t.Fatalf("chain = %q, want %q", address.GetChain(), chain)
			}
			if address.GetAddress() == "" {
				t.Fatal("empty address")
			}
			if address.GetEntropyId() != entropyID {
				t.Fatalf("entropy id = %q, want %q", address.GetEntropyId(), entropyID)
			}
			if address.GetDerivationPath() != pathString {
				t.Fatalf("path = %q, want %q", address.GetDerivationPath(), pathString)
			}

			// The same entropy and path must return the same address.
			again, err := s.GenerateAddress(ctx, &pb.GenerateAddressReq{
				Chain:          chain,
				EntropyId:      entropyID,
				DerivationPath: []string{pathString},
			})
			if err != nil {
				t.Fatal(err)
			}
			if again.GetAddresses()[0].GetAddress() != address.GetAddress() ||
				again.GetAddresses()[0].GetPublicKey() != address.GetPublicKey() {
				t.Fatal("HD address generation is not deterministic")
			}

			message := []byte("enclave-in-web3")
			digest := sha256.Sum256(message)
			data := message
			if chains.RequiresDigest(chain) {
				data = digest[:]
			}

			signed, err := s.Sign(ctx, &pb.SignReq{
				Chain:          chain,
				EntropyId:      entropyID,
				DerivationPath: pathString,
				Data:           hex.EncodeToString(data),
			})
			if err != nil {
				t.Fatal(err)
			}
			if signed.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_OK {
				t.Fatalf("sign error: %v", signed.GetError())
			}
			if signed.GetSignature() == "" {
				t.Fatal("empty signature")
			}
		})
	}
}

func TestGenerateAddressResponseOmitsPrivateKey(t *testing.T) {
	s := newTestServer()
	entropyID := setTestEntropy(t, s)

	generated, err := s.GenerateAddress(context.Background(), &pb.GenerateAddressReq{
		Chain:          chains.Ethereum,
		EntropyId:      entropyID,
		DerivationPath: []string{testDerivationPath},
	})
	if err != nil {
		t.Fatal(err)
	}

	raw, err := protojson.MarshalOptions{
		EmitUnpopulated: true,
		UseProtoNames:   true,
	}.Marshal(generated)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "private_key") {
		t.Fatalf("generate response must not expose private keys: %s", raw)
	}
	if strings.Contains(string(raw), "key_id") {
		t.Fatalf("generate response must not expose key ids: %s", raw)
	}
	if !strings.Contains(string(raw), `"public_key"`) {
		t.Fatalf("generate response should still expose public keys: %s", raw)
	}
}

func TestLastHardenedPublicKey(t *testing.T) {
	s := newTestServer()
	entropyID := setTestEntropy(t, s)
	pathString := "m/44'/60'/0'/0/0"

	response, err := s.GetLastHardenedPublicKey(context.Background(), &pb.GetLastHardenedPublicKeyReq{
		Chain:          chains.Ethereum,
		EntropyId:      entropyID,
		DerivationPath: pathString,
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_OK {
		t.Fatalf("public key error: %v", response.GetError())
	}
	if response.GetHardenedPath() != "m/44'/60'/0'" {
		t.Fatalf("hardened path = %q", response.GetHardenedPath())
	}
	if response.GetRemainingPath() != "0/0" {
		t.Fatalf("remaining path = %q", response.GetRemainingPath())
	}
	if !strings.HasPrefix(response.GetXpub(), "xpub") {
		t.Fatalf("xpub = %q", response.GetXpub())
	}

	raw, err := protojson.MarshalOptions{
		EmitUnpopulated: true,
		UseProtoNames:   true,
	}.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "chain_code") {
		t.Fatalf("xpub response must not expose a separate chain_code: %s", raw)
	}
	if strings.Contains(string(raw), "public_key") {
		t.Fatalf("xpub response must not expose a separate public_key: %s", raw)
	}
}

func TestGenerateAddressUnknownEntropy(t *testing.T) {
	s := newTestServer()
	response, err := s.GenerateAddress(context.Background(), &pb.GenerateAddressReq{
		Chain:          chains.Ethereum,
		EntropyId:      "missing",
		DerivationPath: []string{testDerivationPath},
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_KEY_NOT_FOUND {
		t.Fatalf("expected key not found, got %v", response.GetError())
	}
}

func TestSignDerivedKeyMatchesGeneratedAddress(t *testing.T) {
	s := newTestServer()
	ctx := context.Background()
	entropyID := setTestEntropy(t, s)
	pathString := "m/44'/60'/0'/0/0"
	path, err := chains.ParseDerivationPath(pathString)
	if err != nil {
		t.Fatal(err)
	}

	generated, err := s.GenerateAddress(ctx, &pb.GenerateAddressReq{
		Chain:          chains.Ethereum,
		EntropyId:      entropyID,
		DerivationPath: []string{pathString},
	})
	if err != nil {
		t.Fatal(err)
	}

	seed, err := s.Keeper.GetSeed(entropyID)
	if err != nil {
		t.Fatal(err)
	}
	privateKey, err := chains.DeriveHDPrivateKey(chains.Ethereum, seed, path)
	if err != nil {
		t.Fatal(err)
	}
	keyPair, err := chains.KeyPairFromPrivateKey(chains.Ethereum, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(keyPair.Address, generated.GetAddresses()[0].GetAddress()) {
		t.Fatalf("derived address = %s, want %s", keyPair.Address, generated.GetAddresses()[0].GetAddress())
	}

	digest := sha256.Sum256([]byte("enclave-in-web3"))
	signed, err := s.Sign(ctx, &pb.SignReq{
		Chain:          chains.Ethereum,
		EntropyId:      entropyID,
		DerivationPath: pathString,
		Data:           hex.EncodeToString(digest[:]),
	})
	if err != nil {
		t.Fatal(err)
	}
	if signed.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_OK {
		t.Fatalf("sign error: %v", signed.GetError())
	}

	// Signing must use the same key that produced the address.
	expected, err := chains.Sign(chains.Ethereum, privateKey, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	if signed.GetSignature() != hex.EncodeToString(expected) {
		t.Fatal("on-demand signing did not use the derived key")
	}
}

func TestSignErrors(t *testing.T) {
	s := newTestServer()
	ctx := context.Background()
	entropyID := setTestEntropy(t, s)

	missingKey, err := s.Sign(ctx, &pb.SignReq{Chain: chains.Ethereum, Data: "00"})
	if err != nil {
		t.Fatal(err)
	}
	if missingKey.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_INVALID_PARAM {
		t.Fatalf("expected invalid param for missing key source, got %v", missingKey.GetError())
	}

	notFound, err := s.Sign(ctx, &pb.SignReq{
		Chain:          chains.Ethereum,
		EntropyId:      "missing",
		DerivationPath: testDerivationPath,
		Data:           hex.EncodeToString(make([]byte, 32)),
	})
	if err != nil {
		t.Fatal(err)
	}
	if notFound.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_KEY_NOT_FOUND {
		t.Fatalf("expected key not found, got %v", notFound.GetError())
	}

	badPath, err := s.Sign(ctx, &pb.SignReq{
		Chain:          chains.Ethereum,
		EntropyId:      entropyID,
		DerivationPath: "m/abc",
		Data:           hex.EncodeToString(make([]byte, 32)),
	})
	if err != nil {
		t.Fatal(err)
	}
	if badPath.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_INVALID_PARAM {
		t.Fatalf("expected invalid param for bad path, got %v", badPath.GetError())
	}

	badDigest, err := s.Sign(ctx, &pb.SignReq{
		Chain:          chains.Bitcoin,
		EntropyId:      entropyID,
		DerivationPath: testDerivationPath,
		Data:           "0102",
	})
	if err != nil {
		t.Fatal(err)
	}
	if badDigest.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_INVALID_PARAM {
		t.Fatalf("expected invalid param for short digest, got %v", badDigest.GetError())
	}
}

func TestSignReqRejectsCallerPrivateKey(t *testing.T) {
	raw := []byte(`{"chain":"ethereum","private_key":"0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20","data":"00"}`)
	if err := (protojson.UnmarshalOptions{}).Unmarshal(raw, &pb.SignReq{}); err == nil {
		t.Fatal("SignReq must not accept a caller supplied private_key")
	}

	// A gateway that silently drops unknown fields must still fail, because the
	// request carries no entropy to derive a key from.
	request := &pb.SignReq{}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(raw, request); err != nil {
		t.Fatal(err)
	}
	response, err := newTestServer().Sign(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if response.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_INVALID_PARAM {
		t.Fatalf("expected invalid param, got %v", response.GetError())
	}
}

func TestGenerateAddressBatch(t *testing.T) {
	s := newTestServer()
	ctx := context.Background()
	entropyID := setTestEntropy(t, s)

	paths := []string{"m/44'/60'/0'/0/0", "m/44'/60'/0'/0/1", "m/44'/60'/1'/0/0"}
	response, err := s.GenerateAddress(ctx, &pb.GenerateAddressReq{
		Chain:          chains.Ethereum,
		EntropyId:      entropyID,
		DerivationPath: paths,
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_OK {
		t.Fatalf("generate address error: %v", response.GetError())
	}

	addresses := response.GetAddresses()
	if len(addresses) != len(paths) {
		t.Fatalf("addresses = %d, want %d", len(addresses), len(paths))
	}

	seed, err := s.Keeper.GetSeed(entropyID)
	if err != nil {
		t.Fatal(err)
	}

	seen := make(map[string]struct{}, len(paths))
	for index, pathString := range paths {
		address := addresses[index]
		if address.GetDerivationPath() != pathString {
			t.Fatalf("address %d path = %q, want %q", index, address.GetDerivationPath(), pathString)
		}
		if address.GetEntropyId() != entropyID {
			t.Fatalf("address %d entropy id = %q", index, address.GetEntropyId())
		}
		if address.GetChain() != chains.Ethereum {
			t.Fatalf("address %d chain = %q", index, address.GetChain())
		}
		if address.GetAddress() == "" {
			t.Fatalf("address %d is empty", index)
		}
		if _, duplicate := seen[address.GetAddress()]; duplicate {
			t.Fatalf("address %d duplicates an earlier entry", index)
		}
		seen[address.GetAddress()] = struct{}{}

		path, err := chains.ParseDerivationPath(pathString)
		if err != nil {
			t.Fatal(err)
		}
		privateKey, err := chains.DeriveHDPrivateKey(chains.Ethereum, seed, path)
		if err != nil {
			t.Fatal(err)
		}
		direct, err := chains.KeyPairFromPrivateKey(chains.Ethereum, privateKey)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.EqualFold(address.GetAddress(), direct.Address) {
			t.Fatalf("address %d = %s, want %s", index, address.GetAddress(), direct.Address)
		}
	}
}

func TestGenerateAddressBatchErrors(t *testing.T) {
	s := newTestServer()
	ctx := context.Background()
	entropyID := setTestEntropy(t, s)

	empty, err := s.GenerateAddress(ctx, &pb.GenerateAddressReq{
		Chain:     chains.Ethereum,
		EntropyId: entropyID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if empty.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_INVALID_PARAM {
		t.Fatalf("empty paths: expected invalid param, got %v", empty.GetError())
	}
	if len(empty.GetAddresses()) != 0 {
		t.Fatalf("empty paths returned %d addresses", len(empty.GetAddresses()))
	}

	mixed, err := s.GenerateAddress(ctx, &pb.GenerateAddressReq{
		Chain:          chains.Ethereum,
		EntropyId:      entropyID,
		DerivationPath: []string{"m/44'/60'/0'/0/0", "m/abc"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if mixed.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_INVALID_PARAM {
		t.Fatalf("invalid path: expected invalid param, got %v", mixed.GetError())
	}
	if len(mixed.GetAddresses()) != 0 {
		t.Fatalf("invalid path returned a partial batch: %d addresses", len(mixed.GetAddresses()))
	}
}
