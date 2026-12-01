# AGENTS.md

Guidance for AI coding agents working in this repository.

## Project overview

`enclave_in_web3` is a Go service pair for managing blockchain keys inside an
AWS Nitro Enclave:

- `cmd/keeper`: gRPC keeper. Holds private keys in memory, generates addresses
  and signs payloads for the supported chains.
- `cmd/client`: HTTP/JSON gateway. Exposes the public API and forwards requests
  to the keeper over gRPC.

The keeper has **no persistence**. Private keys live only in process memory and
are lost when the process exits.

## Repository map

| Path | Purpose |
| --- | --- |
| `chains/` | Per-chain key generation, address encoding and signing |
| `proto/` | gRPC contract and generated Go code |
| `server/` | gRPC service implementation |
| `api/` | Gin HTTP handlers and keeper gRPC client helper |
| `router/` | HTTP route registration |
| `key_manage/` | In-memory key keeper |
| `transport/` | TCP/vsock selection and gRPC connection helpers |
| `config/` | YAML/env configuration |
| `middleware/` | HTTP middleware |
| `tests/` | Cross-package tests and benchmarks |

## Prerequisites

- Go 1.23.4
- `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc` only when changing
  `proto/core.proto`

## Essential commands

```bash
# Build everything
go build ./...

# Formatting check
gofmt -l $(find . -name '*.go' -not -path './vendor/*')

# Static analysis
go vet ./...

# Run all tests
go test ./...

# Fast test loop for the core packages
go test ./chains ./server ./transport
```

Run the local TCP setup:

```bash
# terminal 1
go run ./cmd/keeper -config conf/application_keeper.yml

# terminal 2
go run ./cmd/client -config conf/application_client.yml
```

On macOS the transport defaults to TCP. To force TCP explicitly:

```bash
ENCLAVE_TRANSPORT=tcp ENCLAVE_TCP_ADDR=127.0.0.1:1024 \
  go run ./cmd/keeper -config conf/application_keeper.yml

ENCLAVE_TRANSPORT=tcp ENCLAVE_TCP_ADDR=127.0.0.1:1024 \
  go run ./cmd/client -config conf/application_client.yml
```

`go build ./...` and `go test ./...` must pass before finishing any change.

## Architecture rules

### Keep the keeper stateless

- Keys must never be logged, printed, or written to disk.

### Transport abstraction

All gRPC listeners and dialers must go through `transport/`:

- macOS / non-Linux: TCP automatically
- Linux: vsock automatically
- Override with `ENCLAVE_TRANSPORT=tcp|vsock`
- TCP address: `ENCLAVE_TCP_ADDR`
- vsock: `ENCLAVE_VSOCK_CID`, `ENCLAVE_VSOCK_PORT`

Do not import `github.com/mdlayher/vsock` from `api/`, `server/`, or `cmd/`; use
the `transport` package.

### API contract

The public gRPC service has exactly three methods:

```proto
rpc Health(HealthReq) returns (HealthRsp);
rpc GenerateAddress(GenerateAddressReq) returns (GenerateAddressRsp);
rpc Sign(SignReq) returns (SignRsp);
```

HTTP endpoints:

- `GET|POST /api/health` — returns the keeper status and `chains` list
- `POST /api/address/generate` — generate one or more addresses
- `POST /api/sign` — sign with a stored `key_id` or a raw `private_key`

Rules:

- `HealthRsp.chains` must come from `chains.Supported()`; do not hard-code it.
- Sign requests use `data` only. The removed `hash` alias must not return.
- Chain names must go through `chains.Normalize`; never compare/pass raw input.
- New HTTP/gRPC errors should use the existing `pb.Error` helpers and error
  codes.

## Adding a new chain

1. Add the canonical constant, aliases, and `supported` entry in
   `chains/chains.go`.
2. Wire the chain into:
   - `isSecp256k1`, `isEd25519`, `RequiresDigest`
   - `Generate`
   - `PublicKeyFromPrivateKey`
   - `Sign`
   - `addressFor`
3. Implement address encoding in a new `chains/<chain>.go` file. Keep encoding
   helpers pure and small.
4. Add tests in `chains/chains_test.go`:
   - address format
   - address reproducibility from the private key
   - known vector when one exists
   - sign/verify for the chain's curve
