package api

import (
	"context"

	pb "enclave_in_web3/proto"

	"github.com/gin-gonic/gin"
)

// EntropyController exposes HD entropy registration.
type EntropyController struct {
	Router *gin.RouterGroup
}

// Setup registers the entropy routes.
func (controller *EntropyController) Setup() {
	handle := controller.Router.Group("entropy")
	{
		handle.POST("set", controller.setEntropy)
	}
}

func (controller *EntropyController) setEntropy(c *gin.Context) {
	response := &pb.SetEntropyRsp{}
	request := &pb.SetEntropyReq{}

	if err := bindRequest(c, request); err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "invalid request: "+err.Error())
		return
	}

	conn, err := dialKeeper()
	if err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR, "connect keeper: "+err.Error())
		return
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), keeperDialTimeout)
	defer cancel()

	client := pb.NewEnclaveServiceClient(conn)
	grpcResponse, err := client.SetEntropy(ctx, request)
	if err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_CALL_GRPC_ERROR, err.Error())
		return
	}

	respond(c, grpcResponse)
}
