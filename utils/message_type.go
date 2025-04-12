package utils

type MessageType uint32

const (
	UnknownMessageType MessageType = iota
	TestKeeperReq
	TestKeeperRsp
	GenerateKeyReq
	GenerateKeyRsp
	SignReq
	SignRsp
	AddKeyReq
	AddKeyRsp
	SetEncryptionSeedReq
	SetEncryptionSeedRsp
	GenerateAddressReq
	GenerateAddressRsp
	AddAddressReq
	AddAddressRsp

	InternalErrorType MessageType = 10000
)
