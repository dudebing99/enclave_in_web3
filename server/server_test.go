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
	"enclave_in_web3/key_manage"
	pb "enclave_in_web3/proto"

	"google.golang.org/protobuf/encoding/protojson"
)

const testDerivationPath = "m/44'/60'/0'/0'"

func testPathForChain(index int) string {
	return fmt.Sprintf("m/44'/60'/0'/0'/%d'", index)
}

func newTestServer() *EnclaveServer {
	return &EnclaveServer{Keeper: key_manage.NewKeeper()}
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
		path, err := chains.ParseDerivationPath(pathString)
		if err != nil {
			t.Fatal(err)
		}
		expectedKeyID := chains.HDKeyID(entropyID, path)

		t.Run(chain, func(t *testing.T) {
			generated, err := s.GenerateAddress(ctx, &pb.GenerateAddressReq{
				Chain:          chain,
				EntropyId:      entropyID,
				DerivationPath: pathString,
			})
			if err != nil {
				t.Fatal(err)
			}
			if generated.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_OK {
				t.Fatalf("generate address error: %v", generated.GetError())
			}

			address := generated.GetAddress()
			if address == nil {
				t.Fatal("empty address response")
			}
			if address.GetChain() != chain {
				t.Fatalf("chain = %q, want %q", address.GetChain(), chain)
			}
			if address.GetAddress() == "" {
				t.Fatal("empty address")
			}
			if address.GetKeyId() != expectedKeyID {
				t.Fatalf("key id = %q, want %q", address.GetKeyId(), expectedKeyID)
			}
			if address.GetEntropyId() != entropyID {
				t.Fatalf("entropy id = %q, want %q", address.GetEntropyId(), entropyID)
			}
			if address.GetDerivationPath() != pathString {
				t.Fatalf("path = %q, want %q", address.GetDerivationPath(), pathString)
			}

			// The same entropy and path must return the same key and address.
			again, err := s.GenerateAddress(ctx, &pb.GenerateAddressReq{
				Chain:          chain,
				EntropyId:      entropyID,
				DerivationPath: pathString,
			})
			if err != nil {
				t.Fatal(err)
			}
			if again.GetAddress().GetKeyId() != address.GetKeyId() || again.GetAddress().GetAddress() != address.GetAddress() {
				t.Fatal("HD address generation is not deterministic")
			}

			message := []byte("enclave-in-web3")
			digest := sha256.Sum256(message)
			data := message
			if chains.RequiresDigest(chain) {
				data = digest[:]
			}

			signed, err := s.Sign(ctx, &pb.SignReq{
				KeyId: address.GetKeyId(),
				Data:  hex.EncodeToString(data),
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
		DerivationPath: testDerivationPath,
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
	if len(response.GetPublicKey()) != 66 {
		t.Fatalf("public key length = %d", len(response.GetPublicKey()))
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
}

func TestGenerateAddressUnknownEntropy(t *testing.T) {
	s := newTestServer()
	response, err := s.GenerateAddress(context.Background(), &pb.GenerateAddressReq{
		Chain:          chains.Ethereum,
		EntropyId:      "missing",
		DerivationPath: testDerivationPath,
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_KEY_NOT_FOUND {
		t.Fatalf("expected key not found, got %v", response.GetError())
	}
}

func TestSignWithPrivateKey(t *testing.T) {
	s := newTestServer()
	ctx := context.Background()

	keyPair, err := chains.Generate(chains.Solana)
	if err != nil {
		t.Fatal(err)
	}

	signed, err := s.Sign(ctx, &pb.SignReq{
		Chain:      chains.Solana,
		PrivateKey: keyPair.PrivateKeyHex(),
		Data:       hex.EncodeToString([]byte("hello")),
	})
	if err != nil {
		t.Fatal(err)
	}
	if signed.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_OK {
		t.Fatalf("sign error: %v", signed.GetError())
	}
	if s.Keeper.Count() != 0 {
		t.Fatalf("private-key signing should not store the key, keeper count = %d", s.Keeper.Count())
	}
}

func TestSignErrors(t *testing.T) {
	s := newTestServer()
	ctx := context.Background()
	entropyID := setTestEntropy(t, s)

	notFound, err := s.Sign(ctx, &pb.SignReq{KeyId: "missing", Data: "00"})
	if err != nil {
		t.Fatal(err)
	}
	if notFound.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_KEY_NOT_FOUND {
		t.Fatalf("expected key not found, got %v", notFound.GetError())
	}

	generated, err := s.GenerateAddress(ctx, &pb.GenerateAddressReq{
		Chain:          chains.Bitcoin,
		EntropyId:      entropyID,
		DerivationPath: testDerivationPath,
	})
	if err != nil {
		t.Fatal(err)
	}
	address := generated.GetAddress()

	mismatch, err := s.Sign(ctx, &pb.SignReq{
		KeyId: address.GetKeyId(),
		Chain: chains.Ethereum,
		Data:  hex.EncodeToString(make([]byte, 32)),
	})
	if err != nil {
		t.Fatal(err)
	}
	if mismatch.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_INVALID_PARAM {
		t.Fatalf("expected invalid param for chain mismatch, got %v", mismatch.GetError())
	}

	badDigest, err := s.Sign(ctx, &pb.SignReq{KeyId: address.GetKeyId(), Data: "0102"})
	if err != nil {
		t.Fatal(err)
	}
	if badDigest.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_INVALID_PARAM {
		t.Fatalf("expected invalid param for short digest, got %v", badDigest.GetError())
	}
}
