## Nitro Enclaves

### Recommended runtime

- hardware: EC2(c5.xlarge)
- os: amazon linux 2023 with `Enclaves enabled`

### Env initialization

- basic

```bash
dnf install golang docker screen htop -y
usermod -aG docker root
```

- Nitro CLI

```bash
dnf install aws-nitro-enclaves-cli -y
dnf install aws-nitro-enclaves-cli-devel -y

usermod -aG ne root

nitro-cli --version
```

- 配置服务自启动、启动服务

```bash
systemctl enable --now docker
systemctl enable --now nitro-enclaves-allocator.service

systemctl start docker
systemctl start nitro-enclaves-allocator.service
```

### Setting

Enclave configuration file: `/etc/nitro_enclaves/allocator.yaml`

```yaml
# Enclave configuration file.
#
# Location: /etc/nitro_enclaves/allocator.yaml
#
# How much memory to allocate for enclaves (in MiB).
memory_mib: 4000
#
# How many CPUs to reserve for enclaves.
cpu_count: 2
#
# Alternatively, the exact CPUs to be reserved for the enclave can be explicitly
# configured by using `cpu_pool` (like below), instead of `cpu_count`.
# Note: cpu_count and cpu_pool conflict with each other. Only use exactly one of them.
# Example of reserving CPUs 2, 3, and 6 through 9:
# cpu_pool: 2,3,6-9
```

**Take effect after restart**

```bash
systemctl restart nitro-enclaves-allocator.service
```

### Building

Build the keeper Docker image and the enclave image (`enclave_keeper.eif`):

```bash
docker build -t enclave_keeper:latest -f dockerfile_keeper ./
nitro-cli build-enclave --docker-uri enclave_keeper:latest --output-file /tmp/enclave_keeper.eif
```

The client image can run on the host (or outside the enclave):

```bash
docker build -t enclave_client:latest -f dockerfile_client ./
```

### Running

Boot the keeper inside the enclave:

```bash
nitro-cli run-enclave --eif-path /tmp/enclave_keeper.eif --cpu-count 2 --memory 3000 --debug-mode
```

`nitro-cli describe-enclaves` reports the `EnclaveCID`; the client uses it as
`ENCLAVE_VSOCK_CID` (see below). In debug mode the enclave console can be
attached with:

```bash
nitro-cli console --enclave-id $(nitro-cli describe-enclaves | jq -r ".[0].EnclaveID")
```
### Terminate

```bash
nitro-cli terminate-enclave --enclave-id $(nitro-cli describe-enclaves | jq -r ".[0].EnclaveID")
```

### gRPC transport

`enclave-keeper` and `enclave-client` use vsock automatically on Linux and TCP
automatically on macOS (useful for local development). The transport can be
forced with environment variables:

```bash
# inside the enclave / on Linux
ENCLAVE_TRANSPORT=vsock ENCLAVE_VSOCK_CID=22 ENCLAVE_VSOCK_PORT=1024 ./enclave-keeper

# local development over TCP
ENCLAVE_TRANSPORT=tcp ENCLAVE_TCP_ADDR=127.0.0.1:1024 ./enclave-keeper
```

See the main [README.md](README.md#架构与网络层) for the complete configuration
reference.
