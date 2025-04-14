package server

import (
	"context"
	"enclave_in_web3/key_manage"
	pb "enclave_in_web3/proto"
	"encoding/hex"
	"fmt"
	"log"
	"strings"
	"time"
)

type EnclaveServer struct {
	pb.UnimplementedEnclaveServiceServer
	Keeper *key_manage.Keeper
}

func (s *EnclaveServer) Test(ctx context.Context, req *pb.TestKeeperReq) (*pb.TestKeeperRsp, error) {
	echo := req.Echo

	return &pb.TestKeeperRsp{
		Error: &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_OK,
			Msg:  "ok",
		},
		Echo: echo,
		Time: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *EnclaveServer) SetEncryptionSeed(ctx context.Context, req *pb.SetEncryptionSeedReq) (*pb.SetEncryptionSeedRsp, error) {
	seed := req.EncryptionSeed

	err := s.Keeper.SetEncryptionSeed(seed)
	if err != nil {
		log.Println("set encryption seed error: ", err)

		return &pb.SetEncryptionSeedRsp{
			Error: &pb.Error{
				Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
				Msg:  fmt.Sprint("set encryption seed error: ", err),
			},
		}, nil
	}

	return &pb.SetEncryptionSeedRsp{
		Error: &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_OK,
			Msg:  "ok",
		},
	}, nil
}

func (s *EnclaveServer) GenerateKey(ctx context.Context, req *pb.GenerateKeyReq) (*pb.GenerateKeyRsp, error) {
	showPrivateKey := req.ShowPrivateKey
	keyId := req.KeyId

	enclaveManagedKey, err := s.Keeper.GenerateKey()
	if err != nil {
		log.Println("generate key error: ", err)

		return &pb.GenerateKeyRsp{
			Error: &pb.Error{
				Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
				Msg:  fmt.Sprint("generate key error: ", err),
			},
		}, nil
	}

	if len(keyId) != 0 {
		enclaveManagedKey.KeyId = keyId
	}

	// 添加私钥
	err = s.Keeper.AddKey(enclaveManagedKey, false)
	if err != nil {
		log.Println("add key error: ", err)

		return &pb.GenerateKeyRsp{
			Error: &pb.Error{
				Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
				Msg:  fmt.Sprint("add key error: ", err),
			},
		}, nil
	}

	privateKey := ""
	if showPrivateKey {
		privateKey = enclaveManagedKey.PrivateKey
	}

	return &pb.GenerateKeyRsp{
		Error: &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_OK,
			Msg:  "ok",
		},
		KeyId:      enclaveManagedKey.KeyId,
		Address:    enclaveManagedKey.Address,
		PrivateKey: privateKey,
	}, nil
}

func (s *EnclaveServer) AddKey(ctx context.Context, req *pb.AddKeyReq) (*pb.AddKeyRsp, error) {
	keyId := req.KeyId
	address := req.Address
	privateKey := req.PrivateKey

	err := key_manage.Validate(privateKey, address)
	if err != nil {
		log.Println("validate error: ", err)

		return &pb.AddKeyRsp{
			Error: &pb.Error{
				Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
				Msg:  fmt.Sprint("validate error: ", err),
			},
		}, nil
	}

	// 添加私钥
	enclaveManagedKey := key_manage.EnclaveManagedKey{
		KeyId:      keyId,
		Address:    address,
		PrivateKey: privateKey,
	}
	err = s.Keeper.AddKey(enclaveManagedKey, false)
	if err != nil {
		log.Println("add key error: ", err)

		return &pb.AddKeyRsp{
			Error: &pb.Error{
				Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
				Msg:  fmt.Sprint("add key error: ", err),
			},
		}, nil
	}

	return &pb.AddKeyRsp{
		Error: &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_OK,
			Msg:  "ok",
		},
	}, nil
}

func (s *EnclaveServer) GenerateAddress(ctx context.Context, req *pb.GenerateAddressReq) (*pb.GenerateAddressRsp, error) {
	number := req.Number
	isEphemeral := req.IsEphemeral
	isHdWallet := req.IsHdWallet
	addresses := make([]*pb.Address, 0)

	for i := 0; i < int(number); i++ {
		enclaveManagedKey, err := s.Keeper.GenerateAddress(isHdWallet)
		if err != nil {
			log.Println("generate address error: ", err)

			return &pb.GenerateAddressRsp{
				Error: &pb.Error{
					Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
					Msg:  fmt.Sprint("generate address error: ", err),
				},
			}, nil
		}

		// 非瞬时情形下，在 Keeper 中添加私钥
		if !isEphemeral {
			err := s.Keeper.AddKey(enclaveManagedKey, false)
			if err != nil {
				log.Println("add key error: ", err)

				return &pb.GenerateAddressRsp{
					Error: &pb.Error{
						Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
						Msg:  fmt.Sprint("add key error: ", err),
					},
				}, nil
			}
		}

		encryptedKey, err := s.Keeper.EncryptPrivateKey(enclaveManagedKey.PrivateKey)
		if err != nil {
			log.Println("encrypt key error: ", err)

			return &pb.GenerateAddressRsp{
				Error: &pb.Error{
					Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
					Msg:  fmt.Sprint("encrypt key error: ", err),
				},
			}, nil
		}

		addresses = append(addresses, &pb.Address{
			KeyId:         enclaveManagedKey.KeyId,
			Address:       enclaveManagedKey.Address,
			PrivateKey:    encryptedKey,
			HdWalletIndex: enclaveManagedKey.HdWalletIndex,
		})
	}

	return &pb.GenerateAddressRsp{
		Error: &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_OK,
			Msg:  "ok",
		},
		Addresses: addresses,
	}, nil
}

