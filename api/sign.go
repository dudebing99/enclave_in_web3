package api

import (
	"context"
	"enclave_in_web3/config"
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

// SignController 离线签名
type SignController struct {
	Router *gin.RouterGroup
}

// Setup 初始化路由
func (controller *SignController) Setup() {
	handle := controller.Router.Group("sign")
	{
		/*
			① 如果私钥已经保存在 Keeper 中（包含直接生成和导入），接口中通过指定参数 KeyId 去关联对应的私钥
			② 如果是生成的瞬时私钥，即，Keeper 中无此私钥，接口中通过指定参数 PrivateKey 将已加密的私钥传给 Keeper，Keeper
			解密之后，即用即丢
		*/
		handle.POST("", controller.sign)
	}
}

func (controller *SignController) sign(c *gin.Context) {
	response := &pb.SignRsp{}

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
	conn, err := vsock.Dial(cid, port, nil)
	defer conn.Close()

	if err != nil {
		response.Error = &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
			Msg:  err.Error(),
		}

		responseStr := utils.Marshal(response)
		c.String(http.StatusOK, responseStr)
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
		response.Error = &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_INTERNAL_ERROR,
			Msg:  err.Error(),
		}

		responseStr := utils.Marshal(response)
		c.String(http.StatusOK, responseStr)
		return
	}

	client := pb.NewEnclaveServiceClient(cc)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	request := &pb.SignReq{}
	utils.Unmarshal(rawData, request)

	grpcResponse, err := client.Sign(ctx, request)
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
