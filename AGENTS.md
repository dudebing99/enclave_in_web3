# AGENTS.md

本文件是面向 AI 编码代理的仓库级工作规范。开始修改前先读本文件，并与
[README.md](README.md) 中的公开接口说明保持一致。

## 1. 项目定位

`enclave_in_web3` 是一个 Go 服务对：

- `cmd/keeper`：gRPC Keeper，运行在 AWS Nitro Enclave 中，负责注册 entropy、HD 派生地址、按需派生私钥并签名
- `cmd/client`：HTTP/JSON Gateway，对外提供 `/api/*`，通过 gRPC 调用 Keeper

Keeper **没有持久化，也不保存私钥**：只有 entropy、助记词和 BIP39 seed 留在进程内存，重启即丢失；
私钥在地址生成/签名请求内即时派生，用完即清除。任何改动都不能破坏这一前提。

## 2. 不可破坏的约束

以下规则优先级高于普通代码风格：

1. **秘密不落盘**
   - 不进行本地密钥或 entropy 存储。
   - 不把私钥、entropy、助记词、seed 写入文件、日志、错误信息、trace、metrics。
2. **不恢复已删除的字段**
   - 不恢复 `hash` 字段，签名请求只接受 `data`。
   - 不恢复 `is_ephemeral`；私钥不驻留，不允许重新引入密钥缓存。
3. **传输层必须统一**
   - 所有 gRPC 监听和拨号必须经过 `transport/`。
   - 禁止在 `api/`、`server/`、`cmd/` 中直接 import `github.com/mdlayher/vsock`。
4. **链列表只有一个来源**
   - 支持链列表必须来自 `chains.Supported()`。
   - `HealthRsp.chains`、测试和文档不能各自维护一份硬编码列表。
5. **链名必须规范化**
   - 任何外部输入的链名都必须先经过 `chains.Normalize`。
6. **公开接口保持五个 RPC**
   - `Health`
   - `SetEntropy`
   - `GenerateAddress`
   - `GetLastHardenedPublicKey`
   - `Sign`
7. **秘密不得离开 Keeper**
   - 任何接口都不得返回或记录私钥、entropy、助记词、seed。
   - `GenerateAddress` 只返回 chain、address、public_key、entropy_id、derivation_path。
8. **HD 派生规则必须稳定**
   - `entropy_id = hex(SHA-256(entropy))`
   - 修改路径规范或派生算法时必须同步更新 README 和已知向量测试。
9. **私钥不驻留**
   - Keeper 不保存私钥、不维护 key 列表；禁止恢复 `AddKey`/`Get` 之类的密钥注册或查询接口。
   - `Sign` 只能通过 `chain + entropy_id + derivation_path` 即时派生；禁止接收调用方提供的私钥。
   - 派生出的私钥必须在签名或地址生成后清零，不得写入缓存。

## 3. 环境与常用命令

要求 Go 1.23.4。修改 proto 时需要 `protoc`、`protoc-gen-go`、
`protoc-gen-go-grpc`。

```bash
# 编译
go build ./...

# 格式化（提交前必须执行）
gofmt -w $(find . -name '*.go' -not -path './vendor/*' -not -path './.gomodcache/*' -not -path './.gocache/*')

# 格式检查
gofmt -l $(find . -name '*.go' -not -path './vendor/*' -not -path './.gomodcache/*' -not -path './.gocache/*')

# 静态检查
go vet ./...

# 全量测试
go test ./...

# 核心包快速测试
go test ./chains ./server ./transport

# proto 重新生成
make protocol
```

本地运行（macOS 默认 TCP）：

```bash
go run ./cmd/keeper -config conf/application_keeper.yml
go run ./cmd/client -config conf/application_client.yml
```

Linux 本地调试 TCP：

```bash
ENCLAVE_TRANSPORT=tcp ENCLAVE_TCP_ADDR=127.0.0.1:1024 \
  go run ./cmd/keeper -config conf/application_keeper.yml

ENCLAVE_TRANSPORT=tcp ENCLAVE_TCP_ADDR=127.0.0.1:1024 \
  go run ./cmd/client -config conf/application_client.yml
```

