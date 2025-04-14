package api

import (
	"context"
	"enclave_in_web3/config"
	"enclave_in_web3/dao"
	pb "enclave_in_web3/proto"
	"enclave_in_web3/utils"
	"github.com/gin-gonic/gin"
	"github.com/mdlayher/vsock"
	"github.com/spf13/viper"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
	"net"
	"net/http"
	"time"
)

// KeyController 私钥管理
type KeyController struct {
	Router *gin.RouterGroup
}

// Setup 初始化路由
func (controller *KeyController) Setup() {
	handle := controller.Router.Group("key")
	{
		handle.POST("generate", controller.generateKey)
		handle.POST("add", controller.addKey)

		// 托管钱包相关接口: 设置用户私钥的加密密钥
		handle.POST("set_encryption_seed", controller.setEncryptionSeed)
		// 托管钱包相关接口: 生成用户地址，数据库记录加密后的用户私钥，上层业务服务只需要关联 UID/Key Id
		// TODO: 目前暂只支持以太坊系列地址
		handle.POST("generate_address", controller.generateAddress)
	}
}

func (controller *KeyController) generateKey(c *gin.Context) {
	response := &pb.GenerateKeyRsp{}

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

	request := &pb.GenerateKeyReq{}
	utils.Unmarshal(rawData, request)

	keyId := request.KeyId
	if len(keyId) != 0 && !utils.IsValidKeyId(keyId) {
		response.Error = &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_INVALID_PARAM,
			Msg:  "invalid params: key id",
		}

		responseStr := utils.Marshal(response)
		c.String(http.StatusOK, responseStr)
		return
	}

	debug := viper.GetBool("gateway.debug")
	if !debug {
		// 生产模式，不允许返回明文私钥
		showPrivateKey := request.ShowPrivateKey
		if showPrivateKey {
			response.Error = &pb.Error{
				Code: pb.ErrorCode_ERROR_CODE_INVALID_PARAM,
				Msg:  "invalid params: show_private_key should be FALSE in production env",
			}

			responseStr := utils.Marshal(response)
			c.String(http.StatusOK, responseStr)
			return
		}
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

	grpcResponse, err := client.GenerateKey(ctx, request)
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

func (controller *KeyController) addKey(c *gin.Context) {
	response := &pb.AddKeyRsp{}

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

	request := &pb.AddKeyReq{}
	utils.Unmarshal(rawData, request)

	// 检查参数
	keyId := request.KeyId
	address := request.Address
	privateKey := request.PrivateKey
	if !utils.IsValidKeyId(keyId) ||
		!utils.IsValidEthereumAddress(address) ||
		!utils.IsValidPrivateKey(privateKey) {
		response.Error = &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_INVALID_PARAM,
			Msg:  "invalid params",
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

	grpcResponse, err := client.AddKey(ctx, request)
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

func (controller *KeyController) setEncryptionSeed(c *gin.Context) {
	response := &pb.SetEncryptionSeedRsp{}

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

	request := &pb.SetEncryptionSeedReq{}
	utils.Unmarshal(rawData, request)

	grpcResponse, err := client.SetEncryptionSeed(ctx, request)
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

func (controller *KeyController) generateAddress(c *gin.Context) {
	response := &pb.GenerateAddressRsp{}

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

	request := &pb.GenerateAddressReq{}
	utils.Unmarshal(rawData, request)

	number := request.Number
	if number == 0 {
		number = 1
	} else if number > utils.MaxNumberInNewAddress {
		number = utils.MaxNumberInNewAddress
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

	grpcResponse, err := client.GenerateAddress(ctx, request)
	if err != nil {
		response.Error = &pb.Error{
			Code: pb.ErrorCode_ERROR_CODE_CALL_GRPC_ERROR,
			Msg:  err.Error(),
		}

		responseStr := utils.Marshal(response)
		c.String(http.StatusOK, responseStr)
		return
	}

	for index, address := range response.Addresses {
		k := []byte(address.KeyId)
		v, _ := proto.Marshal(address)

		enablePersistence := viper.GetBool("persistence-rule.enable-persistence")
		if enablePersistence {
			err = dao.Set(k, v, "keystore")
			if err != nil {
				response.Error = &pb.Error{
					Code: pb.ErrorCode_ERROR_CODE_DB_ERROR,
					Msg:  err.Error(),
				}

				responseStr := utils.Marshal(response)
				c.String(http.StatusOK, responseStr)
				return
			}
		}

		response.Addresses[index].PrivateKey = "" // 默认不返回加密的私钥给应用层
	}

	responseStr := utils.Marshal(grpcResponse)
	c.String(http.StatusOK, responseStr)
	return
}
