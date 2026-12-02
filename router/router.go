package router

import (
	"enclave_in_web3/api"

	"github.com/gin-gonic/gin"
)

// Setup sets up all controllers.
func Setup(router *gin.Engine) {
	router_ := router.Group("api")

	sign := api.SignController{Router: router_}
	sign.Setup()

	entropy := api.EntropyController{Router: router_}
	entropy.Setup()

	address := api.AddressController{Router: router_}
	address.Setup()

	hd := api.HDController{Router: router_}
	hd.Setup()

	health := api.HealthController{Router: router_}
	health.Setup()
}
