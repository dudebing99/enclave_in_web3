package api

import (
	"context"

	"enclave_in_web3/chains"
	pb "enclave_in_web3/proto"
	"enclave_in_web3/utils"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

// AddressController exposes address generation.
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

	if request.GetNumber() == 0 {
		request.Number = 1
	} else if request.GetNumber() > utils.MaxNumberInNewAddress {
		request.Number = utils.MaxNumberInNewAddress
	}

	if request.GetShowPrivateKey() && !viper.GetBool("gateway.debug") {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM,
			"invalid params: show_private_key should be FALSE in production env")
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
	grpcResponse, err := client.GenerateAddress(ctx, request)
	if err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_CALL_GRPC_ERROR, err.Error())
		return
	}

	if !request.GetShowPrivateKey() {
		for _, address := range grpcResponse.GetAddresses() {
			address.PrivateKey = ""
		}
	}

	respond(c, grpcResponse)
}
