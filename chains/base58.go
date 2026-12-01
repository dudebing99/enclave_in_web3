package chains

import (
	"crypto/sha256"
	"fmt"
	"math/big"
)

const bitcoinAlphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// rippleAlphabet is the base58 alphabet used by XRP (it skips different
// characters than the Bitcoin alphabet).
const rippleAlphabet = "rpshnaf39wBUDNEGHJKLM4PQRST7VWXYZ2bcdeCg65jkm8oFqi1tuvAxyz"

func base58Encode(input []byte) string {
	return base58EncodeAlphabet(input, bitcoinAlphabet)
}

func base58EncodeAlphabet(input []byte, alphabet string) string {
	x := new(big.Int).SetBytes(input)
	base := big.NewInt(58)
	zero := big.NewInt(0)
	mod := new(big.Int)

	out := make([]byte, 0, len(input)*138/100+1)
	for x.Cmp(zero) > 0 {
		x.DivMod(x, base, mod)
		out = append(out, alphabet[mod.Int64()])
	}

	// Preserve leading zero bytes.
	for _, b := range input {
		if b != 0 {
			break
		}
		out = append(out, alphabet[0])
	}

	// Reverse the result.
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return string(out)
}

func base58Decode(input string) ([]byte, error) {
	return base58DecodeAlphabet(input, bitcoinAlphabet)
}

func base58DecodeAlphabet(input, alphabet string) ([]byte, error) {
	index := make(map[byte]int, len(alphabet))
	for i := 0; i < len(alphabet); i++ {
		index[alphabet[i]] = i
	}

	x := big.NewInt(0)
	base := big.NewInt(58)
	for i := 0; i < len(input); i++ {
		digit, ok := index[input[i]]
		if !ok {
			return nil, fmt.Errorf("invalid base58 character %q", input[i])
		}
		x.Mul(x, base)
		x.Add(x, big.NewInt(int64(digit)))
	}

	decoded := x.Bytes()
	leadingZeros := 0
	for leadingZeros < len(input) && input[leadingZeros] == alphabet[0] {
		leadingZeros++
	}
	if leadingZeros == 0 {
		return decoded, nil
	}
	return append(make([]byte, leadingZeros), decoded...), nil
}

func sha256Sum(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}

func doubleSHA256(data []byte) []byte {
	return sha256Sum(sha256Sum(data))
}

// base58CheckEncode appends the first 4 bytes of double SHA-256 as checksum.
func base58CheckEncode(payload []byte) string {
	checksum := doubleSHA256(payload)[:4]
	return base58Encode(append(append([]byte{}, payload...), checksum...))
}
