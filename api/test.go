package api

import (
	"enclave_in_web3/dtos"
	"enclave_in_web3/utils"
	"enclave_in_web3/vsock"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http"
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
		"error_code": utils.Success,
		"error_msg":  "ok",
		"data":       nil,
	})
}

func (controller *TestController) testKeeper(c *gin.Context) {
	var req dtos.TestKeeperReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"req_id":     utils.ParseRequestId(c),
			"error_code": utils.InvalidParameter,
			"error_msg":  "invalid params",
			"data":       nil})
		return
	}

	reqJson, _ := json.Marshal(req)
	msgType, rspJson, err := vsock.Process(utils.TestKeeperReq, reqJson)
	if err != nil || msgType != utils.TestKeeperRsp {
		// Enclave Keeper 内部错误特化处理
		if msgType == utils.InternalErrorType {
			var rsp dtos.InternalError
			_ = json.Unmarshal(rspJson, &rsp)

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

	var rsp dtos.TestKeeperRsp
	_ = json.Unmarshal(rspJson, &rsp)
	c.JSON(http.StatusOK, gin.H{
		"req_id":     utils.ParseRequestId(c),
		"error_code": utils.Success,
		"error_msg":  "ok",
		"data":       rsp})
	return
}
