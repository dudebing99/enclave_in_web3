package api

import (
	"context"
	"enclave_in_web3/config"
	"enclave_in_web3/dtos"
	pb "enclave_in_web3/proto"
	"enclave_in_web3/utils"
	"github.com/gin-gonic/gin"
	"github.com/mdlayher/vsock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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
		handle.POST("client", controller.testClient)
		handle.POST("keeper", controller.testKeeper)
	}
}

func (controller *TestController) testClient(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"req_id":     utils.ParseRequestId(c),
		"error_code": pb.ErrorCode_ERROR_CODE_OK,
		"error_msg":  "ok",
		"data":       nil,
	})
}

func (controller *TestController) testKeeper(c *gin.Context) {
	var req dtos.TestKeeperReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": pb.ErrorCode_ERROR_CODE_INVALID_PARAM,
			"error_msg":  "invalid params",
			"data":       nil})
		return
	}

	vsockConfig := config.GetVsockConfig()
	cid, port := vsockConfig.Cid, vsockConfig.Port
	conn, err := vsock.Dial(cid, port, nil)
	defer conn.Close()

	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
			"error_msg":  err.Error(),
			"data":       nil})
		return
	}

	dialer := func(context.Context, string) (net.Conn, error) {
		return conn, nil
	}

	cc, err := grpc.NewClient(
		"vsock",
		grpc.WithContextDialer(dialer),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	defer cc.Close()

	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
			"error_msg":  err.Error(),
			"data":       nil})
		return
	}

	client := pb.NewEnclaveServiceClient(cc)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	response, err := client.Test(ctx, &pb.TestKeeperReq{Echo: "hello"})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": pb.ErrorCode_ERROR_CODE_CALL_GRPC_ERROR,
			"error_msg":  err.Error(),
			"data":       nil})
		return
	}

	rsp := &dtos.TestKeeperRsp{
		Echo: response.Echo,
		Time: response.Time,
	}
	c.JSON(http.StatusOK, gin.H{
		"req_id":     utils.ParseRequestId(c),
		"error_code": response.Error.Code,
		"error_msg":  response.Error.Msg,
		"data":       rsp})
	return
}
