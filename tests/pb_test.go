package tests

import (
	"testing"
	"time"

	"enclave_in_web3/chains"
	pb "enclave_in_web3/proto"
	"enclave_in_web3/utils"
)

func TestPb(t *testing.T) {
	rsp := &pb.HealthRsp{
		Error: &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_OK,
			Msg:  "ok",
		},
		Echo:   "hello",
		Time:   time.Now().Format("2006-01-02 15:04:05"),
		Chains: chains.Supported(),
	}

	jsonStr := utils.Marshal(rsp)

	t.Log(jsonStr)

	rsp2 := &pb.HealthRsp{}
	utils.Unmarshal([]byte(jsonStr), rsp2)

	t.Log(rsp2.String())
}
