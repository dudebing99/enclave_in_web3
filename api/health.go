package api

import (
	"context"
	"net/http"

	pb "enclave_in_web3/proto"

	"github.com/gin-gonic/gin"
)

// HealthController exposes the keeper health check.
type HealthController struct {
	Router *gin.RouterGroup
}

// Setup registers the health route. Both GET and POST are supported.
func (controller *HealthController) Setup() {
	handle := controller.Router.Group("health")
	{
		handle.GET("", controller.health)
		handle.POST("", controller.health)
	}
}

func (controller *HealthController) health(c *gin.Context) {
	response := &pb.HealthRsp{}
	request := &pb.HealthReq{}

	if c.Request.Method == http.MethodGet {
		request.Echo = c.Query("echo")
	} else if err := bindRequest(c, request); err != nil {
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
	grpcResponse, err := client.Health(ctx, request)
	if err != nil {
		respondError(c, response, pb.ErrorCode_ERROR_CODE_CALL_GRPC_ERROR, err.Error())
		return
	}

	respond(c, grpcResponse)
}
