#!/bin/bash

#nitro-cli terminate-enclave --enclave-id $(nitro-cli describe-enclaves | jq -r ".[0].EnclaveID")

docker build --progress=plain . -t enclave_keeper:latest -f dockerfile_keeper

docker build --progress=plain . -t enclave_client:latest -f dockerfile_client

yes | docker image prune

nitro-cli build-enclave --docker-uri enclave_keeper:latest --output-file enclave_keeper.eif
#nitro-cli run-enclave --cpu-count 2 --memory 3000 --enclave-cid 22 --eif-path enclave_keeper.eif --debug-mode
nitro-cli run-enclave --cpu-count 2 --memory 3000 --enclave-cid 22 --eif-path enclave_keeper.eif
#nitro-cli describe-enclaves
#nitro-cli console --enclave-id $(nitro-cli describe-enclaves | jq -r ".[0].EnclaveID")

sleep 5

docker run --privileged -d --name enclave_client --network host enclave_client:latest

sleep 5

# test
curl http://localhost:10000/api/client -X POST -d '{"echo":"hello"}' -s | jq