func (s *EnclaveServer) AddAddress(ctx context.Context, req *pb.AddAddressReq) (*pb.AddAddressRsp, error) {
	keyId := req.KeyId
	address := req.Address
	encodedEncryptedPrivateKey := req.PrivateKey // 加密后的私钥
	hdWalletIndex := req.HdWalletIndex

	// 需要先解密
	privateKey, err := s.Keeper.DecryptPrivateKey(encodedEncryptedPrivateKey)
	if err != nil {
		log.Println("decrypt private key error: ", err)

		return &pb.AddAddressRsp{
			Error: &pb.Error{
				Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
				Msg:  fmt.Sprint("decrypt private key error: ", err),
			},
		}, nil
	}

	err = key_manage.Validate(privateKey, address)
	if err != nil {
		log.Println("validate error: ", err)

		return &pb.AddAddressRsp{
			Error: &pb.Error{
				Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
				Msg:  fmt.Sprint("validate error: ", err),
			},
		}, nil
	}

	// 添加私钥
	enclaveManagedKey := key_manage.EnclaveManagedKey{
		KeyId:         keyId,
		Address:       address,
		PrivateKey:    privateKey,
		HdWalletIndex: hdWalletIndex,
	}
	err = s.Keeper.AddKey(enclaveManagedKey, true)
	if err != nil {
		log.Println("add key error: ", err)

		return &pb.AddAddressRsp{
			Error: &pb.Error{
				Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
				Msg:  fmt.Sprint("add key error: ", err),
			},
		}, nil
	}

	return &pb.AddAddressRsp{
		Error: &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_OK,
			Msg:  "ok",
		},
	}, nil
}

func (s *EnclaveServer) Sign(ctx context.Context, req *pb.SignReq) (*pb.SignRsp, error) {
	keyId := req.KeyId
	hdWalletIndex := req.HdWalletIndex
	encodedEncryptedPrivateKey := req.PrivateKey // 加密后的私钥
	hash := req.Hash

	privateKey := ""
	var err error
	/*
		① 提供了加密的私钥，用私钥
		② 未提供加密的私钥
			a) 提供了 KeyId，查找 KeyId 对应的私钥
			b) 未提供 KeyId，根据 HdWalletIndex 去生成私钥
	*/
	if len(encodedEncryptedPrivateKey) != 0 {
		privateKey, err = s.Keeper.DecryptPrivateKey(encodedEncryptedPrivateKey)
		if err != nil {
			log.Println("decrypt private key error: ", err)

			return &pb.SignRsp{
				Error: &pb.Error{
					Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
					Msg:  fmt.Sprint("decrypt private key error: ", err),
				},
			}, nil
		}
	} else {
		if len(keyId) != 0 {
			privateKey, err = s.Keeper.Get(keyId)
			if err != nil {
				log.Println("get key error: ", err)

				return &pb.SignRsp{
					Error: &pb.Error{
						Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
						Msg:  err.Error(),
					},
				}, nil
			}
		} else {
			enclaveManagedKey, err := s.Keeper.GenerateHdWalletAddressWithIndex(hdWalletIndex)
			if err != nil {
				log.Println("generate address error: ", err)

				return &pb.SignRsp{
					Error: &pb.Error{
						Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
						Msg:  fmt.Sprint("generate address: ", err),
					},
				}, nil
			}

			privateKey = enclaveManagedKey.PrivateKey
		}
	}

	hash = strings.TrimPrefix(hash, "0x")
	decodedHash, err := hex.DecodeString(hash)
	if err != nil {
		log.Println("decode message error: ", err)

		return &pb.SignRsp{
			Error: &pb.Error{
				Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
				Msg:  fmt.Sprint("decode message error: ", err),
			},
		}, nil
	}
	signature, err := key_manage.Sign(privateKey, decodedHash)
	if err != nil {
		log.Println("sign message error: ", err)

		return &pb.SignRsp{
			Error: &pb.Error{
				Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
				Msg:  fmt.Sprint("sign message error: ", err),
			},
		}, nil
	}

	return &pb.SignRsp{
		Error: &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_OK,
			Msg:  "ok",
		},
		Signature: signature,
	}, nil
}