## 4. 标准工作流

每次任务按以下顺序执行：

1. **阅读相关文件**
   - 改 API：先看 `proto/core.proto`、`server/`、`api/`、`router/`
   - 改链实现：先看 `chains/chains.go` 和目标链文件
   - 改传输：先看 `transport/transport.go`、`config/config.go`
2. **明确最小改动范围**
   - 不要顺手重构无关模块。
   - 不要为了一个编码引入完整链 SDK。
3. **实现代码**
   - 保持公开接口稳定；确需变更时同步更新 README。
   - 新行为必须有测试。
4. **本地验证**
   - `gofmt`
   - `go build ./...`
   - `go vet ./...`
   - `go test ./...`
5. **接口或行为变更时更新文档**
   - `README.md` 是公开接口参考。
   - 本文件是代理工作规范；工作流变化时同步更新。
6. **清理现场**
   - 不留下后台 keeper/client 进程。
   - 不留下临时配置、临时二进制、测试数据或本地缓存。
7. **汇报结果**
   - 说明改了什么、为什么、验证命令和结果。
   - 明确列出未完成项或已知风险。

## 5. 架构与依赖边界

```text
cmd/client
  └── router -> api -> transport -> gRPC -> cmd/keeper
                                          └── server -> key_manage -> chains

cmd/keeper
  └── server -> key_manage -> chains
```

依赖方向要求：

- `chains` 不得 import `api`、`server`、`key_manage`、`transport`
- `key_manage` 可以 import `chains`，负责 entropy/BIP39 seed 的内存保管和按需派生
- `api` 通过 `transport` 连接 Keeper，不直接依赖 vsock
- `server` 只做协议转换、参数校验和错误映射
- 地址编码、签名编码、HD 派生应留在 `chains/`，不要散落在 handler 中
- 新增公共工具前先检查 `utils/` 是否已有实现

## 6. 代码规范

- 所有 Go 文件必须 `gofmt`
- 错误使用 `%w` 包装，并补充上下文：
  `fmt.Errorf("generate %s address: %w", chain, err)`
- 注释解释“为什么”，不要重复代码字面含义
- 对外导出的 `chains` 函数保留文档注释
- 优先使用标准库和已有依赖
- Starknet 使用 `gnark-crypto`；不要为单个地址编码引入新的链 SDK
- 不手工修改生成文件：`proto/core.pb.go`、`proto/core_grpc.pb.go`
- 生成的 proto 文件会提交到仓库；修改 `core.proto` 后必须通过 `make protocol` 重新生成
- HD 相关修改必须使用 BIP32/SLIP-0010 官方向量或明确的项目规则测试

## 7. 新增公链清单

新增链时按以下顺序完成：

1. 在 `chains/chains.go` 增加：
   - 规范链名常量
   - 别名
   - `supported` 列表条目
2. 接入曲线分类和分发：
   - `isSecp256k1`
   - `isEd25519`
   - `RequiresDigest`
   - `Generate`
   - `PublicKeyFromPrivateKey`
   - `Sign`
   - `addressFor`
3. 在 `chains/hd.go` 增加该链的 HD 派生规则：
   - secp256k1 使用 BIP32
   - ed25519 使用 SLIP-0010，路径必须全硬化
   - Polkadot/Starknet 使用项目约定的 seed 映射
4. 在 `chains/<chain>.go` 实现地址编码：
   - 只做编码/哈希，不访问网络
   - 输入长度和错误信息明确
5. 在 `chains/chains_test.go` 增加：
   - 地址格式断言
   - 从私钥派生地址的可重现性
   - 已知向量（有官方/规范向量时优先使用）
   - 签名验签
   - 通过 `chains.DeriveHDPrivateKey` 的确定性测试
6. 更新 `README.md`：
   - 链表格
   - 签名输入约定
   - 地址/签名格式
   - 必要的示例
