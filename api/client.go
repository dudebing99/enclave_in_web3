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
	c.String(http.StatusOK, utils.Marshal(response))
}

// setResponseError assigns the Error field of the concrete response messages.
func setResponseError(response proto.Message, code pb.ErrorCode, message string) {
	err := &pb.Error{Code: code, Msg: message}
	switch rsp := response.(type) {
	case *pb.GenerateAddressRsp:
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
