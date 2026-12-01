package chains

import (
	"fmt"
	"strings"
)

const bech32Charset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

// bech32Encode encodes data (8-bit bytes) with the BIP-173 bech32 checksum.
// Cosmos SDK addresses use bech32, not bech32m.
func bech32Encode(hrp string, data []byte) (string, error) {
	hrp = strings.ToLower(hrp)
	converted, err := convertBits(data, 8, 5, true)
	if err != nil {
		return "", err
	}

	values := append(bech32HrpExpand(hrp), converted...)
	polymod := bech32Polymod(append(values, []byte{0, 0, 0, 0, 0, 0}...)) ^ 1

	var builder strings.Builder
	builder.WriteString(hrp)
	builder.WriteByte('1')
	for _, value := range converted {
		builder.WriteByte(bech32Charset[value])
	}
	for i := 0; i < 6; i++ {
		builder.WriteByte(bech32Charset[(polymod>>uint(5*(5-i)))&31])
	}
	return builder.String(), nil
}

func bech32HrpExpand(hrp string) []byte {
	out := make([]byte, 0, len(hrp)*2+1)
	for i := 0; i < len(hrp); i++ {
		out = append(out, hrp[i]>>5)
	}
	out = append(out, 0)
	for i := 0; i < len(hrp); i++ {
		out = append(out, hrp[i]&31)
	}
	return out
}

func bech32Polymod(values []byte) uint32 {
	generator := [5]uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}
	chk := uint32(1)
	for _, value := range values {
		top := chk >> 25
		chk = (chk&0x1ffffff)<<5 ^ uint32(value)
		for i := 0; i < 5; i++ {
			if (top>>uint(i))&1 == 1 {
				chk ^= generator[i]
			}
		}
	}
	return chk
}

// convertBits regroups bits from fromBits to toBits. When pad is true the last
// group is padded with zeroes.
func convertBits(data []byte, fromBits, toBits uint, pad bool) ([]byte, error) {
	var acc uint32
	var bits uint
	maxValue := uint32(1)<<toBits - 1
	out := make([]byte, 0, len(data)*int(fromBits)/int(toBits)+1)

	for _, value := range data {
		if uint32(value)>>fromBits != 0 {
			return nil, fmt.Errorf("invalid data range: %d", value)
		}
		acc = acc<<fromBits | uint32(value)
		bits += fromBits
		for bits >= toBits {
			bits -= toBits
			out = append(out, byte(acc>>bits&maxValue))
		}
	}
	if pad {
		if bits > 0 {
			out = append(out, byte(acc<<(toBits-bits)&maxValue))
		}
	} else if bits >= fromBits || acc<<(toBits-bits)&maxValue != 0 {
		return nil, fmt.Errorf("invalid padding")
	}
	return out, nil
}
