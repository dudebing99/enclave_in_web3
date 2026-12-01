package chains

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// TON wallet v4r2 constants.
//
// A TON address is not derived directly from the public key: it is the hash of
// the account state init. The state init contains the wallet contract code and
// the data cell (seqno, sub-wallet id, public key and an empty plugin dict).
// The values below are the well-known v4r2 code cell hash and depth.
const (
	tonV4R2CodeHashHex = "feb5ff6820e2ff0d9483e7e0d62c817d846789fb4ae580c878866d959dabd5c0"
	tonV4R2CodeDepth   = 7
	// DefaultSubWallet is the recommended v3/v4 wallet sub-wallet id for
	// workchain 0 (698983191).
	tonDefaultSubWallet uint32 = 698983191
)

var tonV4R2CodeHash = mustDecodeHex(tonV4R2CodeHashHex)

func mustDecodeHex(value string) []byte {
	decoded, err := hex.DecodeString(value)
	if err != nil {
		panic(err)
	}
	return decoded
}

// tonAddress returns a user-friendly, non-bounceable mainnet wallet v4r2
// address (starting with "UQ").
func tonAddress(publicKey []byte) (string, error) {
	raw, err := tonRawAddress(publicKey)
	if err != nil {
		return "", err
	}
	return tonUserFriendlyAddress(raw), nil
}

// tonRawAddress returns the raw "workchain:hash" representation (0:<hex>).
func tonRawAddress(publicKey []byte) (string, error) {
	if len(publicKey) != 32 {
		return "", fmt.Errorf("ton address: invalid ed25519 public key length %d", len(publicKey))
	}

	// Data cell: seqno:uint32, sub_wallet_id:uint32, public_key:bits256,
	// plugin_dict:empty HashmapE (single 0 bit). The cell representation adds
	// a completion bit after the 321 data bits.
	data := make([]byte, 41)
	binary.BigEndian.PutUint32(data[0:4], 0) // seqno
	binary.BigEndian.PutUint32(data[4:8], tonDefaultSubWallet)
	copy(data[8:40], publicKey)
	data[40] = 0x40 // 0 (empty dict) followed by the 1-bit completion tag

	dataCellHash := tonCellHash(0, 321, data, nil, nil)

	// State init cell: split_depth/empty, special/empty, code/present,
	// data/present, library/empty => 0b00110 plus the completion bit.
	stateInit := make([]byte, 0, 2+1+2+2+32+32)
	stateInit = append(stateInit, 0x02, 0x01, 0x34) // d1 = 2 refs, d2 = 1 data byte, 0b00110 + completion bit
	stateInit = append(stateInit, tonV4R2CodeDepth>>8, tonV4R2CodeDepth&0xff)
	stateInit = append(stateInit, 0x00, 0x00) // data cell depth = 0
	stateInit = append(stateInit, tonV4R2CodeHash...)
	stateInit = append(stateInit, dataCellHash...)

	sum := sha256.Sum256(stateInit)
	return "0:" + hex.EncodeToString(sum[:]), nil
}

// tonCellHash computes the representation hash of a cell. The hashed
// representation is: d1 || d2 || data || ref depths || ref hashes.
func tonCellHash(refs int, bits int, data []byte, refDepths []uint16, refHashes [][]byte) []byte {
	d1 := byte(refs)
	d2 := byte((bits+7)/8 + bits/8)

	payload := make([]byte, 0, 2+len(data)+2*len(refDepths)+32*len(refHashes))
	payload = append(payload, d1, d2)
	payload = append(payload, data...)
	for _, depth := range refDepths {
		var buf [2]byte
		binary.BigEndian.PutUint16(buf[:], depth)
		payload = append(payload, buf[:]...)
	}
	for _, refHash := range refHashes {
		payload = append(payload, refHash...)
	}

	sum := sha256.Sum256(payload)
	return sum[:]
}

// tonUserFriendlyAddress converts a raw "0:<hex>" address to the base64
// user-friendly form. Non-bounceable addresses start with "UQ".
func tonUserFriendlyAddress(raw string) string {
	parts := strings.SplitN(raw, ":", 2)
	if len(parts) != 2 {
		return raw
	}
	workchain, err := strconv.ParseInt(parts[0], 10, 8)
	if err != nil {
		return raw
	}
	address, err := hex.DecodeString(parts[1])
	if err != nil || len(address) != 32 {
		return raw
	}

	buf := make([]byte, 36)
	buf[0] = 0x51 // non-bounceable, mainnet
	buf[1] = byte(workchain)
	copy(buf[2:34], address)
	binary.BigEndian.PutUint16(buf[34:36], crc16XMODEM(buf[:34]))
	return base64.URLEncoding.EncodeToString(buf)
}

// crc16XMODEM implements CRC-16/XMODEM (poly 0x1021, init 0x0000) which is
// used by TON user-friendly address checksums.
func crc16XMODEM(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