5. Update the README chain table and any example chain list.
6. Run `gofmt`, `go build ./...`, `go vet ./...`, `go test ./...`.

`chains.Supported()` is the single source of truth. The health response and
`server` tests derive from it, so no separate chain registry should be added.

## Chain-specific conventions

### Signing input

- secp256k1 chains (Bitcoin, Bitcoin Cash, Ethereum, XRP, Cosmos, TRON,
  Ultima) require a **32-byte digest**. Callers hash the message first.
- Starknet requires a **32-byte message hash** (felt).
- ed25519/sr25519 chains (Algorand, Solana, Stellar, Sui, Aptos, TON,
  Polkadot) sign the raw payload bytes.

### Signature encoding

| Chain | Encoding |
| --- | --- |
| Bitcoin, Bitcoin Cash, XRP, Ultima | DER ECDSA |
| Ethereum | 65 bytes `R \|\| S \|\| V`, `V` is 0/1 |
| TRON | 65 bytes `R \|\| S \|\| V`, `V` is 27/28 |
| Cosmos | 64 bytes `R \|\| S` |
| Algorand, Solana, Stellar, Sui, Aptos, TON | 64-byte ed25519 |
| Polkadot | 64-byte sr25519 with substrate signing context |
| Starknet | 64 bytes `r \|\| s` |

### Address formats

- Bitcoin: P2PKH mainnet Base58Check (`1...`)
- Bitcoin Cash: CashAddr P2PKH (`bitcoincash:q...`)
- Ethereum: EIP-55 checksummed (`0x...`)
- XRP: classic Ripple Base58Check (`r...`)
- Cosmos: bech32 with `cosmos` HRP (`cosmos1...`)
- TRON: Base58Check (`T...`)
- Ultima: Base58Check with UChain prefix `0x0f50` (`UC...`)
- Algorand: Base32 of pubkey plus SHA-512/256 checksum (58 chars)
- Stellar: StrKey account ID (`G...`, 56 chars)
- Solana: Base58 pubkey
- Sui: `0x` + blake2b-256(`0x00 || pubkey`)
- Aptos: `0x` + sha3-256(pubkey || `0x00`)
- Polkadot: SS58 with network prefix 0 (`1...`)
- TON: wallet v4r2 user-friendly non-bounceable address (`UQ...`)
- Starknet: `0x` + counterfactual OpenZeppelin account address. It uses the
  fixed class hash in `chains/starknet.go`, salt `0`, and deployer `0`.

Do not change an address/signature encoding without a known-vector test.

## Proto changes

Generated files are tracked:

- `proto/core.pb.go`
- `proto/core_grpc.pb.go`

After editing `proto/core.proto`:

```bash
make protocol
# equivalent:
protoc --go_out=. --go-grpc_out=. ./proto/core.proto
```

Commit the regenerated files. Do not hand-edit generated Go code.

## Testing expectations

- Add focused unit tests for every behavior change.
- Prefer known vectors over self-roundtrips where possible.
- `tests/sign_test.go` is behind the `exclude` build tag and needs a local
  Ethereum node at `127.0.0.1:8545`; it is not part of the default test run.
- For HTTP changes, start keeper + client and exercise the endpoint with curl.
  If ports `1024`/`10000` are busy, use an alternate TCP port and a temporary
  client config with a different `gateway.addr`.
- Do not leave background servers, temporary configs, or test binaries behind.

## Code style

- Run `gofmt` on every changed Go file.
- Wrap errors with `%w` and add context (`fmt.Errorf("...: %w", err)`).
- Keep comments concise and only where they explain non-obvious behavior.
- Prefer stdlib crypto and the existing dependencies. `gnark-crypto` is used
  for the Stark curve; do not add a full chain SDK for a single encoding.
- Keep public functions documented when they are part of `chains`.

## Repository conventions

- `bin/` is ignored; do not commit build outputs.
- `version.sh` and `utils/version.go` have been removed. Do not reintroduce
  build-version generation unless explicitly requested.
- `README.md` is the public interface reference. Update it when endpoints,
  chain formats, configuration, or transport behavior change.
- `README_enclave.md` covers Nitro Enclave setup.
