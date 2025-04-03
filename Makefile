.DEFAULT_GOAL := build-all

export DATE=$(shell date '+%Y%m%d%H%M')
#export GOPROXY=https://goproxy.io

enclave-client:
	go build -o bin/enclave-client-$(DATE) ./cmd/client/main.go

enclave-keeper:
	go build -o bin/enclave-keeper-$(DATE) ./cmd/keeper/main.go

benchmark:
	cd tests && go test -bench . -run '^$$' -benchtime 50000x -count 3 -cpu 2

all: go-deps enclave-client enclave-keeper

clean:
	@rm -rf bin/

go-deps:
	@mkdir -p bin/
	@cp -r conf bin/
