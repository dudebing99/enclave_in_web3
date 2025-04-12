package main

import (
	"enclave_in_web3/config"
	"enclave_in_web3/key_manage"
	pb "enclave_in_web3/proto"
	"enclave_in_web3/utils"
	"fmt"
	"github.com/mdlayher/vsock"
	"github.com/spf13/viper"
	"golang.org/x/sys/unix"
	"google.golang.org/grpc"
	"log"
)

type enclaveServer struct {
	pb.UnimplementedEnclaveServiceServer
	keeper *key_manage.Keeper
}

func main() {
	fmt.Println("Starting enclave keeper ...")

	// 初始化配置文件
	config.InitConfig()

	keeper := key_manage.NewKeeper()

	// 测试网测试环境预置签名私钥
	err := keeper.AddKey(
		key_manage.EnclaveManagedKey{
			KeyId:      "f47ac10b-58cc-0372-8567-0e02b2c3d479",
			Address:    "0xE7c441409A79E8Eec7489de81697b3fE44281182",
			PrivateKey: "dfd5b91a521e985eef6d2b46cd0b170f72b0315c741b1e7389e1e4493c9e4f6f",
		}, false)
	utils.CheckError(err)

	// 主网测试环境预置签名私钥
	err = keeper.AddKey(key_manage.EnclaveManagedKey{
		KeyId:      "6ddcd9c1-7a6a-42b0-8641-4311b4cb98b4",
		Address:    "0xE7c441409A79E8Eec7489de81697b3fE44281182",
		PrivateKey: "dfd5b91a521e985eef6d2b46cd0b170f72b0315c741b1e7389e1e4493c9e4f6f",
	}, false)
	utils.CheckError(err)

	// Listen for VM sockets connections on $port.
	port := viper.GetUint32("keeper.port")
	l, err := vsock.ListenContextID(unix.VMADDR_CID_ANY, port, nil)
	utils.CheckError(err)

	log.Printf("gRPC server listening on vsock port %d", port)

	s := grpc.NewServer()
	pb.RegisterEnclaveServiceServer(s, &enclaveServer{
		keeper: keeper,
	})
	if err := s.Serve(l); err != nil {
		log.Fatalf("gRPC serve error: %v", err)
	}
}
