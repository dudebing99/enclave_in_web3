# Enclave in Web3

![Go](https://github.com/dudebing99/enclave_in_web3/actions/workflows/go.yml/badge.svg?branch=main)
[![Dependency Graph](https://github.com/dudebing99/enclave_in_web3/actions/workflows/dependabot/update-graph/badge.svg?branch=main)](https://github.com/dudebing99/enclave_in_web3/actions/workflows/dependabot/update-graph)
![CodeQL](https://github.com/dudebing99/enclave_in_web3/actions/workflows/codeql.yml/badge.svg?branch=main)
![Docker Image](https://github.com/dudebing99/enclave_in_web3/actions/workflows/docker-image.yml/badge.svg?branch=main)

面向 Web3 场景的 **Nitro Enclave 多链 HD 密钥服务**，提供：

1. **注册 HD entropy**：接收 32 字节 BIP39 entropy，返回 `SHA-256(entropy)` 得到的 `entropy_id`
2. **通过 HD 生成地址**：根据 `entropy_id` 和派生路径生成 15 条公链的地址
3. **导出最后硬化派生公钥**：返回 BIP32 `xpub`（已包含公钥与 chain code），业务侧可自行推导非硬化子地址
4. **离线签名**：按 `chain + entropy_id + derivation_path` 即时派生私钥签名

> Keeper 不保存任何私钥，也不做任何持久化：私钥只在地址生成/签名请求期间短暂存在于内存，
> 请求结束后立即释放。进程重启后内存中的 entropy 会全部丢失。
> API 永远不会返回 entropy 或私钥。

---

## 文档分工

- `README.md`（本文）：公开接口契约，链矩阵、参数、错误码均以此为准
- [`AGENTS.md`](AGENTS.md)：开发规范与不可破坏的约束，不重复接口细节

## 目录

- [文档分工](#文档分工)
- [功能特性](#功能特性)
- [支持的公链](#支持的公链)
- [HD 派生约定](#hd-派生约定)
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

- **BIP39 助记词**：32 字节 entropy 生成 24 词助记词，再派生 64 字节 BIP39 seed
- **确定性 HD 地址**：`entropy_id + derivation_path` 确定性地生成地址
- **批量地址生成**：一次请求可提交多个 `derivation_path`，按顺序返回多个地址
- **多链统一接口**：地址生成与签名使用同一套 HTTP/gRPC 协议，通过 `chain` 区分公链
- **BIP32 公钥导出**：secp256k1 链可获取最后硬化层 `xpub`，业务服务自行派生地址
- **私钥不驻留**：Keeper 只在内存保存 BIP39 seed，签名时按 `entropy_id + derivation_path` 即时派生私钥，用完即清除
- **双网络层**：macOS/非 Linux 自动 TCP；Linux Enclave 使用 vsock；支持环境变量覆盖
- **可校验实现**：BIP32/SLIP-0010 已知向量、地址格式、签名编码均有单元测试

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
- ed25519：私钥 32 字节 seed，公钥 32 字节
- Polkadot sr25519：私钥 32 字节 mini secret，公钥 32 字节
- Starknet：私钥 32 字节标量，公钥 32 字节 x 坐标

## HD 派生约定

### entropy 与 ID

- `entropy` 必须是 **32 字节**（256 bit），请求中使用十六进制字符串（64 个 hex 字符，可带 `0x` 前缀）
- `entropy_id = hex(SHA-256(entropy_bytes))`
- `mnemonic = BIP39(entropy)`，32 字节 entropy 生成 24 词英文助记词
- `seed = PBKDF2-HMAC-SHA512(mnemonic, "mnemonic", 2048)`，得到 64 字节 BIP39 seed，passphrase 为空
- 所有 HD 派生都使用这个 BIP39 seed，而不是直接使用 entropy
- Keeper 只在内存中保存 seed；API 只返回 `entropy_id`，永远不会返回 entropy、助记词或 seed

### 派生路径

支持的路径格式：

```text
m
m/44'/60'/0'/0/0
m/44h/60H/0'/0/0
44'/60'/0'/0/0
```

规范化后统一为 `m/...`，硬化标记统一为 `'`。路径组件必须小于 `2^31`。

### 私钥派生与生命周期

Keeper 不注册、不保存任何私钥，也没有 key 列表：

- 每个地址生成或签名请求都会用 `chain + entropy_id + derivation_path` 重新派生私钥
- 私钥只在该次请求的调用栈中存在，签名完成后清零，不写入缓存或任何存储
- 相同的 `entropy_id + derivation_path + chain` 始终得到相同的地址和签名，无需先“注册”密钥
- 不同链必须使用包含对应 coin type 的 BIP44 路径，否则不同链会派生出同一个私钥

### 各曲线派生规则

| 曲线/链 | 规则 |
| --- | --- |
| secp256k1（BTC、BCH、ETH、XRP、Cosmos、TRON、Ultima） | BIP32，可包含硬化/非硬化组件 |
| ed25519（Algorand、Solana、Stellar、Sui、Aptos、TON） | SLIP-0010，**所有路径组件必须硬化** |
| Polkadot sr25519 | SLIP-0010 派生出的 32 字节 seed 作为 sr25519 mini secret，**所有组件必须硬化** |
| Starknet | SLIP-0010 派生出的 seed 映射为 Stark 标量，**所有组件必须硬化** |

### 最后硬化派生公钥

`GetLastHardenedPublicKey` 只对 **secp256k1 链**开放，返回路径中最后一个硬化节点处的
BIP32 extended public key：

- `hardened_path`：包含最后一个硬化组件的路径前缀
- `remaining_path`：剩余的非硬化路径，例如 `0/0`
- `xpub`：标准 BIP32 xpub，已包含该节点的压缩公钥和 chain code

业务服务可以使用 `xpub + remaining_path` 自行推导非硬化子公钥和地址，无需把私钥交给
应用层。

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
   ├── entropy / BIP39 seed：仅进程内存
   ├── 私钥：请求内即时派生，用完即清除
   └── HD 派生：BIP32 / SLIP-0010
```

### 组件

| 组件 | 说明 |
| --- | --- |
| `cmd/client` | HTTP 网关，对外暴露 `/api/*`，内部通过 gRPC 调用 keeper |
| `cmd/keeper` | gRPC Keeper，负责 entropy 保管、HD 派生、按需签名 |
| `cmd/entropy_setter` | 一次性 CLI，直接通过 gRPC 注册 entropy，不经过 Gateway |
| `api/` | Gin HTTP handler 与 keeper gRPC client |
| `router/` | HTTP 路由注册 |
| `server/` | gRPC 服务实现 |
| `enclave/` | BIP39 seed 内存保管与按需派生 |
| `chains/` | 地址编码、签名、BIP32/SLIP-0010 派生 |
| `transport/` | TCP/vsock 选择、监听和拨号 |
| `proto/` | gRPC 协议与生成代码 |
| `config/` | YAML 配置与环境变量覆盖 |
| `middleware/` | 日志、CORS、白名单、限流、Request-Id |

### 传输层

| 环境 | 默认传输 |
| --- | --- |
| macOS / Windows / 非 Linux | TCP |
| Linux | vsock（面向 Nitro Enclave） |

环境变量优先级高于 YAML：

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
make entropy-setter

# 构建全部并复制配置
make all
```

生成二进制默认位于 `bin/`（该目录已被 `.gitignore` 忽略）。

### 本地运行（TCP）

macOS 默认自动使用 TCP：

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

Linux 本地调试建议显式强制 TCP：

```bash
ENCLAVE_TRANSPORT=tcp ENCLAVE_TCP_ADDR=127.0.0.1:1024 \
  go run ./cmd/keeper -config conf/application_keeper.yml

ENCLAVE_TRANSPORT=tcp ENCLAVE_TCP_ADDR=127.0.0.1:1024 \
  go run ./cmd/client -config conf/application_client.yml
```

> 如果 1024 端口受权限限制，可把两端都改为 `ENCLAVE_TCP_ADDR=127.0.0.1:11024`。

### 1. 设置 entropy

推荐用 `cmd/entropy_setter` 直接与 Keeper 通信，entropy 不经过 Gateway HTTP：

```bash
# 交互式：直接运行，输入过程不回显
go run ./cmd/entropy_setter -config conf/application_setter.yml

# 非交互：管道或重定向，同样只从 stdin 读取
printf '000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f\n' \
  | go run ./cmd/entropy_setter -config conf/application_setter.yml

go run ./cmd/entropy_setter -config conf/application_setter.yml < ./entropy.txt
```

```text
entropy (64 hex chars, input hidden):
entropy id: 630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd
```

- entropy 只从 stdin 读取：交互式输入时关闭终端回显，不会出现在屏幕或终端历史中
- 非交互输入有 4 KB 上限；前后空白、行尾换行与 `0x` 前缀会被忽略
- 单次调用完成后立即退出，只把 `entropy_id` 写到 stdout
- 不接受命令行参数传 entropy，避免 `ps` / shell history 泄露
- 工具不打印、不落盘 entropy，输出与错误信息都不包含 entropy 原文

HTTP 方式仍然可用，但不建议在生产使用：

```bash
curl http://localhost:10000/api/entropy/set -X POST \
  -d "{\"entropy\":\"000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f\"}" \
  -s | jq
```

### 2. 通过 HD 生成地址

```bash
curl http://localhost:10000/api/address/generate -X POST \
  -d "{
    \"chain\": \"ethereum\",
    \"entropy_id\": \"630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd\",
    \"derivation_path\": [\"m/44'/60'/0'/0/0\", \"m/44'/60'/0'/0/1\"]
  }" -s | jq
```

`derivation_path` 是数组，响应按相同顺序返回同样数量的地址；每个地址仍由
`chain + entropy_id + derivation_path` 唯一确定。

### 3. 获取最后硬化派生公钥

适用于 secp256k1 链。以 Ethereum 路径 `m/44'/60'/0'/0/0` 为例：

```bash
curl http://localhost:10000/api/hd/last_hardened_public_key -X POST \
  -d "{
    \"chain\": \"ethereum\",
    \"entropy_id\": \"630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd\",
    \"derivation_path\": \"m/44'/60'/0'/0/0\"
  }" -s | jq
```

响应中：

- `hardened_path = "m/44'/60'/0'"`
- `remaining_path = "0/0"`
- 应用层用 `xpub + 0/0` 自行推导地址

### 4. 签名

Keeper 不保存私钥，签名时用同样的 `chain + entropy_id + derivation_path` 即时派生：

```bash
curl http://localhost:10000/api/sign -X POST \
  -d "{
    \"chain\": \"ethereum\",
    \"entropy_id\": \"630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd\",
    \"derivation_path\": \"m/44'/60'/0'/0/0\",
    \"data\": \"<32 字节 digest 的 hex>\"
  }" -s | jq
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
  enable-rate-limit: true
  rate-limit-per-second: 1000
  rate-limit-burst: 1000

transport:
  mode: auto
  tcp-addr: "127.0.0.1:1024"
  vsock-cid: 22
  vsock-port: 1024
```

### keeper 配置

`conf/application_keeper.yml`：

```yaml
transport:
  mode: auto
  tcp-addr: "0.0.0.0:1024"
  vsock-cid: 22
  vsock-port: 1024
```

> Keeper 不保存私钥，因此没有密钥数量上限配置；内存只随注册的 entropy 数量增长。

### entropy_setter 配置

`conf/application_setter.yml` 只包含 `transport` 段，供 `cmd/entropy_setter` 拨号 Keeper 使用，
不包含 Gateway 的 HTTP 配置。

### 关键配置项

| 配置 | 说明 |
| --- | --- |
| `gateway.debug` | 是否以 Gin debug 模式运行；不影响任何密钥行为 |
| `gateway.enable-white-list` | 是否启用 HTTP IP 白名单 |
| `gateway.white-list` | 允许访问 HTTP API 的 IP 列表 |
| `gateway.enable-rate-limit` | 是否启用 HTTP API 限流，默认 `true`（环境变量 `ENCLAVE_RATE_LIMIT_ENABLED` 可覆盖） |
| `gateway.rate-limit-per-second` | 每秒允许请求数，默认 `1000`（环境变量 `ENCLAVE_RATE_LIMIT_PER_SECOND` 可覆盖） |
| `gateway.rate-limit-burst` | 令牌桶突发容量，默认与 `rate-limit-per-second` 一致（环境变量 `ENCLAVE_RATE_LIMIT_BURST` 可覆盖） |
| `transport.mode` | `auto`、`tcp` 或 `vsock` |
| `transport.tcp-addr` | TCP 模式下 keeper 监听地址/client 连接地址 |
| `transport.vsock-cid` | vsock 模式下 Enclave CID |
| `transport.vsock-port` | vsock 端口 |

## HTTP API

默认监听 `0.0.0.0:10000`，请求和响应均为 JSON。

### 健康检查

`GET /api/health` 或 `POST /api/health`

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

POST 可携带 `echo`，GET 可通过 `?echo=hello` 传入。

### 设置 entropy

`POST /api/entropy/set`

请求参数：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `entropy` | string | 是 | 32 字节 entropy 的十六进制字符串，64 个 hex 字符，可带 `0x` 前缀 |

响应字段：

| 字段 | 说明 |
| --- | --- |
| `entropy_id` | `hex(SHA-256(entropy))`，后续地址生成使用 |

请求示例：

```bash
curl http://localhost:10000/api/entropy/set -X POST \
  -d "{\"entropy\":\"000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f\"}" \
  -s | jq
```

响应示例：

```json
{
  "error": {
    "code": 0,
    "msg": "ok"
  },
  "entropy_id": "630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd"
}
```

> 响应和日志中都不会出现 entropy 原文。

### 生成地址

`POST /api/address/generate`

一次请求可提交一个或多个派生路径，按顺序返回同样数量的地址。

请求参数：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `chain` | string | 是 | 链名称或别名，见[支持的公链](#支持的公链) |
| `entropy_id` | string | 是 | entropy id |
| `derivation_path` | string[] | 是 | 派生路径数组，至少一个元素，例如 `["m/44'/60'/0'/0/0","m/44'/60'/0'/0/1"]` |

响应字段：

| 字段 | 说明 |
| --- | --- |
| `addresses` | 与请求 `derivation_path` 一一对应、顺序一致的数组 |
| `addresses[].chain` | 规范化后的链名称 |
| `addresses[].address` | 链地址 |
| `addresses[].public_key` | 公钥 hex |
| `addresses[].entropy_id` | 请求使用的 entropy id |
| `addresses[].derivation_path` | 规范化后的派生路径 |

> 任一派生路径非法时整批失败，不会返回部分结果。
> 响应中不包含私钥，也不包含 entropy；私钥在本次请求内派生、用完即清除，Keeper 不会保存。

完整示例（以下请求和响应均为实际运行结果）：

```bash
curl http://localhost:10000/api/address/generate -X POST \
  -d "{
    \"chain\": \"ethereum\",
    \"entropy_id\": \"630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd\",
    \"derivation_path\": [\"m/44'/60'/0'/0/0\", \"m/44'/60'/0'/0/1\", \"m/44'/60'/0'/0/2\"]
  }" -s | jq
```

```json
{
  "error": {
    "code": 0,
    "msg": "ok"
  },
  "addresses": [
    {
      "chain": "ethereum",
      "address": "0xF9297b542BDb5DA50C364f9AE4Cbe1F3933bA40F",
      "public_key": "036fa76e9b04454619d94f15cc0ea3b9df3c5b76f077186ea59bb638095f6ecaea",
      "entropy_id": "630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd",
      "derivation_path": "m/44'/60'/0'/0/0"
    },
    {
      "chain": "ethereum",
      "address": "0xA586108FeA48130F1e9FAa634Dace29867629A39",
      "public_key": "03fa8a596bac4a1a45856a6585743a3aa2827f2d1a796f978db628644bb1ac1311",
      "entropy_id": "630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd",
      "derivation_path": "m/44'/60'/0'/0/1"
    },
    {
      "chain": "ethereum",
      "address": "0xEB118988fcF9c2B1e501C7957fBc65fcD3457220",
      "public_key": "02b7c30fbd7488f71e666771941dae770a7b3ecaeff407acd40fcb72054cc192fd",
      "entropy_id": "630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd",
      "derivation_path": "m/44'/60'/0'/0/2"
    }
  ]
}
```

说明：

- 地址只由 `chain + entropy_id + 规范化后的 derivation_path` 决定，与请求顺序无关
- 相同输入重复请求会返回相同地址，无需事先注册密钥
- 不同链请使用包含对应 coin type 的路径，避免不同链派生出同一个私钥
- 空数组、任一路径非法都会返回参数错误，且 `addresses` 为空
- 响应中不会返回私钥或 entropy

生成其他链地址：

```bash
# secp256k1：路径可以包含非硬化组件
curl http://localhost:10000/api/address/generate -X POST \
  -d "{\"chain\":\"btc\",\"entropy_id\":\"630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd\",\"derivation_path\":[\"m/44'/0'/0'/0/0\",\"m/44'/0'/0'/0/1\"]}" -s | jq

# ed25519 / Polkadot / Starknet：所有组件必须硬化
curl http://localhost:10000/api/address/generate -X POST \
  -d "{\"chain\":\"solana\",\"entropy_id\":\"630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd\",\"derivation_path\":[\"m/44'/501'/0'/0'\"]}" -s | jq

curl http://localhost:10000/api/address/generate -X POST \
  -d "{\"chain\":\"ton\",\"entropy_id\":\"630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd\",\"derivation_path\":[\"m/44'/607'/0'\"]}" -s | jq
```

> 不同链请使用包含 coin type 的路径，否则不同链会从同一个 seed 派生出相同的私钥。

### 获取最后硬化派生公钥

`POST /api/hd/last_hardened_public_key`

仅支持 secp256k1 链（Bitcoin、Bitcoin Cash、Ethereum、XRP、Cosmos、TRON、Ultima）。

请求参数：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `chain` | string | 是 | secp256k1 链名称或别名 |
| `entropy_id` | string | 是 | entropy id |
| `derivation_path` | string | 是 | 完整派生路径 |

响应字段：

| 字段 | 说明 |
| --- | --- |
| `hardened_path` | 包含最后一个硬化组件的路径前缀 |
| `remaining_path` | 剩余非硬化路径，例如 `0/0` |
| `xpub` | 标准 BIP32 extended public key，已包含公钥与 chain code |

示例：

```bash
curl http://localhost:10000/api/hd/last_hardened_public_key -X POST \
  -d "{
    \"chain\": \"ethereum\",
    \"entropy_id\": \"630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd\",
    \"derivation_path\": \"m/44'/60'/0'/0/0\"
  }" -s | jq
```

```json
{
  "error": {
    "code": 0,
    "msg": "ok"
  },
  "chain": "ethereum",
  "entropy_id": "630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd",
  "derivation_path": "m/44'/60'/0'/0/0",
  "hardened_path": "m/44'/60'/0'",
  "remaining_path": "0/0",
  "xpub": "xpub6..."
}
```

应用层可以使用 `xpub` 和 `remaining_path` 自行做非硬化公钥派生，再按链规则编码地址。

### 签名

`POST /api/sign`

Keeper 不保存私钥，也不接受调用方传入的私钥：签名密钥只能由 Keeper 用
`chain + entropy_id + derivation_path` 即时派生。

请求参数：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `chain` | string | 是 | 链名称或别名 |
| `entropy_id` | string | 是 | entropy id |
| `derivation_path` | string | 是 | 签名密钥的派生路径 |
| `data` | string | 是 | 十六进制签名数据，见各链签名输入约定 |

响应字段：

| 字段 | 说明 |
| --- | --- |
| `signature` | 十六进制签名 |

示例：Ethereum（32 字节 digest）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d "{
    \"chain\": \"ethereum\",
    \"entropy_id\": \"630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd\",
    \"derivation_path\": \"m/44'/60'/0'/0/0\",
    \"data\": \"0x1075797ba87c4cacf7bc34c658471ba6c766993fd05150d77521d5f454e9a0cd\"
  }" -s | jq
```

示例：Bitcoin（返回 DER）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d "{\"chain\":\"bitcoin\",\"entropy_id\":\"630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd\",\"derivation_path\":\"m/44'/0'/0'/0/0\",\"data\":\"<32-byte-digest-hex>\"}" -s | jq
```

示例：Solana / Sui / Aptos / TON / Polkadot（对原始消息签名）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d "{\"chain\":\"solana\",\"entropy_id\":\"630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd\",\"derivation_path\":\"m/44'/501'/0'/0'\",\"data\":\"68656c6c6f\"}" -s | jq
```

示例：XRP / Cosmos / TRON / Bitcoin Cash / Ultima（32 字节 digest）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d "{\"chain\":\"cosmos\",\"entropy_id\":\"630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd\",\"derivation_path\":\"m/44'/118'/0'/0/0\",\"data\":\"<32-byte-digest-hex>\"}" -s | jq
```

示例：Starknet（32 字节 felt 哈希）

```bash
curl http://localhost:10000/api/sign -X POST \
  -d "{\"chain\":\"starknet\",\"entropy_id\":\"630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd\",\"derivation_path\":\"m/44'/9004'/0'/0'\",\"data\":\"<32-byte-hash-hex>\"}" -s | jq
```

> 同一 `chain + entropy_id + derivation_path` 的签名与地址生成使用同一私钥；
> 每次请求都会重新派生，Keeper 不缓存、不保存私钥。

### 错误码

| code | 枚举 | 含义 |
| --- | --- | --- |
| 0 | `ERROR_CODE_OK` | 成功 |
| 1 | `ERROR_CODE_UNKNOWN` | 未知错误 |
| 2 | `ERROR_CODE_INTERNAL_ERROR` | Keeper 内部错误 |
| 3 | `ERROR_CODE_UNAUTHORIZED` | 未授权 |
| 4 | `ERROR_CODE_INVALID_PARAM` | 参数错误、路径错误、HD 派生不支持 |
| 5 | `ERROR_CODE_KEY_NOT_FOUND` | entropy_id 不存在 |
| 6 | `ERROR_CODE_CALL_GRPC_ERROR` | 调用 Keeper gRPC 失败 |

错误示例：

```json
{
  "error": {
    "code": 5,
    "msg": "entropy not found: 630dcd..."
  },
  "address": null
}
```

HTTP 响应头包含 `Request-Id`，可结合 client 日志追踪请求。触发 API 限流时返回 HTTP `429 Too Many Requests`、`Retry-After` 响应头以及 `{"error":"rate limit exceeded"}`。

## gRPC API

协议定义见 [proto/core.proto](proto/core.proto)：

```proto
service EnclaveService {
  rpc Health(HealthReq) returns (HealthRsp);
  rpc SetEntropy(SetEntropyReq) returns (SetEntropyRsp);
  rpc GenerateAddress(GenerateAddressReq) returns (GenerateAddressRsp);
  rpc GetLastHardenedPublicKey(GetLastHardenedPublicKeyReq)
      returns (GetLastHardenedPublicKeyRsp);
  rpc Sign(SignReq) returns (SignRsp);
}
```

| 方法 | 说明 |
| --- | --- |
| `Health` | 健康检查，返回 Keeper 支持的链列表 |
| `SetEntropy` | 注册 32 字节 BIP39 entropy，返回 entropy_id |
| `GenerateAddress` | 通过 entropy_id + 派生路径数组批量生成地址 |
| `GetLastHardenedPublicKey` | 返回最后硬化层 BIP32 xpub 与路径分割 |
| `Sign` | 按 `chain + entropy_id + derivation_path` 即时派生私钥签名 |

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
├── chains/         # 多链地址、签名、BIP32/SLIP-0010 派生
├── cmd/
│   ├── client/         # HTTP gateway
│   ├── entropy_setter/ # 一次性 entropy 注册工具（直连 keeper）
│   └── keeper/         # gRPC keeper
├── config/         # 配置加载
├── conf/           # YAML 配置样例
├── enclave/     # BIP39 seed 内存保管与按需派生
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

### 测试

- `chains/hd_test.go`：BIP32/SLIP-0010 官方向量、路径解析，以及 `xpub + remaining_path` 与私钥直接派生的地址逐链对比
- `enclave/keeper_test.go`、`server/server_test.go`：entropy → seed 已知向量、按需派生签名、错误路径
- 新增链或修改 HD 规则时，必须补充已知向量测试

### 新增公链

实现步骤与跨链不变量见 [AGENTS.md](AGENTS.md) 第 7 节；地址与签名格式以本文
[支持的公链](#支持的公链)表格为准。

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

- entropy、助记词和 BIP39 seed 只存在于 Keeper 进程内存，不写磁盘、不写数据库、不打日志
- 访问日志在记录 `POST /api/entropy/set` 前把 `entropy` 字段替换为 `***`；无法解析的请求体直接丢弃，避免原文泄露
- Keeper 不保存私钥：签名时按请求参数即时派生，调用返回后立即清零
- Keeper 重启或崩溃后 entropy 和 seed 丢失，业务侧必须自行设计 entropy 备份方案
- 地址生成响应不包含私钥、entropy、助记词或 seed，HTTP/gRPC 都无法导出 Keeper 内存中的秘密
- 建议只对业务网络暴露 client 的 HTTP 端口，Keeper gRPC 端口只对 client 开放
- 建议用 `cmd/entropy_setter` 直接向 Keeper 注册 entropy，避免 entropy 经过 Gateway；该工具不接受命令行传参
- 建议在 Enclave 前增加白名单、限流、审计日志；生产上线前进行独立安全审计

## 已知限制

- **HD 公钥导出**：只有 secp256k1 链支持 BIP32 公钥派生；ed25519、Polkadot、Starknet 只能通过 Keeper 派生私钥/地址
- **硬化路径**：ed25519、Polkadot、Starknet 的所有派生路径组件必须硬化
- **Polkadot HD**：使用 SLIP-0010 seed 作为 sr25519 mini secret，不使用 Substrate soft/hard junction 语法
- **Starknet HD**：使用 SLIP-0010 seed 映射为 Stark 标量，不是 EIP-2645；生产使用前请确认派生规则
- **BIP39 passphrase**：当前实现使用空 passphrase；需要 passphrase 的场景要扩展 API
- **签名即时派生**：每次签名都会从 seed 重新派生私钥，路径越深耗时越高；Keeper 不缓存私钥
- **不支持外部私钥签名**：签名接口不接受调用方提供的私钥，必须先在 Keeper 注册 entropy
- **key 无注册状态**：签名不要求先调用地址生成接口，任意合法 `chain + entropy_id + derivation_path` 都可直接签名
- **TON**：地址按 wallet v4r2 生成；其他钱包版本地址不同
- **Starknet**：账户地址依赖固定 OpenZeppelin class hash 和 salt，使用其他账户实现时需调整
- **XRP**：只支持经典地址，不包含 X-address 标签
- **Cosmos**：默认 HRP 为 `cosmos`，其他 Cosmos SDK 链需重新编码
- **Bitcoin Cash**：输出 CashAddr 格式，不返回 legacy 地址
- **Ultima**：使用 UChain 主网地址前缀，其他网络需调整
- **secp256k1 链**：签名输入必须是 32 字节 digest，服务不会替你计算链特定消息哈希

### 运维与安全限制

- **访问日志范围**：`/api/entropy/set` 的 entropy 已脱敏，但其他接口的完整请求体（含 `entropy_id`、`derivation_path`）仍会写入日志
- **无内置认证**：Keeper gRPC 依赖网络隔离（Enclave/安全组），Gateway 内置白名单与限流，但无内置用户认证机制
- **entropy 无过期与容量上限**：内存只随注册数量增长，长期运行需业务侧控制
- **单实例状态**：entropy 只存在单个 Keeper 进程内存，横向扩展需按业务分片路由

## 贡献

- 开发前阅读 [AGENTS.md](AGENTS.md)，遵守密钥安全与接口约束
- 不要在代码、日志、测试数据中提交真实 entropy 或私钥

## 许可证

本项目使用 [MIT License](LICENSE)。

## 参考资料

- [vsock in Go](https://github.com/mdlayher/vsock)
- [BIP32](https://github.com/bitcoin/bips/blob/master/bip-0032.mediawiki)
- [SLIP-0010](https://github.com/satoshilabs/slips/blob/master/slip-0010.md)
- [Nitro Enclaves CLI](https://docs.aws.amazon.com/enclaves/latest/user/nitro-enclave-cli-install.html)
- [Hello Enclave](https://docs.aws.amazon.com/enclaves/latest/user/getting-started.html)
- [aws-nitro-enclaves-samples](https://github.com/aws/aws-nitro-enclaves-samples)
- [部署 Nitro Enclave 示例环境并结合 KMS 管理私钥](https://github.com/hxhwing/Nitro-Enclave-Demo)
- [TON wallet contracts](https://github.com/toncenter/tonweb/blob/master/src/contract/wallet/WalletSources.md)
