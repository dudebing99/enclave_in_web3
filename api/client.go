package api

import (
	"context"
	"net/http"
	"time"

	"enclave_in_web3/transport"
	"enclave_in_web3/utils"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	pb "enclave_in_web3/proto"
)

const keeperDialTimeout = 10 * time.Second

// dialKeeper opens a gRPC connection to the keeper using the configured
// transport (TCP on macOS, vsock inside the enclave, or ENCLAVE_TRANSPORT).
func dialKeeper() (*grpc.ClientConn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), keeperDialTimeout)
	defer cancel()
	return transport.DialGRPC(ctx)
}

// bindRequest decodes a protojson request body.
func bindRequest(c *gin.Context, request proto.Message) error {
	raw, err := c.GetRawData()
	if err != nil {
		return err
	}
	return protojson.UnmarshalOptions{DiscardUnknown: true}.Unmarshal(raw, request)
}

func respond(c *gin.Context, response proto.Message) {
	jsonBytes, err := protojson.MarshalOptions{
		Multiline:       false, // 多行输出（更漂亮）
		Indent:          "",    // 缩进格式
		EmitUnpopulated: true,  // 输出未赋值字段（默认值）
		UseProtoNames:   true,  // 使用 proto 原字段名（驼峰）
		UseEnumNumbers:  true,  // 是否将枚举显示为数字（false 显示名字）
	}.Marshal(response)

	utils.CheckError(err)

	c.String(http.StatusOK, string(jsonBytes))
}

// setResponseError assigns the Error field of the concrete response messages.
func setResponseError(response proto.Message, code pb.ErrorCode, message string) {
	err := &pb.Error{Code: code, Msg: message}
	switch rsp := response.(type) {
	case *pb.SetEntropyRsp:
		rsp.Error = err
	case *pb.GenerateAddressRsp:
		rsp.Error = err
	case *pb.GetLastHardenedPublicKeyRsp:
		rsp.Error = err
	case *pb.SignRsp:
		rsp.Error = err
	case *pb.HealthRsp:
		rsp.Error = err
	}
}

func respondError(c *gin.Context, response proto.Message, code pb.ErrorCode, message string) {
	setResponseError(response, code, message)
	respond(c, response)
}
