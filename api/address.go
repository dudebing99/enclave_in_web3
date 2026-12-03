package api

import (
	"context"

	"enclave_in_web3/chains"
	pb "enclave_in_web3/proto"

	"github.com/gin-gonic/gin"
)

// AddressController exposes HD address generation.
type AddressController struct {
	Router *gin.RouterGroup
}

// Setup registers the address routes.
func (controller *AddressController) Setup() {
	handle := controller.Router.Group("address")
	{
		handle.POST("generate", controller.generateAddress)
	}
}

func (controller *AddressController) generateAddress(c *gin.Context) {
	response := &pb.GenerateAddressRsp{}
	request := &pb.GenerateAddressReq{}

	if err := bindRequest(c, request); err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "invalid request: "+err.Error())
		return
	}

	if _, err := chains.Normalize(request.GetChain()); err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())
		return
	}
	if len(request.GetDerivationPath()) == 0 {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "derivation_path is required")
		return
	}
	for _, raw := range request.GetDerivationPath() {
		if _, err := chains.ParseDerivationPath(raw); err != nil {
			respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())
			return
		}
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
	grpcResponse, err := client.GenerateAddress(ctx, request)
	if err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_CALL_GRPC_ERROR, err.Error())
		return
	}

	respond(c, grpcResponse)
}
