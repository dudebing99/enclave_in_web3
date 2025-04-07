package dtos

type TestKeeperReq struct {
	Echo string `json:"echo"`
}

type TestKeeperRsp struct {
	Echo string `json:"echo"`
	Time string `json:"time"`
}
