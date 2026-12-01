## ENCLAVE IN WEB3

![GitHub Actions Status](https://github.com/dudebing99/enclave_in_web3/actions/workflows/codeql.yml/badge.svg)
![GitHub Actions Status](https://github.com/dudebing99/enclave_in_web3/actions/workflows/go.yml/badge.svg)
![GitHub Actions Status](https://github.com/dudebing99/enclave_in_web3/actions/workflows/docker-image.yml/badge.svg)

Keeper 运行在 Nitro Enclave 中，负责两件事：

1. **生成地址**：按公链生成私钥、公钥和地址，私钥只保存在 Enclave 进程内存中
2. **签名**：使用内存中的私钥（或调用方传入的临时私钥）对数据签名

Keeper 重启后内存中的密钥会全部丢失，请由上层业务系统自行保存加密后的私钥或密钥备份。

## 支持的公链

| 链 | `chain` 取值 | 别名 | 曲线 | 地址格式 | 签名输入 | 签名输出（hex） |
| --- | --- | --- | --- | --- | --- | --- |
| Algorand | `algorand` | `algo` | ed25519 | Base32(pubkey \|\| SHA-512/256 校验和)，58 字符 | 任意字节 | 64 字节 ed25519 |
| Bitcoin | `bitcoin` | `btc` | secp256k1 | P2PKH 主网，Base58Check（`1...`） | 32 字节 digest | DER 编码 ECDSA |
| Bitcoin Cash | `bitcoincash` | `bch` | secp256k1 | CashAddr P2PKH（`bitcoincash:q...`） | 32 字节 digest | DER 编码 ECDSA |
| Ethereum | `ethereum` | `eth` | secp256k1 | EIP-55 校验和地址（`0x...`） | 32 字节 digest | 65 字节 `R \|\| S \|\| V`，`V` 为 0/1 |
| Solana | `solana` | `sol` | ed25519 | Base58 公钥 | 任意字节 | 64 字节 ed25519 |
| XRP | `xrp` | `ripple` | secp256k1 | Classic Address（`r...`），Ripple Base58Check | 32 字节 digest | DER 编码 ECDSA |
| Sui | `sui` | - | ed25519 | `0x` + `blake2b-256(0x00 \|\| pubkey)` | 任意字节 | 64 字节 ed25519 |
| Aptos | `aptos` | `apt` | ed25519 | `0x` + `sha3-256(pubkey \|\| 0x00)` | 任意字节 | 64 字节 ed25519 |
| Polkadot | `polkadot` | `dot`, `polk` | sr25519 | SS58，network prefix `0`（`1...`） | 任意字节 | 64 字节 sr25519（substrate signing context） |
| Cosmos / Atom | `cosmos` | `atom` | secp256k1 | Bech32，HRP `cosmos`（`cosmos1...`） | 32 字节 digest | 64 字节 `R \|\| S` |
| Starknet | `starknet` | `stark`, `strk` | Stark curve | `0x...`，OpenZeppelin 账户合约地址（counterfactual） | 32 字节 hash（felt） | 64 字节 `r \|\| s` |
| Stellar / XLM | `stellar` | `xlm` | ed25519 | StrKey 账户地址（`G...`），56 字符 | 任意字节 | 64 字节 ed25519 |
| TON | `ton` | - | ed25519 | Wallet v4r2 用户友好地址（`UQ...`） | 任意字节 | 64 字节 ed25519 |
| TRON | `tron` | `trx` | secp256k1 | Base58Check（`T...`） | 32 字节 digest | 65 字节 `R \|\| S \|\| V`，`V` 为 27/28 |
| Ultima / UChain | `ultima` | `uc`, `uchain` | secp256k1 | Base58Check(0x0f50 \|\| hash160)（`UC...`） | 32 字节 digest | DER 编码 ECDSA |

说明：

- **secp256k1 链**（Bitcoin、Bitcoin Cash、Ethereum、XRP、Cosmos、TRON、Ultima）的
  `data` 必须是 32 字节 digest，调用方需要先按各链规则做哈希（例如 Ethereum 用
  Keccak-256，Bitcoin/Bitcoin Cash 用 double-SHA256）。
- **ed25519 / sr25519 链**（Algorand、Solana、Stellar、Sui、Aptos、TON、Polkadot）的
  `data` 是待签名的原始字节，链上需要的 intent、domain separator 等前缀由调用方自行拼接。
- **Starknet** 的 `data` 必须是 32 字节消息哈希（felt）；签名返回 `r || s`，需要拆成两个
  felt 使用。
- 私钥格式：secp256k1 为 32 字节；ed25519 为 32 字节 seed（签名时也接受 64 字节展开私钥）；
  Polkadot sr25519 为 32 字节 mini secret（也接受 64 字节 secret）；Starknet 为 32 字节
  标量（felt，必须小于 Stark 曲线阶）。
- 公钥格式：secp256k1 返回 33 字节压缩公钥；ed25519/sr25519 返回 32 字节公钥；Starknet
  返回 32 字节 Stark 公钥 x 坐标。
- Starknet 地址使用固定的 OpenZeppelin 账户 class hash
  `0x061dac032f228abef9c6626f995015233097ae253a7f72d68552db02f2971b8f`、salt `0`、
  deployer `0` 计算。若账户使用其他 class hash，请自行重新计算合约地址。
- TON 地址基于 wallet v4r2 合约的 state init 计算，输出 non-bounceable 主网地址（`UQ...`），
  原始 `0:<64 hex>` 形式可自行转换。
- Cosmos 默认使用 Cosmos Hub 的 `cosmos` HRP；其他 Cosmos 链可以复用签名逻辑，地址需要按
  对应 HRP 重新编码。
- Bitcoin Cash 输出带 `bitcoincash:` 前缀的 CashAddr；Ultima 输出 UChain 主网 `UC...` 地址。

## 架构与网络层

```text
业务服务
   │ HTTP/JSON
   ▼
enclave-client（gateway） ── gRPC ──▶ enclave-keeper（Nitro Enclave）
                                      │
                                      └── 私钥只存在于进程内存
```

gRPC 网络层支持 **TCP** 和 **vsock**：

- 在 **macOS / Windows / 其他非 Linux 平台** 上自动使用 TCP，方便本地开发调试
- 在 **Linux** 上自动使用 vsock（Nitro Enclave 生产环境）
- 任何时候都可以通过环境变量强制指定

### 传输配置

配置文件（`conf/application_client.yml`、`conf/application_keeper.yml`）：

```yaml
transport:
  # auto | tcp | vsock
  mode: auto
  # TCP 模式下 keeper 监听地址 / client 连接地址
  tcp-addr: "127.0.0.1:1024"
  # vsock 模式下的 enclave CID 和端口
  vsock-cid: 22
  vsock-port: 1024
```

环境变量优先级高于配置文件：

| 环境变量 | 说明 | 默认值 |
| --- | --- | --- |
| `ENCLAVE_TRANSPORT` | `auto`、`tcp` 或 `vsock` | `auto` |
| `ENCLAVE_TCP_ADDR` | TCP 地址，`host:port` | 配置文件中的 `transport.tcp-addr` |
| `ENCLAVE_VSOCK_CID` | client 连接 enclave 使用的 CID | `22` |
| `ENCLAVE_VSOCK_PORT` | vsock 端口 | `1024` |

本地开发（macOS 可以完全不用设置环境变量）：

```bash
# terminal 1
go run ./cmd/keeper -config conf/application_keeper.yml

# terminal 2
go run ./cmd/client -config conf/application_client.yml
```

强制使用 TCP：

```bash
ENCLAVE_TRANSPORT=tcp ENCLAVE_TCP_ADDR=127.0.0.1:1024 \
  go run ./cmd/keeper -config conf/application_keeper.yml

ENCLAVE_TRANSPORT=tcp ENCLAVE_TCP_ADDR=127.0.0.1:1024 \
  go run ./cmd/client -config conf/application_client.yml
```

在 Enclave 内使用 vsock：

```bash
ENCLAVE_TRANSPORT=vsock ENCLAVE_VSOCK_CID=22 ENCLAVE_VSOCK_PORT=1024 \
  ./enclave-client -config conf/application.yml
```

## 编译

```bash
make enclave-client
make enclave-keeper

# 或者直接编译
go build -o bin/enclave-client ./cmd/client
go build -o bin/enclave-keeper ./cmd/keeper
```

## HTTP 接口

默认监听 `0.0.0.0:10000`，请求和响应均使用 JSON。

### 健康检查

`GET /api/health` 或 `POST /api/health`

响应中的 `chains` 字段是当前 Keeper 支持的全部链名称。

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

POST 方式可以携带 `echo`：

```bash
curl http://localhost:10000/api/health -X POST -d '{"echo":"hello"}' -s | jq
```

GET 方式也可以通过查询参数传入：

```bash
curl 'http://localhost:10000/api/health?echo=hello' -s | jq
```

### 生成地址

`POST /api/address/generate`

请求参数：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `chain` | string | 是 | 链名称或别名，见上表 |
| `number` | uint32 | 否 | 生成数量，默认 1，最大 100 |
| `show_private_key` | bool | 否 | 是否返回明文私钥；生产模式（`gateway.debug=false`）禁止为 `true` |

示例：生成以太坊地址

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
      "public_key": "03...",
      "private_key": ""
    }
  ]
}
```

生产模式默认不返回私钥。本地调试时可以把 `gateway.debug` 设为 `true`，再打开
`show_private_key`：

```bash
curl http://localhost:10000/api/address/generate -X POST \
  -d '{"chain":"solana","show_private_key":true}' -s | jq
