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
		/*
			① If the private key is stored in the keeper, use key_id.
			② To sign without storing the key in the keeper, pass the raw
			   private key in private_key together with chain.
		*/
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

	if request.GetData() == "" {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "data is required")
		return
	}

	if request.GetKeyId() == "" && request.GetPrivateKey() == "" {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "key_id or private_key is required")
		return
	}

	if request.GetChain() != "" {
		if _, err := chains.Normalize(request.GetChain()); err != nil {
			respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, err.Error())
			return
		}
	} else if request.GetKeyId() == "" {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_INVALID_PARAM, "chain is required when private_key is used")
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
