package server

import (
	"context"
	"encoding/hex"
	"errors"
	"log"
	"strings"
	"time"

	"enclave_in_web3/chains"
	"enclave_in_web3/key_manage"
	pb "enclave_in_web3/proto"
)

// EnclaveServer implements the keeper gRPC service.
type EnclaveServer struct {
	pb.UnimplementedEnclaveServiceServer
	Keeper *key_manage.Keeper
}

func (s *EnclaveServer) Health(ctx context.Context, req *pb.HealthReq) (*pb.HealthRsp, error) {
	return &pb.HealthRsp{
		Error:  okError(),
		Echo:   req.GetEcho(),
		Time:   time.Now().Format("2006-01-02 15:04:05"),
		Chains: chains.Supported(),
	}, nil
}

func (s *EnclaveServer) SetEntropy(ctx context.Context, req *pb.SetEntropyReq) (*pb.SetEntropyRsp, error) {
	entropy, err := decodeHex(req.GetEntropy())
	if err != nil {
		return &pb.SetEntropyRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "invalid entropy: "+err.Error())}, nil
	}
	if len(entropy) != 32 {
		return &pb.SetEntropyRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "entropy must be exactly 32 bytes")}, nil
	}

	entropyID, err := s.Keeper.SetEntropy(entropy)
	if err != nil {
		return &pb.SetEntropyRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
	}
	return &pb.SetEntropyRsp{
		Error:     okError(),
		EntropyId: entropyID,
	}, nil
}

func (s *EnclaveServer) GenerateAddress(ctx context.Context, req *pb.GenerateAddressReq) (*pb.GenerateAddressRsp, error) {
	chainName, err := chains.Normalize(req.GetChain())
	if err != nil {
		return &pb.GenerateAddressRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
	}
	if len(req.GetDerivationPath()) == 0 {
		return &pb.GenerateAddressRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "derivation_path is required")}, nil
	}

	// Parse every path before deriving so a single bad entry fails the whole
	// batch without returning a partial result.
	paths := make([]chains.DerivationPath, 0, len(req.GetDerivationPath()))
	for _, raw := range req.GetDerivationPath() {
		path, err := chains.ParseDerivationPath(raw)
		if err != nil {
			return &pb.GenerateAddressRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
		}
		paths = append(paths, path)
	}

	keys, err := s.Keeper.DeriveKeys(chainName, req.GetEntropyId(), paths)
	if err != nil {
		if errors.Is(err, key_manage.ErrEntropyNotFound) {
			return &pb.GenerateAddressRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_KEY_NOT_FOUND, err.Error())}, nil
		}
		log.Println("generate address error: ", err)
		return &pb.GenerateAddressRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
	}
	defer clearKeyPairs(keys)

	entropyID := strings.ToLower(strings.TrimSpace(req.GetEntropyId()))
	addresses := make([]*pb.Address, 0, len(keys))
	for index, key := range keys {
		addresses = append(addresses, &pb.Address{
			Chain:          key.Chain,
			Address:        key.Address,
			PublicKey:      key.PublicKeyHex(),
			EntropyId:      entropyID,
			DerivationPath: paths[index].String(),
		})
	}

	return &pb.GenerateAddressRsp{
		Error:     okError(),
		Addresses: addresses,
	}, nil
}

// clearKeyPairs wipes private key material that has already been used.
func clearKeyPairs(keys []*chains.KeyPair) {
	for _, key := range keys {
		if key != nil {
			clear(key.PrivateKey)
		}
	}
}

func (s *EnclaveServer) GetLastHardenedPublicKey(ctx context.Context, req *pb.GetLastHardenedPublicKeyReq) (*pb.GetLastHardenedPublicKeyRsp, error) {
	if _, err := chains.Normalize(req.GetChain()); err != nil {
		return &pb.GetLastHardenedPublicKeyRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
	}
	path, err := chains.ParseDerivationPath(req.GetDerivationPath())
	if err != nil {
		return &pb.GetLastHardenedPublicKeyRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
	}

	result, err := s.Keeper.LastHardenedPublicKey(req.GetChain(), req.GetEntropyId(), path)
	if err != nil {
		if errors.Is(err, key_manage.ErrEntropyNotFound) {
			return &pb.GetLastHardenedPublicKeyRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_KEY_NOT_FOUND, err.Error())}, nil
		}
		return &pb.GetLastHardenedPublicKeyRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
	}

	return &pb.GetLastHardenedPublicKeyRsp{
		Error:          okError(),
		Chain:          result.Chain,
		EntropyId:      strings.ToLower(strings.TrimSpace(req.GetEntropyId())),
		DerivationPath: path.String(),
		HardenedPath:   result.HardenedPath,
		RemainingPath:  result.RemainingPath,
		PublicKey:      hex.EncodeToString(result.PublicKey),
		Xpub:           result.XPub,
	}, nil
}

func (s *EnclaveServer) Sign(ctx context.Context, req *pb.SignReq) (*pb.SignRsp, error) {
	chainName, err := chains.Normalize(req.GetChain())
	if err != nil {
		return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
	}

	// The keeper stores no private keys and accepts none from callers: the
	// signing key is always derived from entropy for this request.
	if req.GetEntropyId() == "" || req.GetDerivationPath() == "" {
		return &pb.SignRsp{
			Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM,
				"entropy_id and derivation_path are required"),
		}, nil
	}
	path, err := chains.ParseDerivationPath(req.GetDerivationPath())
	if err != nil {
		return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
	}

	data := req.GetData()
	if data == "" {
		return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "data is required")}, nil
	}

	payload, err := decodeHex(data)
	if err != nil {
		return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "invalid data: "+err.Error())}, nil
	}

	signature, err := s.Keeper.Sign(chainName, req.GetEntropyId(), path, payload)
	if err != nil {
		if errors.Is(err, key_manage.ErrEntropyNotFound) {
			return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_KEY_NOT_FOUND, err.Error())}, nil
		}
		log.Println("sign error: ", err)
		return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
	}

	return &pb.SignRsp{
		Error:     okError(),
		Signature: hex.EncodeToString(signature),
	}, nil
}

func okError() *pb.Error {
	return &pb.Error{Code: pb.ErrorCode_ERROR_CODE_OK, Msg: "ok"}
}

func errorOf(code pb.ErrorCode, msg string) *pb.Error {
	return &pb.Error{Code: code, Msg: msg}
}

func decodeHex(value string) ([]byte, error) {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "0x")
	value = strings.TrimPrefix(value, "0X")
	return hex.DecodeString(value)
}
