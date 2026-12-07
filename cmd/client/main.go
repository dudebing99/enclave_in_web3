package main

import (
	"fmt"

	"enclave_in_web3/config"
	"enclave_in_web3/middleware"
	"enclave_in_web3/router"
	"enclave_in_web3/transport"
	"enclave_in_web3/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang/glog"
	"github.com/spf13/viper"
)

func main() {
	defer glog.Flush()

	fmt.Println("Starting gateway ...")

	// 初始化配置文件
	config.InitConfig()

	fmt.Printf("keeper transport: %s (%s)\n", transport.Mode(), transport.Endpoint())

	// 初始化 web 服务器
	debug := viper.GetBool("gateway.debug")
	if !debug {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	// Global middleware
	// Logger middleware will write the logs to gin.DefaultWriter even if you set with GIN_MODE=release.
	// By default, gin.DefaultWriter = os.Stdout
	r.Use(gin.Logger())
	// Recovery middleware recovers from any panics and writes a 500 if there was one.
	r.Use(gin.Recovery())
	//r.Use(static.Serve("/", static.LocalFile("./bin/dist", true)))
	r.Use(middleware.Cors())
	r.Use(middleware.LoggerToFile())

	r.Use(middleware.GenerateRequestId())

	enableWhiteList := viper.GetBool("gateway.enable-white-list")
	if enableWhiteList {
		whiteList := viper.GetStringSlice("gateway.white-list")
		r.Use(middleware.IPWhiteList(whiteList))

		fmt.Printf("white list enabled, in detail: %v\n", whiteList)
	} else {
		fmt.Printf("white list NOT enabled!\n")
	}

	rateLimitCfg := config.GetRateLimitConfig()
	if rateLimitCfg.Enabled {
		r.Use(middleware.RateLimit(rateLimitCfg.RequestsPerSecond, rateLimitCfg.Burst))

		fmt.Printf("rate limit enabled: %d req/second (burst: %d)\n", rateLimitCfg.RequestsPerSecond, rateLimitCfg.Burst)
	} else {
		fmt.Printf("rate limit NOT enabled!\n")
	}

	router.Setup(r)

	addr := viper.GetString("gateway.addr")
	var err error
	if len(addr) != 0 {
		err = r.Run(addr)
	} else {
		err = r.Run()
	}

	utils.CheckError(err)
}
