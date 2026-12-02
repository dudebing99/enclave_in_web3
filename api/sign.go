package api

import (
	"context"

	"enclave_in_web3/chains"
	pb "enclave_in_web3/proto"

	"github.com/gin-gonic/gin"
)

// SignController exposes offline signing.
type SignController struct {
	Router *gin.RouterGroup
}

// Setup registers the sign route.
func (controller *SignController) Setup() {
	handle := controller.Router.Group("sign")
	{
		// The keeper stores no private keys: chain + entropy_id +
		// derivation_path make it derive the key for this request.

		handle.POST("", controller.sign)
	}
}

func (controller *SignController) sign(c *gin.Context) {
	response := &pb.SignRsp{}
	request := &pb.SignReq{}

	if err := bindRequest(c, request); err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "invalid request: "+err.Error())
		return
	}

	if _, err := chains.Normalize(request.GetChain()); err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())
		return
	}

	if request.GetEntropyId() == "" || request.GetDerivationPath() == "" {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM,
			"entropy_id and derivation_path are required")
		return
	}
	if _, err := chains.ParseDerivationPath(request.GetDerivationPath()); err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())
		return
	}

	if request.GetData() == "" {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "data is required")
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
	grpcResponse, err := client.Sign(ctx, request)
	if err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_CALL_GRPC_ERROR, err.Error())
		return
	}

	respond(c, grpcResponse)
}
