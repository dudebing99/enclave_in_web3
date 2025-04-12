package dtos

type SignReq struct {
	KeyId         string `json:"key_id"`
	HdWalletIndex uint32 `json:"hd_wallet_index"`
	PrivateKey    string `json:"private_key"`
	Hash          string `json:"hash"`
}

type SignRsp struct {
	Signature string `json:"signature"`
}
