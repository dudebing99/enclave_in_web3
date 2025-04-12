package api

import (
	"context"
	"enclave_in_web3/config"
	"enclave_in_web3/dao"
	"enclave_in_web3/dtos"
	pb "enclave_in_web3/proto"
	"enclave_in_web3/utils"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/mdlayher/vsock"
	"github.com/spf13/viper"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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
	var req dtos.GenerateKeyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": pb.ErrorCode_ERROR_CODE_INVALID_PARAM,
			"error_msg":  "invalid params",
			"data":       nil})
		return
	}

	keyId := req.KeyId
	if len(keyId) != 0 && !utils.IsValidKeyId(keyId) {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": pb.ErrorCode_ERROR_CODE_INVALID_PARAM,
			"error_msg":  "invalid params",
			"data":       nil})
		return
	}

	debug := viper.GetBool("gateway.debug")
	if !debug {
		// 生产模式，不允许返回明文私钥
		showPrivateKey := req.ShowPrivateKey
		if showPrivateKey {
			c.JSON(http.StatusOK, gin.H{
				"req_id":     utils.ParseRequestId(c),
				"error_code": pb.ErrorCode_ERROR_CODE_INVALID_PARAM,
				"error_msg":  "invalid params: show_private_key should be FALSE in production env",
				"data":       nil})
			return
		}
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

	response, err := client.GenerateKey(ctx, &pb.GenerateKeyReq{
		ShowPrivateKey: req.ShowPrivateKey,
		KeyId:          req.KeyId,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": pb.ErrorCode_ERROR_CODE_CALL_GRPC_ERROR,
			"error_msg":  err.Error(),
			"data":       nil})
		return
	}

	rsp := &dtos.GenerateKeyRsp{
		KeyId:      response.KeyId,
		Address:    response.Address,
		PrivateKey: response.PrivateKey,
	}

	c.JSON(http.StatusOK, gin.H{
		"req_id":     utils.ParseRequestId(c),
		"error_code": response.Error.Code,
		"error_msg":  response.Error.Msg,
		"data":       rsp})
	return
}

func (controller *KeyController) addKey(c *gin.Context) {
	var req dtos.AddKeyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": pb.ErrorCode_ERROR_CODE_INVALID_PARAM,
			"error_msg":  "invalid params",
			"data":       nil})
		return
	}

	// 检查参数
	keyId := req.KeyId
	address := req.Address
	privateKey := req.PrivateKey
	if !utils.IsValidKeyId(keyId) ||
		!utils.IsValidEthereumAddress(address) ||
		!utils.IsValidPrivateKey(privateKey) {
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

	response, err := client.AddKey(ctx, &pb.AddKeyReq{
		KeyId:      req.KeyId,
		Address:    req.Address,
		PrivateKey: req.PrivateKey,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": pb.ErrorCode_ERROR_CODE_CALL_GRPC_ERROR,
			"error_msg":  err.Error(),
			"data":       nil})
		return
	}

	rsp := &dtos.AddKeyRsp{}
	c.JSON(http.StatusOK, gin.H{
		"req_id":     utils.ParseRequestId(c),
		"error_code": response.Error.Code,
		"error_msg":  response.Error.Msg,
		"data":       rsp})
	return
}

func (controller *KeyController) setEncryptionSeed(c *gin.Context) {
	var req dtos.SetEncryptionSeedReq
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

	response, err := client.SetEncryptionSeed(ctx, &pb.SetEncryptionSeedReq{
		EncryptionSeed: req.EncryptionSeed,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": pb.ErrorCode_ERROR_CODE_CALL_GRPC_ERROR,
			"error_msg":  err.Error(),
			"data":       nil})
		return
	}

	rsp := &dtos.SetEncryptionSeedRsp{}
	c.JSON(http.StatusOK, gin.H{
		"req_id":     utils.ParseRequestId(c),
		"error_code": response.Error.Code,
		"error_msg":  response.Error.Msg,
		"data":       rsp})
	return
}

func (controller *KeyController) generateAddress(c *gin.Context) {
	var req dtos.GenerateAddressReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": pb.ErrorCode_ERROR_CODE_INVALID_PARAM,
			"error_msg":  "invalid params",
			"data":       nil})
		return
	}

	showPrivateKey := req.ShowPrivateKey
	number := req.Number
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

	response, err := client.GenerateAddress(ctx, &pb.GenerateAddressReq{
		ShowPrivateKey: req.ShowPrivateKey,
		Number:         req.Number,
		IsEphemeral:    req.IsEphemeral,
		IsHdWallet:     req.IsHdWallet,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": pb.ErrorCode_ERROR_CODE_CALL_GRPC_ERROR,
			"error_msg":  err.Error(),
			"data":       nil})
		return
	}

	rsp := make([]*dtos.Address, 0)
	for _, address := range response.Addresses {
		rsp = append(rsp, &dtos.Address{
			KeyId:         address.KeyId,
			Address:       address.Address,
			PrivateKey:    address.PrivateKey,
			HdWalletIndex: address.HdWalletIndex,
		})
	}

	for index, address := range rsp {
		k := []byte(address.KeyId)
		v, _ := json.Marshal(address)

		enablePersistence := viper.GetBool("persistence-rule.enable-persistence")
		if enablePersistence {
			err = dao.Set(k, v, "keystore")
			if err != nil {
				c.JSON(http.StatusOK, gin.H{
					"req_id":     utils.ParseRequestId(c),
					"error_code": pb.ErrorCode_ERROR_CODE_DB_ERROR,
					"error_msg":  "persist in leveldb error",
					"data":       nil})
				return
			}
		}

		// 默认不返回加密之后的私钥给应用层
		if !showPrivateKey {
			rsp[index].PrivateKey = ""
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"req_id":     utils.ParseRequestId(c),
		"error_code": response.Error.Code,
		"error_msg":  response.Error.Msg,
		"data":       rsp})
	return
}
