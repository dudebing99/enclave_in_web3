package api

import (
	"context"
	"enclave_in_web3/config"
	pb "enclave_in_web3/proto"
	"enclave_in_web3/utils"
	"github.com/gin-gonic/gin"
	"github.com/mdlayher/vsock"
	"google.golang.org/grpc"
	"net"
	"net/http"
	"time"
)

type TestController struct {
	Router *gin.RouterGroup
}

// Setup 初始化路由
func (controller *TestController) Setup() {
	handle := controller.Router.Group("test")
	{
		handle.POST("keeper", controller.testKeeper)
	}
}

func (controller *TestController) testKeeper(c *gin.Context) {
	response := &pb.TestKeeperRsp{}

	rawData, err := c.GetRawData()
	if err != nil {
		response.Error = &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
			Msg:  err.Error(),
		}

		responseStr := utils.Marshal(response)
		c.String(http.StatusOK, responseStr)
		return
	}

	vsockConfig := config.GetVsockConfig()
	cid, port := vsockConfig.Cid, vsockConfig.Port
	dialer := func(ctx context.Context, addr string) (net.Conn, error) {
		return vsock.Dial(cid, port, nil)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	cc, err := grpc.DialContext(
		ctx,
		"vsock",
		grpc.WithContextDialer(dialer),
		grpc.WithInsecure(),
		grpc.WithBlock(),
	)
	defer cc.Close()

	if err != nil {
		response.Error = &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
			Msg:  err.Error(),
		}

		responseStr := utils.Marshal(response)
		c.String(http.StatusOK, responseStr)
		return
	}

	client := pb.NewEnclaveServiceClient(cc)

	request := &pb.TestKeeperReq{}
	utils.Unmarshal(rawData, request)

	grpcResponse, err := client.Test(ctx, request)
	if err != nil {
		response.Error = &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_CALL_GRPC_ERROR,
			Msg:  err.Error(),
		}

		responseStr := utils.Marshal(response)
		c.String(http.StatusOK, responseStr)
		return
	}

	responseStr := utils.Marshal(grpcResponse)
	c.String(http.StatusOK, responseStr)
	return
}