7. 如果新增的是 secp256k1 链：
   - 明确是 DER、65 字节 `R||S||V` 还是 64 字节 `R||S`
   - 不要静默复用 Ethereum 的默认分支
8. 执行完整验证：

```bash
gofmt -w $(find . -name '*.go' -not -path './vendor/*' -not -path './.gomodcache/*' -not -path './.gocache/*')
go build ./...
go vet ./...
go test ./...
```

## 8. 各链实现约定

### HD 派生

- `entropy` 固定 32 字节（64 个 hex 字符）；`entropy_id = hex(SHA-256(entropy))`
- 先由 BIP39 生成 24 词助记词，再用 PBKDF2-HMAC-SHA512 派生 64 字节 seed；HD 派生使用该 seed
- entropy、助记词、seed 都不得返回或打印
- 路径接受 `m/44'/60'/0'/0/0`、`m/44h/60H/...` 或相对路径，内部统一规范化为 `m/...`
- secp256k1：BIP32，允许硬化和非硬化组件
- ed25519：SLIP-0010，所有组件必须硬化
- Polkadot：SLIP-0010 seed 作为 sr25519 mini secret，所有组件必须硬化
- Starknet：SLIP-0010 seed 映射为 Stark 标量，所有组件必须硬化
- `GetLastHardenedPublicKey` 只支持 secp256k1，返回 BIP32 xpub、public_key、
  hardened_path、remaining_path
- 不同链必须使用 coin type 不同的路径，否则会从同一 seed 派生出相同的私钥

### 签名输入

- secp256k1 链：Bitcoin、Bitcoin Cash、Ethereum、XRP、Cosmos、TRON、Ultima
  - `data` 必须是 32 字节 digest
- Starknet：
  - `data` 必须是 32 字节消息哈希（felt）
- ed25519/sr25519 链：Algorand、Solana、Stellar、Sui、Aptos、TON、Polkadot
  - `data` 是原始消息字节

### 签名编码

- Bitcoin、Bitcoin Cash、XRP、Ultima：DER ECDSA
- Ethereum：65 字节 `R || S || V`，V 为 0/1
- TRON：65 字节 `R || S || V`，V 为 27/28
- Cosmos：64 字节 `R || S`
- Algorand、Solana、Stellar、Sui、Aptos、TON：64 字节 ed25519
- Polkadot：64 字节 sr25519，签名使用 substrate signing context
- Starknet：64 字节 `r || s`

### 地址格式

- Bitcoin：P2PKH 主网 Base58Check（`1...`）
- Bitcoin Cash：CashAddr P2PKH（`bitcoincash:q...`）
- Ethereum：EIP-55（`0x...`）
- XRP：Ripple Base58Check 经典地址（`r...`）
- Cosmos：Bech32，HRP `cosmos`（`cosmos1...`）
- TRON：Base58Check（`T...`）
- Ultima：UChain Base58Check（`UC...`），前缀 `0x0f50`
- Algorand：Base32(pubkey + SHA-512/256 校验和)
- Stellar：StrKey（`G...`），CRC16-XMODEM 小端校验和
- Solana：Base58 公钥
- Sui：`0x` + blake2b-256(`0x00 || pubkey`)
- Aptos：`0x` + sha3-256(pubkey || `0x00`)
- Polkadot：SS58，network prefix 0（`1...`）
- TON：wallet v4r2 用户友好 non-bounceable 地址（`UQ...`）
- Starknet：`0x` + counterfactual OpenZeppelin 账户地址
  - 固定 class hash 在 `chains/starknet.go`
  - salt = 0
  - deployer = 0

没有已知向量测试时，不要修改地址或签名编码。

## 9. 测试要求

- 每个行为变更都要有聚焦测试
- 优先使用官方向量、规范向量，不要只做自签自验
- 测试应覆盖错误路径：未知链、非法密钥、非法 payload 长度、key/entropy 不存在、非法路径
- HD 测试必须覆盖：entropy_id、路径规范化、确定性、硬化规则、xpub 分割、按需签名的私钥一致性
- `tests/sign_test.go` 带 `exclude` 构建标签，需要本地 Ethereum 节点
  `127.0.0.1:8545`，不属于默认测试
