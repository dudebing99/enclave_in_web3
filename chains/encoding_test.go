package chains

import "testing"

func TestBase58Encode(t *testing.T) {
	cases := []struct {
		input    []byte
		expected string
	}{
		{[]byte{}, ""},
		{[]byte{0}, "1"},
		{[]byte{0, 0}, "11"},
		{[]byte{1}, "2"},
		{[]byte{0, 0, 1}, "112"},
	}
	for _, tc := range cases {
		if actual := base58Encode(tc.input); actual != tc.expected {
			t.Fatalf("base58Encode(%x) = %q, want %q", tc.input, actual, tc.expected)
		}
	}

	decoded, err := base58Decode("112")
	if err != nil {
		t.Fatal(err)
	}
	if len(decoded) != 3 || decoded[0] != 0 || decoded[1] != 0 || decoded[2] != 1 {
		t.Fatalf("base58Decode(112) = %x", decoded)
	}
}

func TestBech32Encode(t *testing.T) {
	address, err := bech32Encode("a", nil)
	if err != nil {
		t.Fatal(err)
	}
	if address != "a12uel5l" {
		t.Fatalf("bech32Encode = %q, want a12uel5l", address)
	}
}
