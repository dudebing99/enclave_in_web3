.DEFAULT_GOAL := build-all

export DATE=$(shell date '+%Y%m%d%H%M')
#export GOPROXY=https://goproxy.io

enclave-client:
	go build -o bin/enclave-client-$(DATE) ./cmd/client/main.go

enclave-keeper:
	go build -o bin/enclave-keeper-$(DATE) ./cmd/keeper/main.go

entropy-setter:
	go build -o bin/entropy-setter-$(DATE) ./cmd/entropy_setter/main.go

benchmark:
	cd tests && go test -bench . -run '^$$' -benchtime 50000x -count 3 -cpu 2

#go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
#go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
protocol:
	protoc --go_out=. --go-grpc_out=. ./proto/core.proto

all: go-deps enclave-client enclave-keeper entropy-setter

clean:
	@rm -rf bin/

go-deps:
	@mkdir -p bin
	@cp -r conf bin/