- HTTP 变更需要实际启动 keeper + client，并用 curl 验证
- 端口 `1024`/`10000` 被占用时：
  - 给 keeper/client 设置新的 `ENCLAVE_TCP_ADDR`
  - 给 client 临时配置不同的 `gateway.addr`
- 不提交测试过程中产生的临时文件

## 10. Proto 与 API 变更

修改 `proto/core.proto` 后：

```bash
make protocol
```

需要提交：

- `proto/core.proto`
- `proto/core.pb.go`
- `proto/core_grpc.pb.go`

同时更新：

- `server/`
- `api/`
- `router/`（如 HTTP 路径变化）
- `key_manage/`（如 entropy/HD 行为变化）
- `README.md`
- 相关测试

不要手工编辑生成文件。

## 11. 安全要求

- 永不打印私钥、BIP39 seed、助记词、entropy
- 错误响应中不要包含私钥或 entropy 内容
- 生产配置保持 `gateway.debug=false`
- 地址生成响应不得包含私钥、entropy、助记词或 seed，也不得新增任何秘密导出接口
- 签名接口不得接受调用方传入的私钥，也不得提供任何私钥导入接口
- entropy 只允许以 entropy_id 形式出现在响应和日志中
- Keeper gRPC 端口只应对 client 开放
- 新增依赖时确认不会引入不必要的网络、遥测或密钥外传能力
- 涉及密钥生命周期、签名格式、地址编码的变更，必须在汇报中明确说明风险

## 12. 完成定义（Definition of Done）

提交结果前确认：

- [ ] 改动范围符合需求，没有无关重构
- [ ] `gofmt` 已执行
- [ ] `go build ./...` 通过
- [ ] `go vet ./...` 通过
- [ ] `go test ./...` 通过
- [ ] 新增/修改行为有测试覆盖
- [ ] 公开接口变化已更新 `README.md`
- [ ] 没有新增持久化、日志泄露或私钥/entropy 落盘
- [ ] HD 变更已用 BIP32/SLIP-0010 向量或明确规则测试
- [ ] 没有遗留后台进程、临时配置、临时二进制或本地缓存
- [ ] 汇报中列出验证命令和结果

## 13. 常见陷阱

- **macOS/Linux 传输差异**：macOS 自动 TCP，Linux 自动 vsock；本地 Linux 调试要显式
  `ENCLAVE_TRANSPORT=tcp`。
- **端口冲突**：旧 keeper/client 可能占用 `1024`/`10000`；不要直接 kill 用户进程，
  用新端口和临时配置验证。
- **生成的 proto 文件被 `.gitignore` 匹配**：它们已 tracked，修改后仍需提交。
- **`tests/sign_test.go` 不是默认测试**：不要把它当作 `go test ./...` 的一部分。
- **Starknet 地址不是单纯公钥哈希**：它依赖 class hash、salt、calldata 的 Pedersen 地址公式。
- **TON 地址不是公钥直接编码**：依赖 wallet v4r2 state init。
- **BCH 地址是 CashAddr**：不要返回 legacy Base58 地址冒充。
- **Ultima 是 UChain 地址**：前缀由 `0x0f50` 决定，不是 Ethereum 地址。
- **ed25519/Polkadot/Starknet 路径必须全硬化**：非硬化组件会被 SLIP-0010 拒绝。
- **公钥导出只支持 secp256k1**：ed25519/sr25519/Starknet 没有 BIP32 公钥派生语义。
- **私钥不驻留**：签名每次从 seed 重新派生，深度越大耗时越高；不要为性能重新引入私钥缓存。
- **签名不需要先注册 key**：`Sign` 用 `chain + entropy_id + derivation_path` 直接派生，禁止依赖地址生成接口的副作用。
- **entropy 是 32 字节**：对应 64 个 hex 字符，不是 64 字节/128 hex。
- **entropy、助记词、seed 都不是可查询资源**：不要新增返回这些秘密原文的接口。
