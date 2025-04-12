package api

import (
	"enclave_in_web3/dtos"
	"enclave_in_web3/utils"
	"enclave_in_web3/vsock"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http"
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
	var req dtos.SignReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": utils.InvalidParameter,
			"error_msg":  "invalid params",
			"data":       nil})
		return
	}

	reqJson, _ := json.Marshal(req)
	msgType, rspJson, err := vsock.Process(utils.SignReq, reqJson)
	if err != nil || msgType != utils.SignRsp {
		// Enclave Keeper 内部错误特化处理
		if msgType == utils.InternalErrorType {
			var rsp dtos.InternalError
			json.Unmarshal(rspJson, &rsp)

			c.JSON(http.StatusOK, gin.H{
				"req_id":     utils.ParseRequestId(c),
				"error_code": utils.UpstreamError,
				"error_msg":  rsp.ErrorMsg,
				"data":       nil})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": utils.InternalError,
			"error_msg":  "internal error",
			"data":       nil})
		return
	}

	var rsp dtos.SignRsp
	json.Unmarshal(rspJson, &rsp)
	c.JSON(http.StatusOK, gin.H{
		"req_id":     utils.ParseRequestId(c),
		"error_code": utils.Success,
		"error_msg":  "ok",
		"data":       rsp})
	return
}
