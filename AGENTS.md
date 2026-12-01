# AGENTS.md

本文件是面向 AI 编码代理的仓库级工作规范。开始修改前先读本文件，并与
[README.md](README.md) 中的公开接口说明保持一致。

## 1. 项目定位

`enclave_in_web3` 是一个 Go 服务对：

- `cmd/keeper`：gRPC Keeper，运行在 AWS Nitro Enclave 中，负责生成地址、在内存中保管私钥、签名
- `cmd/client`：HTTP/JSON Gateway，对外提供 `/api/*`，通过 gRPC 调用 Keeper

Keeper **没有持久化**：私钥只在进程内存中，重启即丢失。任何改动都不能破坏这一前提。

## 2. 不可破坏的约束

以下规则优先级高于普通代码风格：

1. **私钥不落盘**
   - 不进行本地密钥存储。
   - 不把私钥写入文件、日志、错误信息、trace、metrics。
2. **不恢复已删除的字段**
   - 不恢复 `hash` 字段，签名请求只接受 `data`。
   - 不恢复 `is_ephemeral`，生成的密钥始终保存在 Keeper 内存。
3. **传输层必须统一**
   - 所有 gRPC 监听和拨号必须经过 `transport/`。
   - 禁止在 `api/`、`server/`、`cmd/` 中直接 import `github.com/mdlayher/vsock`。
4. **链列表只有一个来源**
   - 支持链列表必须来自 `chains.Supported()`。
   - `HealthRsp.chains`、测试和文档不能各自维护一份硬编码列表。
5. **链名必须规范化**
   - 任何外部输入的链名都必须先经过 `chains.Normalize`。
6. **公开接口保持三个 RPC**
   - `Health`
   - `GenerateAddress`
   - `Sign`
7. **私钥不得离开 Keeper**
   - 任何接口都不得返回或记录私钥。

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
- `key_manage` 可以 import `chains`
- `api` 通过 `transport` 连接 Keeper，不直接依赖 vsock
- `server` 只做协议转换、参数校验和错误映射
- 地址编码、签名编码应留在 `chains/`，不要散落在 handler 中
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
3. 在 `chains/<chain>.go` 实现地址编码：
   - 只做编码/哈希，不访问网络
   - 输入长度和错误信息明确
4. 在 `chains/chains_test.go` 增加：
   - 地址格式断言
   - 从私钥派生地址的可重现性
   - 已知向量（有官方/规范向量时优先使用）
   - 签名验签
5. 更新 `README.md`：
   - 链表格
   - 签名输入约定
   - 地址/签名格式
   - 必要的示例
6. 如果新增的是 secp256k1 链：
   - 明确是 DER、65 字节 `R||S||V` 还是 64 字节 `R||S`
   - 不要静默复用 Ethereum 的默认分支
7. 执行完整验证：

```bash
gofmt -w $(find . -name '*.go' -not -path './vendor/*' -not -path './.gomodcache/*' -not -path './.gocache/*')
go build ./...
go vet ./...
go test ./...
```

## 8. 各链实现约定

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
- 测试应覆盖错误路径：未知链、非法密钥、非法 payload 长度、key 不存在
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
- `README.md`
- 相关测试

不要手工编辑生成文件。

## 11. 安全要求

- 永不打印私钥、seed、临时私钥
- 错误响应中不要包含私钥内容
- 生产配置保持 `gateway.debug=false`
- 地址生成响应不得包含私钥，也不得新增任何私钥导出接口
- `private_key` 临时签名路径不得把私钥写入 Keeper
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
- [ ] 没有新增持久化、日志泄露或私钥落盘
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
