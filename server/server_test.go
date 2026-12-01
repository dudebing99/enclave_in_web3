package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"

	"enclave_in_web3/chains"
	"enclave_in_web3/key_manage"
	pb "enclave_in_web3/proto"
)

func newTestServer() *EnclaveServer {
	return &EnclaveServer{Keeper: key_manage.NewKeeper()}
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

func TestGenerateAddressAndSign(t *testing.T) {
	s := newTestServer()
	ctx := context.Background()

	for _, chain := range chains.Supported() {
		chain := chain
		t.Run(chain, func(t *testing.T) {
			generated, err := s.GenerateAddress(ctx, &pb.GenerateAddressReq{
				Chain:          chain,
				Number:         1,
				ShowPrivateKey: false,
			})
			if err != nil {
				t.Fatal(err)
			}
			if generated.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_OK {
				t.Fatalf("generate address error: %v", generated.GetError())
			}
			if len(generated.GetAddresses()) != 1 {
				t.Fatalf("got %d addresses", len(generated.GetAddresses()))
			}

			address := generated.GetAddresses()[0]
			if address.GetChain() != chain {
				t.Fatalf("chain = %q, want %q", address.GetChain(), chain)
			}
			if address.GetAddress() == "" {
				t.Fatal("empty address")
			}
			if address.GetPrivateKey() != "" {
				t.Fatal("private key must not be returned unless requested")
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
			if signed.GetChain() != chain {
				t.Fatalf("response chain = %q, want %q", signed.GetChain(), chain)
			}
			if signed.GetAddress() != address.GetAddress() {
				t.Fatalf("response address = %q, want %q", signed.GetAddress(), address.GetAddress())
			}
		})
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
	if signed.GetAddress() != keyPair.Address {
		t.Fatalf("sign address = %q, want %q", signed.GetAddress(), keyPair.Address)
	}
	if s.Keeper.Count() != 0 {
		t.Fatalf("private-key signing should not store the key, keeper count = %d", s.Keeper.Count())
	}
}

func TestSignErrors(t *testing.T) {
	s := newTestServer()
	ctx := context.Background()

	notFound, err := s.Sign(ctx, &pb.SignReq{KeyId: "missing", Data: "00"})
	if err != nil {
		t.Fatal(err)
	}
	if notFound.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_KEY_NOT_FOUND {
		t.Fatalf("expected key not found, got %v", notFound.GetError())
	}

	generated, err := s.GenerateAddress(ctx, &pb.GenerateAddressReq{Chain: chains.Bitcoin})
	if err != nil {
		t.Fatal(err)
	}
	address := generated.GetAddresses()[0]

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
