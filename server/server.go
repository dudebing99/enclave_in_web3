package server

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"strings"
	"time"

	"enclave_in_web3/chains"
	"enclave_in_web3/key_manage"
	pb "enclave_in_web3/proto"
	"enclave_in_web3/utils"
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

func (s *EnclaveServer) GenerateAddress(ctx context.Context, req *pb.GenerateAddressReq) (*pb.GenerateAddressRsp, error) {
	chain, err := chains.Normalize(req.GetChain())
	if err != nil {
		return &pb.GenerateAddressRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
	}

	number := req.GetNumber()
	if number == 0 {
		number = 1
	} else if number > utils.MaxNumberInNewAddress {
		number = utils.MaxNumberInNewAddress
	}

	addresses := make([]*pb.Address, 0, number)
	for i := uint32(0); i < number; i++ {
		key, err := s.Keeper.Generate(chain)
		if err != nil {
			log.Println("generate address error: ", err)
			return &pb.GenerateAddressRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR, err.Error())}, nil
		}

		privateKey := ""
		if req.GetShowPrivateKey() {
			privateKey = key.PrivateKey
		}

		addresses = append(addresses, &pb.Address{
			KeyId:      key.KeyId,
			Chain:      key.Chain,
			Address:    key.Address,
			PublicKey:  key.PublicKey,
			PrivateKey: privateKey,
		})
	}

	return &pb.GenerateAddressRsp{
		Error:     okError(),
		Addresses: addresses,
	}, nil
}

func (s *EnclaveServer) Sign(ctx context.Context, req *pb.SignReq) (*pb.SignRsp, error) {
	var (
		chainName  string
		privateKey []byte
		address    string
	)

	if req.GetPrivateKey() != "" {
		// Private-key signing: the caller supplies the raw private key.
		canonical, err := chains.Normalize(req.GetChain())
		if err != nil {
			return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
		}
		chainName = canonical

		privateKey, err = decodeHex(req.GetPrivateKey())
		if err != nil {
			return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "invalid private key: "+err.Error())}, nil
		}
		address, err = chains.AddressFromPrivateKey(chainName, privateKey)
		if err != nil {
			return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
		}
	} else {
		// Stored key signing: key id is required.
		if req.GetKeyId() == "" {
			return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "key_id or private_key is required")}, nil
		}

		key, err := s.Keeper.Get(req.GetKeyId())
		if err != nil {
			return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_KEY_NOT_FOUND, err.Error())}, nil
		}
		chainName = key.Chain

		if req.GetChain() != "" {
			canonical, err := chains.Normalize(req.GetChain())
			if err != nil {
				return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
			}
			if canonical != key.Chain {
				return &pb.SignRsp{
					Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM,
						fmt.Sprintf("key_id %s belongs to chain %s, not %s", key.KeyId, key.Chain, canonical)),
				}, nil
			}
		}

		privateKey, err = decodeHex(key.PrivateKey)
		if err != nil {
			return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR, "invalid stored private key")}, nil
		}
		address = key.Address
	}

	data := req.GetData()
	if data == "" {
		return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "data is required")}, nil
	}

	payload, err := decodeHex(data)
	if err != nil {
		return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "invalid data: "+err.Error())}, nil
	}

	signature, err := chains.Sign(chainName, privateKey, payload)
	if err != nil {
		log.Println("sign error: ", err)
		return &pb.SignRsp{Error: errorOf(pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())}, nil
	}

	return &pb.SignRsp{
		Error:     okError(),
		Signature: hex.EncodeToString(signature),
		Chain:     chainName,
		Address:   address,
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