```

```json
{
  "error": {
    "code": 0,
    "msg": "ok"
  },
  "addresses": [
    {
      "key_id": "4a0b0f2d-...",
      "chain": "solana",
      "address": "F9kg4LKoCkTzHPHNBFJZEgsSoRVghq8gjQWgyTzYkRQc",
      "public_key": "d241a5266cfa583a042f7c09de46a689548b4c75b6defa4d288e41ace2c8ce81",
      "private_key": "8f...32-bytes-seed-hex"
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
| `chain` | string | 条件必填 | 链名称或别名；使用 `key_id` 时可省略，使用 `private_key` 时必填 |
| `key_id` | string | 条件必填 | `generate` 接口返回的 key id；私钥在 Keeper 内存中 |
| `private_key` | string | 条件必填 | 十六进制明文私钥，用于临时签名；优先级高于 `key_id` |
| `data` | string | 是 | 十六进制数据：secp256k1 链为 32 字节 digest，ed25519/sr25519 链为原始消息 |

响应参数：

| 字段 | 说明 |
| --- | --- |
| `signature` | 十六进制签名，编码见上表 |
| `chain` | 实际使用的链 |
| `address` | 签名私钥对应的地址 |

示例：以太坊签名（32 字节 digest）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d '{"chain":"ethereum","key_id":"5ed24411-76fc-4ea7-9887-a8f00df8f01b","data":"0x1075797ba87c4cacf7bc34c658471ba6c766993fd05150d77521d5f454e9a0cd"}' \
  -s | jq
```

```json
{
  "error": {
    "code": 0,
    "msg": "ok"
  },
  "signature": "5a5392e0454e4c68339d62193dc1393082ca03cdf30e856ea54e60931bb1595467879a130cbf3e0149c96ef31f4e4e654adb6daa67541b13cc263d798aa4e27a01",
  "chain": "ethereum",
  "address": "0x5Cd6476FF61e5d6792ca3b973ce33764faa871A0"
}
```

示例：Bitcoin 签名（返回 DER）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d '{"chain":"bitcoin","key_id":"<key_id>","data":"<32-byte-digest-hex>"}' -s | jq
```

示例：Solana / Sui / Aptos / TON / Polkadot 签名（对原始消息签名）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d '{"chain":"solana","key_id":"<key_id>","data":"68656c6c6f"}' -s | jq

curl http://localhost:10000/api/sign -X POST \
  -d '{"chain":"polkadot","key_id":"<key_id>","data":"68656c6c6f"}' -s | jq
```

示例：XRP / Cosmos / TRON 签名（32 字节 digest）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d '{"chain":"cosmos","key_id":"<key_id>","data":"<32-byte-digest-hex>"}' -s | jq
```

示例：使用临时私钥签名（不依赖 Keeper 内存中的 key）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d '{"chain":"ethereum","private_key":"<32-byte-hex>","data":"<32-byte-digest-hex>"}' -s | jq
```

> 临时私钥方式下 `chain` 必须显式传入，Keeper 不会保存该私钥。

### 错误码

| code | 含义 |
| --- | --- |
| 0 | 成功 |
| 2 | Keeper 内部错误 |
| 4 | 参数错误（未知链、数据长度不合法等） |
| 5 | key_id 不存在 |
| 6 | 调用 Keeper gRPC 失败 |

错误响应示例：

```json
{
  "error": {
    "code": 5,
    "msg": "key id: b16a2659-a332-4293-9604-a8d1b3f879a3 not found"
  },
  "signature": "",
  "chain": "",
  "address": ""
}
```

HTTP 响应头包含 `Request-Id`，可以结合日志排查问题。

## gRPC 接口

`proto/core.proto`：

```proto
service EnclaveService {
  rpc Health(HealthReq) returns (HealthRsp);
  rpc GenerateAddress(GenerateAddressReq) returns (GenerateAddressRsp);
  rpc Sign(SignReq) returns (SignRsp);
}
```

| 方法 | 说明 |
| --- | --- |
| `Health` | 健康检查，返回 Keeper 支持的全部链 |
| `GenerateAddress` | 生成地址，可选返回私钥 |
| `Sign` | 使用 key_id 或临时私钥签名 |

重新生成 Go 代码：

```bash
make protocol
# 等价于：protoc --go_out=. --go-grpc_out=. ./proto/core.proto
```

## 配置说明

`conf/application_client.yml`：

```yaml
gateway:
  addr: "0.0.0.0:10000"
  debug: false
  enable-white-list: true
  white-list:
    - "127.0.0.1"
    - "::1"

transport:
  mode: auto
  tcp-addr: "127.0.0.1:1024"
  vsock-cid: 22
  vsock-port: 1024
```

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

- `gateway.debug=true` 时允许 `show_private_key=true`；生产环境请保持 `false`。
- `keeper.max-private-keys` 控制 Keeper 内存中的密钥上限，达到上限后生成地址会报错。

## Nitro Enclave 部署

参考 [README_enclave.md](README_enclave.md) 初始化 EC2 和 Nitro Enclaves CLI。

构建镜像并启动 Enclave：

```bash
docker build -t enclave_keeper:latest -f dockerfile_keeper ./
docker build -t enclave_client:latest -f dockerfile_client ./

nitro-cli build-enclave --docker-uri enclave_keeper:latest --output-file /tmp/enclave_keeper.eif
nitro-cli run-enclave --eif-path /tmp/enclave_keeper.eif --cpu-count 2 --memory 3000
```

`nitro-cli describe-enclaves` 输出中的 `EnclaveCID` 即客户端使用的
`ENCLAVE_VSOCK_CID`。生产环境在 Linux 上 `transport.mode=auto` 会自动使用 vsock，
也可以显式设置 `ENCLAVE_TRANSPORT=vsock`。

## 安全说明

- 私钥仅存在于 Keeper 进程内存，不做任何 leveldb 持久化，进程退出即丢失。
- 生产环境禁止通过 HTTP 接口返回明文私钥（`show_private_key` 会被拒绝）。
- 使用 `private_key` 直接签名时，Keeper 不会保存该私钥，调用方需自行安全保管。
- 建议在 Enclave 前面只暴露 client 的 HTTP 端口，Keeper 的 gRPC 端口只对 client 开放。

## 已知问题

- TON 地址按 wallet v4r2 合约生成；如果使用其他钱包版本，地址会不同。
- XRP 使用经典地址（classic address），不包含 X-address 标签。
- Cosmos 地址默认使用 `cosmos` HRP；其他 Cosmos SDK 链请按自己的 HRP 重新编码。

## 参考资料

- [vsock in Go](https://github.com/mdlayher/vsock)
- [Installing the Nitro Enclaves CLI on Linux](https://docs.aws.amazon.com/enclaves/latest/user/nitro-enclave-cli-install.html)
- [Hello enclave](https://docs.aws.amazon.com/enclaves/latest/user/getting-started.html)
- [aws-nitro-enclaves-samples](https://github.com/aws/aws-nitro-enclaves-samples)
- [部署一个 Nitro Enclave 示例环境，结合 KMS 实现私钥安全](https://github.com/hxhwing/Nitro-Enclave-Demo)
- [基于 Nitro Enclave 构建安全的可信执行环境](https://aws.amazon.com/cn/blogs/china/build-a-secure-and-trusted-execution-environment-based-on-nitro-enclave/)
- [kms tool](https://github.com/aws/aws-nitro-enclaves-sdk-c)
- [TON wallet contracts](https://github.com/toncenter/tonweb/blob/master/src/contract/wallet/WalletSources.md)
