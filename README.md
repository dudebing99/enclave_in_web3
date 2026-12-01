# Enclave in Web3

![Go](https://github.com/dudebing99/enclave_in_web3/actions/workflows/go.yml/badge.svg)
![CodeQL](https://github.com/dudebing99/enclave_in_web3/actions/workflows/codeql.yml/badge.svg)
![Docker Image](https://github.com/dudebing99/enclave_in_web3/actions/workflows/docker-image.yml/badge.svg)

面向 Web3 场景的 **Nitro Enclave 多链密钥服务**，提供两个核心能力：

1. **生成地址**：为 15 条公链生成私钥、公钥和地址，私钥只保存在 Keeper 进程内存中
2. **离线签名**：使用 Keeper 内存中的私钥，或调用方传入的临时私钥完成签名

> Keeper 不做任何私钥持久化。进程重启后内存中的密钥会全部丢失，业务侧需要自行保存加密后的私钥或密钥备份。

---

## 目录

- [功能特性](#功能特性)
- [支持的公链](#支持的公链)
- [系统架构](#系统架构)
- [快速开始](#快速开始)
- [配置说明](#配置说明)
- [HTTP API](#http-api)
- [gRPC API](#grpc-api)
- [开发与测试](#开发与测试)
- [Nitro Enclave 部署](#nitro-enclave-部署)
- [安全模型](#安全模型)
- [已知限制](#已知限制)
- [贡献](#贡献)
- [许可证](#许可证)
- [参考资料](#参考资料)

## 功能特性

- **多链统一接口**：地址生成与签名使用同一套 HTTP/gRPC 协议，通过 `chain` 区分公链
- **私钥不出内存**：Keeper 不落盘、不打印、不持久化私钥
- **双网络层**：macOS/非 Linux 自动使用 TCP；Linux Enclave 环境使用 vsock；支持环境变量强制覆盖
- **HTTP + gRPC**：业务侧通过 HTTP/JSON 接入，client 与 keeper 之间使用 gRPC
- **可校验的链实现**：地址格式、签名编码和已知向量均有单元测试覆盖
- **部署友好**：提供 client/keeper Dockerfile 与 Nitro Enclave 构建、启动说明

## 支持的公链

| 链 | `chain` | 别名 | 曲线 | 地址格式 | 签名输入 | 签名输出（hex） |
| --- | --- | --- | --- | --- | --- | --- |
| Algorand | `algorand` | `algo` | ed25519 | Base32(pubkey + SHA-512/256 校验和) | 任意字节 | 64 字节 ed25519 |
| Bitcoin | `bitcoin` | `btc` | secp256k1 | P2PKH 主网 Base58Check（`1...`） | 32 字节 digest | DER ECDSA |
| Bitcoin Cash | `bitcoincash` | `bch` | secp256k1 | CashAddr P2PKH（`bitcoincash:q...`） | 32 字节 digest | DER ECDSA |
| Ethereum | `ethereum` | `eth` | secp256k1 | EIP-55 地址（`0x...`） | 32 字节 digest | 65 字节 `R \|\| S \|\| V`，`V` 为 0/1 |
| Solana | `solana` | `sol` | ed25519 | Base58 公钥 | 任意字节 | 64 字节 ed25519 |
| XRP | `xrp` | `ripple` | secp256k1 | Classic Address（`r...`） | 32 字节 digest | DER ECDSA |
| Sui | `sui` | - | ed25519 | `0x` + blake2b-256(`0x00 \|\| pubkey`) | 任意字节 | 64 字节 ed25519 |
| Aptos | `aptos` | `apt` | ed25519 | `0x` + sha3-256(pubkey \|\| `0x00`) | 任意字节 | 64 字节 ed25519 |
| Polkadot | `polkadot` | `dot`, `polk` | sr25519 | SS58，network prefix 0（`1...`） | 任意字节 | 64 字节 sr25519 |
| Cosmos / Atom | `cosmos` | `atom` | secp256k1 | Bech32，HRP `cosmos`（`cosmos1...`） | 32 字节 digest | 64 字节 `R \|\| S` |
| Starknet | `starknet` | `stark`, `strk` | Stark curve | `0x...`，OpenZeppelin 账户合约地址 | 32 字节 hash（felt） | 64 字节 `r \|\| s` |
| Stellar / XLM | `stellar` | `xlm` | ed25519 | StrKey 账户地址（`G...`） | 任意字节 | 64 字节 ed25519 |
| TON | `ton` | - | ed25519 | Wallet v4r2 用户友好地址（`UQ...`） | 任意字节 | 64 字节 ed25519 |
| TRON | `tron` | `trx` | secp256k1 | Base58Check（`T...`） | 32 字节 digest | 65 字节 `R \|\| S \|\| V`，`V` 为 27/28 |
| Ultima / UChain | `ultima` | `uc`, `uchain` | secp256k1 | Base58Check(`0x0f50 \|\| hash160`)，`UC...` | 32 字节 digest | DER ECDSA |

### 签名输入约定

- **secp256k1 链**（Bitcoin、Bitcoin Cash、Ethereum、XRP、Cosmos、TRON、Ultima）
  的 `data` 必须是 32 字节 digest。调用方需要先按链规则哈希，例如 Ethereum 使用
  Keccak-256，Bitcoin/Bitcoin Cash 使用 double-SHA256。
- **Starknet** 的 `data` 必须是 32 字节消息哈希（felt）。
- **ed25519 / sr25519 链**（Algorand、Solana、Stellar、Sui、Aptos、TON、Polkadot）
  的 `data` 是原始消息字节。链上需要的 intent、domain separator、前缀等由调用方自行拼接。

### 私钥与公钥格式

- secp256k1：私钥 32 字节，公钥 33 字节压缩格式
- ed25519：私钥 32 字节，公钥 32 字节
- Polkadot sr25519：私钥 32 字节 mini secret（也接受 64 字节 secret），公钥 32 字节
- Starknet：私钥 32 字节标量（必须小于 Stark 曲线阶），公钥 32 字节 x 坐标

### 链特定说明

- **Starknet**：地址使用固定 OpenZeppelin 账户 class hash
  `0x061dac032f228abef9c6626f995015233097ae253a7f72d68552db02f2971b8f`、
  salt `0`、deployer `0` 计算。若实际账户使用其他 class hash，需要重新计算合约地址。
- **TON**：地址基于 wallet v4r2 合约 state init 计算，输出 non-bounceable 主网地址
  （`UQ...`）。使用其他钱包版本时地址会不同。
- **Bitcoin Cash**：输出带 `bitcoincash:` 前缀的 CashAddr P2PKH 地址。
- **Ultima**：使用 UChain 主网前缀 `0x0f50`，输出 `UC...` 地址。
- **Cosmos**：默认使用 Cosmos Hub 的 `cosmos` HRP；其他 Cosmos SDK 链需按自己的 HRP
  重新编码。
- **XRP**：只支持经典地址（classic address），不包含 X-address 标签。

## 系统架构

```text
业务服务
   │  HTTP/JSON
   ▼
enclave-client（gateway）
   │  gRPC（TCP 或 vsock）
   ▼
enclave-keeper（Nitro Enclave）
   │
   └── 私钥：仅进程内存，无持久化
```

### 组件

| 组件 | 说明 |
| --- | --- |
| `cmd/client` | HTTP 网关，对外暴露 `/api/*`，内部通过 gRPC 调用 keeper |
| `cmd/keeper` | gRPC Keeper，负责密钥生成、内存保管和签名 |
| `api/` | Gin HTTP handler 与 keeper gRPC client |
| `router/` | HTTP 路由注册 |
| `server/` | gRPC 服务实现 |
| `key_manage/` | 内存私钥保管箱 |
| `chains/` | 各公链地址编码、密钥生成、签名实现 |
| `transport/` | TCP/vsock 选择、监听和拨号 |
| `proto/` | gRPC 协议与生成代码 |
| `config/` | YAML 配置与环境变量覆盖 |
| `middleware/` | 日志、CORS、白名单、Request-Id |

### 传输层

| 环境 | 默认传输 |
| --- | --- |
| macOS / Windows / 非 Linux | TCP |
| Linux | vsock（面向 Nitro Enclave） |

可通过环境变量强制覆盖：

| 环境变量 | 说明 | 默认值 |
| --- | --- | --- |
| `ENCLAVE_TRANSPORT` | `auto`、`tcp` 或 `vsock` | `auto` |
| `ENCLAVE_TCP_ADDR` | TCP 地址，`host:port` | 配置文件中的 `transport.tcp-addr` |
| `ENCLAVE_VSOCK_CID` | client 连接 Enclave 使用的 CID | `22` |
| `ENCLAVE_VSOCK_PORT` | vsock 端口 | `1024` |

## 快速开始

### 环境要求

- Go 1.23.4
- 仅修改 `proto/core.proto` 时需要：`protoc`、`protoc-gen-go`、`protoc-gen-go-grpc`
- 生产部署需要：Docker、Nitro Enclaves CLI、启用 Enclave 的 EC2 实例

### 构建

```bash
go build ./...

# 或使用 Makefile
make enclave-client
make enclave-keeper

# 构建全部并复制配置
make all
```

生成二进制默认位于 `bin/`（该目录已被 `.gitignore` 忽略）。

### 本地运行（TCP）

macOS 默认自动使用 TCP，无需额外环境变量：

```bash
# 终端 1：启动 Keeper，监听 127.0.0.1:1024
go run ./cmd/keeper -config conf/application_keeper.yml

# 终端 2：启动 HTTP Gateway，监听 0.0.0.0:10000
go run ./cmd/client -config conf/application_client.yml
```

验证服务：

```bash
curl http://localhost:10000/api/health -s | jq
```

在 Linux 上本地调试时，建议显式强制 TCP：

```bash
ENCLAVE_TRANSPORT=tcp ENCLAVE_TCP_ADDR=127.0.0.1:1024 \
  go run ./cmd/keeper -config conf/application_keeper.yml

ENCLAVE_TRANSPORT=tcp ENCLAVE_TCP_ADDR=127.0.0.1:1024 \
  go run ./cmd/client -config conf/application_client.yml
```

> 如果 1024 端口在 Linux 上受权限限制，可把两端都改为
> `ENCLAVE_TCP_ADDR=127.0.0.1:11024`。

### 生成地址

```bash
curl http://localhost:10000/api/address/generate -X POST \
  -d '{"chain":"ethereum","number":1}' -s | jq
```

### 签名

```bash
curl http://localhost:10000/api/sign -X POST \
  -d '{
    "chain":"ethereum",
    "key_id":"<generate 返回的 key_id>",
    "data":"<32 字节 digest 的 hex>"
  }' -s | jq
```

## 配置说明

### client 配置

`conf/application_client.yml`：

```yaml
gateway:
  addr: "0.0.0.0:10000"
  debug: false
  enable-white-list: true
  white-list:
    - "127.0.0.1"
    - "::1"
    - "192.168.0.1"

transport:
  mode: auto
  tcp-addr: "127.0.0.1:1024"
  vsock-cid: 22
  vsock-port: 1024
```

### keeper 配置

`conf/application_keeper.yml`：

```yaml
keeper:
  # 内存中最多保存的私钥数量
  max-private-keys: 1000000

transport:
  mode: auto
  tcp-addr: "0.0.0.0:1024"
  vsock-cid: 22
  vsock-port: 1024
```

### 关键配置项

| 配置 | 说明 |
| --- | --- |
| `gateway.debug` | 是否以 Gin debug 模式运行；不影响任何密钥行为 |
| `gateway.enable-white-list` | 是否启用 HTTP IP 白名单 |
| `gateway.white-list` | 允许访问 HTTP API 的 IP 列表 |
| `keeper.max-private-keys` | Keeper 内存密钥上限，达到上限后生成地址会失败 |
| `transport.mode` | `auto`、`tcp` 或 `vsock` |
| `transport.tcp-addr` | TCP 模式下 keeper 监听地址/client 连接地址 |
| `transport.vsock-cid` | vsock 模式下 Enclave CID |
| `transport.vsock-port` | vsock 端口 |

环境变量优先级高于 YAML 配置。

## HTTP API

默认监听 `0.0.0.0:10000`，请求和响应均为 JSON。

### 通用响应格式

成功：

```json
{
  "error": {
    "code": 0,
    "msg": "ok"
  }
}
```

失败时 `error.code` 为非 0，业务字段仍会保留默认值。

### 健康检查

`GET /api/health` 或 `POST /api/health`

响应中的 `chains` 是 Keeper 当前支持的全部链，按字母排序。

```bash
curl http://localhost:10000/api/health -s | jq
```

```json
{
  "error": {
    "code": 0,
    "msg": "ok"
  },
  "echo": "",
  "time": "2025-04-15 09:11:41",
  "chains": [
    "algorand",
    "aptos",
    "bitcoin",
    "bitcoincash",
    "cosmos",
    "ethereum",
    "polkadot",
    "solana",
    "starknet",
    "stellar",
    "sui",
    "ton",
    "tron",
    "ultima",
    "xrp"
  ]
}
```

POST 可以携带 `echo`：

```bash
curl http://localhost:10000/api/health -X POST -d '{"echo":"hello"}' -s | jq
```

GET 也可以通过查询参数传入：

```bash
curl 'http://localhost:10000/api/health?echo=hello' -s | jq
```

### 生成地址

`POST /api/address/generate`

请求参数：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `chain` | string | 是 | 链名称或别名，见[支持的公链](#支持的公链) |
| `number` | uint32 | 否 | 生成数量，默认 1，最大 100 |

响应字段：

| 字段 | 说明 |
| --- | --- |
| `addresses[].key_id` | 密钥 ID，后续签名使用 |
| `addresses[].chain` | 规范化后的链名称 |
| `addresses[].address` | 链地址 |
| `addresses[].public_key` | 公钥 hex |

> 响应中不包含私钥。私钥只保存在 Keeper 进程内存中，仅用于签名。

示例：

```bash
curl http://localhost:10000/api/address/generate -X POST \
  -d '{"chain":"ethereum","number":1}' -s | jq
```

```json
{
  "error": {
    "code": 0,
    "msg": "ok"
  },
  "addresses": [
    {
      "key_id": "5ed24411-76fc-4ea7-9887-a8f00df8f01b",
      "chain": "ethereum",
      "address": "0x5Cd6476FF61e5d6792ca3b973ce33764faa871A0",
      "public_key": "03..."
    }
  ]
}
```

生成其他链地址：

```bash
curl http://localhost:10000/api/address/generate -X POST -d '{"chain":"btc"}' -s | jq
curl http://localhost:10000/api/address/generate -X POST -d '{"chain":"bch"}' -s | jq
curl http://localhost:10000/api/address/generate -X POST -d '{"chain":"algo"}' -s | jq
curl http://localhost:10000/api/address/generate -X POST -d '{"chain":"dot"}' -s | jq
curl http://localhost:10000/api/address/generate -X POST -d '{"chain":"xlm"}' -s | jq
curl http://localhost:10000/api/address/generate -X POST -d '{"chain":"strk"}' -s | jq
curl http://localhost:10000/api/address/generate -X POST -d '{"chain":"ton"}' -s | jq
curl http://localhost:10000/api/address/generate -X POST -d '{"chain":"trx"}' -s | jq
curl http://localhost:10000/api/address/generate -X POST -d '{"chain":"ultima"}' -s | jq
```

### 签名

`POST /api/sign`

请求参数：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `chain` | string | 条件必填 | 使用 `key_id` 时可省略；使用 `private_key` 时必填 |
| `key_id` | string | 条件必填 | `generate` 返回的 key id |
| `private_key` | string | 条件必填 | 十六进制私钥，用于临时签名；优先级高于 `key_id` |
| `data` | string | 是 | 十六进制签名数据，见各链签名输入约定 |

响应字段：

| 字段 | 说明 |
| --- | --- |
| `signature` | 十六进制签名 |

示例：Ethereum（32 字节 digest）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d '{
    "chain":"ethereum",
    "key_id":"<key_id>",
    "data":"0x1075797ba87c4cacf7bc34c658471ba6c766993fd05150d77521d5f454e9a0cd"
  }' -s | jq
```

示例：Bitcoin（返回 DER）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d '{"chain":"bitcoin","key_id":"<key_id>","data":"<32-byte-digest-hex>"}' -s | jq
```

示例：Solana / Sui / Aptos / TON / Polkadot（对原始消息签名）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d '{"chain":"solana","key_id":"<key_id>","data":"68656c6c6f"}' -s | jq
```

示例：XRP / Cosmos / TRON / Bitcoin Cash / Ultima（32 字节 digest）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d '{"chain":"cosmos","key_id":"<key_id>","data":"<32-byte-digest-hex>"}' -s | jq
```

示例：Starknet（32 字节 felt 哈希）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d '{"chain":"starknet","key_id":"<key_id>","data":"<32-byte-hash-hex>"}' -s | jq
```

示例：临时私钥签名（不写入 Keeper 内存）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d '{
    "chain":"ethereum",
    "private_key":"<32-byte-hex>",
    "data":"<32-byte-digest-hex>"
  }' -s | jq
```

### 错误码

| code | 枚举 | 含义 |
| --- | --- | --- |
| 0 | `ERROR_CODE_OK` | 成功 |
| 1 | `ERROR_CODE_UNKNOWN` | 未知错误 |
| 2 | `ERROR_CODE_INTERNAL_ERROR` | Keeper 内部错误 |
| 3 | `ERROR_CODE_UNAUTHORIZED` | 未授权 |
| 4 | `ERROR_CODE_INVALID_PARAM` | 参数错误 |
| 5 | `ERROR_CODE_KEY_NOT_FOUND` | `key_id` 不存在 |
| 6 | `ERROR_CODE_CALL_GRPC_ERROR` | 调用 Keeper gRPC 失败 |

错误示例：

```json
{
  "error": {
    "code": 5,
    "msg": "key id: b16a2659-a332-4293-9604-a8d1b3f879a3 not found"
  },
  "signature": ""
}
```

HTTP 响应头包含 `Request-Id`，可结合 client 日志追踪请求。

## gRPC API

协议定义见 [proto/core.proto](proto/core.proto)：

```proto
service EnclaveService {
  rpc Health(HealthReq) returns (HealthRsp);
  rpc GenerateAddress(GenerateAddressReq) returns (GenerateAddressRsp);
  rpc Sign(SignReq) returns (SignRsp);
}
```

| 方法 | 说明 |
| --- | --- |
| `Health` | 健康检查，返回 Keeper 支持的链列表 |
| `GenerateAddress` | 生成地址，返回 `key_id`、地址和公钥，不返回私钥 |
| `Sign` | 使用 `key_id` 或临时 `private_key` 签名 |

修改 proto 后重新生成代码：

```bash
make protocol
# 等价于
protoc --go_out=. --go-grpc_out=. ./proto/core.proto
```

生成文件 `proto/core.pb.go`、`proto/core_grpc.pb.go` 会被提交到仓库，请勿手工修改。

## 开发与测试

### 项目结构

```text
.
├── api/            # HTTP handler 与 gRPC client 封装
├── chains/         # 多链地址、密钥、签名实现
├── cmd/
│   ├── client/     # HTTP gateway
│   └── keeper/     # gRPC keeper
├── config/         # 配置加载
├── conf/           # YAML 配置样例
├── key_manage/     # 内存私钥保管箱
├── middleware/     # Gin 中间件
├── proto/          # gRPC 协议与生成代码
├── router/         # 路由注册
├── server/         # gRPC 服务实现
├── tests/          # 跨包测试 / benchmark
├── transport/      # TCP/vsock 传输层
├── utils/          # 通用工具
├── AGENTS.md       # AI 编码代理工作规范
└── README.md
```

### 常用命令

```bash
# 格式化
gofmt -w $(find . -name '*.go' -not -path './vendor/*' -not -path './.gomodcache/*' -not -path './.gocache/*')

# 静态检查
go vet ./...

# 全量测试
go test ./...

# 核心包快速测试
go test ./chains ./server ./transport

# benchmark
make benchmark
```

### 新增公链

1. 在 `chains/chains.go` 注册链名、别名和 `supported` 列表
2. 接入 `isSecp256k1` / `isEd25519` / `RequiresDigest` / `Generate` /
   `PublicKeyFromPrivateKey` / `Sign` / `addressFor`
3. 在 `chains/<chain>.go` 实现地址编码和签名编码
4. 在 `chains/chains_test.go` 增加地址格式、可重现性、已知向量、签名验签测试
5. 更新 README 的链表和示例
6. 执行 `gofmt`、`go build ./...`、`go vet ./...`、`go test ./...`

详细规范见 [AGENTS.md](AGENTS.md)。

### 端到端调试

启动 keeper 和 client 后，至少验证：

```bash
curl http://localhost:10000/api/health -s | jq
curl http://localhost:10000/api/address/generate -X POST -d '{"chain":"ethereum"}' -s | jq
curl http://localhost:10000/api/sign -X POST -d '{"chain":"ethereum","key_id":"<id>","data":"<digest>"}' -s | jq
```

如果 10000 或 1024 端口被占用，可使用临时配置和 `ENCLAVE_TCP_ADDR` 切换端口。

## Nitro Enclave 部署

完整环境初始化见 [README_enclave.md](README_enclave.md)。

### 构建镜像

```bash
docker build -t enclave_keeper:latest -f dockerfile_keeper ./
docker build -t enclave_client:latest -f dockerfile_client ./
```

### 构建并启动 Enclave

```bash
nitro-cli build-enclave \
  --docker-uri enclave_keeper:latest \
  --output-file /tmp/enclave_keeper.eif

nitro-cli run-enclave \
  --eif-path /tmp/enclave_keeper.eif \
  --cpu-count 2 \
  --memory 3000
```

`nitro-cli describe-enclaves` 输出中的 `EnclaveCID` 即 client 使用的
`ENCLAVE_VSOCK_CID`。Linux 上 `transport.mode=auto` 会自动选择 vsock，也可以显式设置：

```bash
ENCLAVE_TRANSPORT=vsock \
ENCLAVE_VSOCK_CID=22 \
ENCLAVE_VSOCK_PORT=1024 \
  ./enclave-client -config conf/application.yml
```

## 安全模型

- 私钥只存在于 Keeper 进程内存，不写磁盘、不写数据库、不打日志
- Keeper 重启或崩溃后密钥丢失，业务侧必须自行设计密钥备份方案
- 地址生成响应不包含私钥，HTTP/gRPC 都无法导出 Keeper 内存中的私钥
- 使用 `private_key` 直接签名时，Keeper 不保存该私钥，调用方需自行安全保管
- 建议只对业务网络暴露 client 的 HTTP 端口，Keeper gRPC 端口只对 client 开放
- 建议在 Enclave 前增加白名单、限流、审计日志；生产上线前进行独立安全审计

## 已知限制

- **TON**：地址按 wallet v4r2 生成；其他钱包版本地址不同
- **Starknet**：账户地址依赖固定的 OpenZeppelin class hash 和 salt，使用其他账户实现时需调整
- **XRP**：只支持经典地址，不包含 X-address 标签
- **Cosmos**：默认 HRP 为 `cosmos`，其他 Cosmos SDK 链需重新编码
- **Bitcoin Cash**：输出 CashAddr 格式，不返回 legacy 地址
- **Ultima**：使用 UChain 主网地址前缀，其他网络需调整
- **secp256k1 链**：签名输入必须是 32 字节 digest，服务不会替你计算链特定的消息哈希

## 贡献

- 开发前阅读 [AGENTS.md](AGENTS.md)，遵守密钥安全和接口约束
- 新增/修改链实现时，同步补充已知向量测试和 README
- 提交前执行 `gofmt`、`go build ./...`、`go vet ./...`、`go test ./...`
- 不要在代码、日志、测试数据中提交真实私钥

## 许可证

本项目使用 [MIT License](LICENSE)。

## 参考资料

- [vsock in Go](https://github.com/mdlayher/vsock)
- [Nitro Enclaves CLI](https://docs.aws.amazon.com/enclaves/latest/user/nitro-enclave-cli-install.html)
- [Hello Enclave](https://docs.aws.amazon.com/enclaves/latest/user/getting-started.html)
- [aws-nitro-enclaves-samples](https://github.com/aws/aws-nitro-enclaves-samples)
- [部署 Nitro Enclave 示例环境并结合 KMS 管理私钥](https://github.com/hxhwing/Nitro-Enclave-Demo)
- [基于 Nitro Enclave 构建安全可信执行环境](https://aws.amazon.com/cn/blogs/china/build-a-secure-and-trusted-execution-environment-based-on-nitro-enclave/)
- [TON wallet contracts](https://github.com/toncenter/tonweb/blob/master/src/contract/wallet/WalletSources.md)
