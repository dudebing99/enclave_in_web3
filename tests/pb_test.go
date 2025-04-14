package tests

import (
	pb "enclave_in_web3/proto"
	"enclave_in_web3/utils"
	"testing"
	"time"
)

func TestPb(t *testing.T) {
	rsp := &pb.TestKeeperRsp{
		Error: &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_OK,
			Msg:  "ok",
		},
		Echo: "hello",
		Time: time.Now().Format("2006-01-02 15:04:05"),
	}

	jsonStr, err := utils.Marshal(rsp)
	if err != nil {
		t.Fatal(err)
	}

	t.Log(jsonStr)

	rsp2 := &pb.TestKeeperRsp{}
	err = utils.Unmarshal(jsonStr, rsp2)
	if err != nil {
		t.Fatal(err)
	}

	t.Log(rsp2.String())
}
