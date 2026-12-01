package chains

import (
	"fmt"
	"strings"
)

// CashAddr (Bitcoin Cash address format) constants.
const cashAddrCharset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

var cashAddrGenerator = [5]uint64{
	0x98f2bc8e61,
	0x79b76d99e2,
	0xf33e5fb3c4,
	0xae2eabe2a8,
	0x1e4f43e470,
}

// cashAddrEncode encodes version||hash according to the CashAddr spec.
func cashAddrEncode(prefix string, version byte, hash []byte) (string, error) {
	prefix = strings.ToLower(prefix)
	payload := append([]byte{version}, hash...)
	converted, err := convertBits(payload, 8, 5, true)
	if err != nil {
		return "", fmt.Errorf("cashaddr convert bits: %w", err)
	}

	// CashAddr checksum input: lower 5 bits of each prefix character, a
	// separator zero, the payload and eight zero checksum placeholders.
	data := make([]byte, 0, len(prefix)+1+len(converted)+8)
	for i := 0; i < len(prefix); i++ {
		data = append(data, prefix[i]&0x1f)
	}
	data = append(data, 0)
	data = append(data, converted...)
	data = append(data, 0, 0, 0, 0, 0, 0, 0, 0)

	checksum := cashAddrPolymod(data) ^ 1
	out := make([]byte, 0, len(converted)+8)
	out = append(out, converted...)
	for i := 0; i < 8; i++ {
		out = append(out, byte((checksum>>uint(5*(7-i)))&0x1f))
	}

	var builder strings.Builder
	builder.WriteString(prefix)
	builder.WriteByte(':')
	for _, value := range out {
		builder.WriteByte(cashAddrCharset[value])
	}
	return builder.String(), nil
}

func cashAddrPolymod(values []byte) uint64 {
	c := uint64(1)
	for _, value := range values {
		c0 := c >> 35
		c = ((c & 0x07ffffffff) << 5) ^ uint64(value)
		for i := 0; i < 5; i++ {
			if (c0>>uint(i))&1 == 1 {
				c ^= cashAddrGenerator[i]
			}
		}
	}
	return c
}
