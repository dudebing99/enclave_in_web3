package api

import (
	"context"

	"enclave_in_web3/chains"
	pb "enclave_in_web3/proto"

	"github.com/gin-gonic/gin"
)

// HDController exposes HD public key derivation.
type HDController struct {
	Router *gin.RouterGroup
}

// Setup registers the HD public key route.
func (controller *HDController) Setup() {
	controller.Router.POST("address/last_hardened_public_key", controller.lastHardenedPublicKey)
	controller.Router.POST("hd/last_hardened_public_key", controller.lastHardenedPublicKey)
}

func (controller *HDController) lastHardenedPublicKey(c *gin.Context) {
	response := &pb.GetLastHardenedPublicKeyRsp{}
	request := &pb.GetLastHardenedPublicKeyReq{}

	if err := bindRequest(c, request); err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "invalid request: "+err.Error())
		return
	}

	if _, err := chains.Normalize(request.GetChain()); err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())
		return
	}
	if _, err := chains.ParseDerivationPath(request.GetDerivationPath()); err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())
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
	grpcResponse, err := client.GetLastHardenedPublicKey(ctx, request)
	if err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_CALL_GRPC_ERROR, err.Error())
		return
	}

	respond(c, grpcResponse)
}
