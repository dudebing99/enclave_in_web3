package router

import (
	"enclave_in_web3/api"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

// Setup sets up all controllers.
func Setup(router *gin.Engine) {

	relativePath := "api"
	enableWhiteList := viper.GetBool("gateway.enable-white-list")
	if !enableWhiteList {
		//echo "enclave"|md5 = 8ed8d7fe15437d09aeba8b757cc14cdc
		//relativePath = "8ed8d7fe15437d09aeba8b757cc14cdc/api"
	}
	router_ := router.Group(relativePath)

	sign := api.SignController{Router: router_}
	sign.Setup()

	key := api.KeyController{Router: router_}
	key.Setup()

	test := api.TestController{Router: router_}
	test.Setup()
}
