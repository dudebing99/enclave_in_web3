package main

import (
	"context"
	"enclave_in_web3/config"
	"enclave_in_web3/data"
	"enclave_in_web3/frame"
	"enclave_in_web3/middleware"
	pb "enclave_in_web3/proto"
	"enclave_in_web3/router"
	"enclave_in_web3/utils"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/golang/glog"
	"github.com/mdlayher/vsock"
	"github.com/spf13/viper"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
	"net"
	"time"
)

func main() {
	defer glog.Flush()

	fmt.Println("Starting gateway ...")

	frame.InitFramework()
	defer frame.ReleaseFramework()

	err := loadKeystore()
	utils.CheckError(err)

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

	router.Setup(r)

	addr := viper.GetString("gateway.addr")
	if len(addr) != 0 {
		err = r.Run(addr)
	} else {
		err = r.Run()
	}

	utils.CheckError(err)
}

func loadKeystore() error {
	enablePersistence := viper.GetBool("persistence-rule.enable-persistence")
	if !enablePersistence {
		return nil
	}

	vsockConfig := config.GetVsockConfig()
	cid, port := vsockConfig.Cid, vsockConfig.Port
	conn, err := vsock.Dial(cid, port, nil)
	defer conn.Close()

	if err != nil {
		return err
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
		return err
	}

	client := pb.NewEnclaveServiceClient(cc)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	// 从持久化存储加载数据
	target := "keystore"
	db := data.MustGetLevelDB(target)
	iter := db.NewIterator(nil, nil)
	count := uint32(0)
	debug := viper.GetBool("gateway.debug")
	for iter.Next() {
		k := iter.Key()
		v := iter.Value()
		count += 1

		if debug {
			glog.Infof("loading data, No.%d : %s -> %s\n", count, string(k), string(v))
		}

		address := &pb.Address{}
		proto.Unmarshal(v, address)

		response, err := client.AddKey(ctx, &pb.AddKeyReq{
			KeyId:      address.KeyId,
			Address:    address.Address,
			PrivateKey: address.PrivateKey,
		})
		if err != nil {
			return err
		}

		if response.Error.Code != pb.ErrorCode_ERROR_CODE_OK {
			return errors.New(response.Error.Msg)
		}

		// 无需要处理响应
	}

	return nil
}
