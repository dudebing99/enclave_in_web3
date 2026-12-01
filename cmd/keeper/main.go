package main

import (
	"fmt"
	"log"

	"enclave_in_web3/config"
	"enclave_in_web3/key_manage"
	pb "enclave_in_web3/proto"
	"enclave_in_web3/server"
	"enclave_in_web3/transport"
	"enclave_in_web3/utils"

	"google.golang.org/grpc"
)

func main() {
	fmt.Println("Starting enclave keeper ...")

	// 初始化配置文件
	config.InitConfig()

	keeper := key_manage.NewKeeper()

	listener, err := transport.Listen()
	utils.CheckError(err)

	log.Printf("gRPC server listening on %s (mode=%s)", transport.Endpoint(), transport.Mode())

	s := grpc.NewServer()
	pb.RegisterEnclaveServiceServer(s, &server.EnclaveServer{
		Keeper: keeper,
	})
	if err := s.Serve(listener); err != nil {
		log.Fatalf("gRPC serve error: %v", err)
	}
}
