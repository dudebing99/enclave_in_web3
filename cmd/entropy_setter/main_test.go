package main

import (
	"os"
	"strings"
	"testing"
)

func TestParseEntropy(t *testing.T) {
	const valid = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "plain hex", input: valid},
		{name: "upper hex", input: strings.ToUpper(valid)},
		{name: "0x prefix", input: "0x" + valid},
		{name: "0X prefix", input: "0X" + valid},
		{name: "trailing newline", input: valid + "\n"},
		{name: "surrounding whitespace", input: "  " + valid + "\t"},
		{name: "empty", input: "", wantErr: true},
		{name: "too short", input: valid[:62], wantErr: true},
		{name: "too long", input: valid + "00", wantErr: true},
		{name: "non hex", input: strings.Repeat("zz", 32), wantErr: true},
		{name: "embedded space", input: valid[:32] + " " + valid[32:], wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			entropy, err := parseEntropy([]byte(test.input))
			if test.wantErr {
				if err == nil {
					t.Fatalf("parseEntropy(%q) should fail", test.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseEntropy(%q): %v", test.input, err)
			}
			if len(entropy) != 32 {
				t.Fatalf("entropy length = %d, want 32", len(entropy))
			}
		})
	}
}

func TestReadEntropyInput(t *testing.T) {
	raw, err := readEntropyInput(strings.NewReader("0x" + strings.Repeat("ab", 32) + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	entropy, err := parseEntropy(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(entropy) != 32 {
		t.Fatalf("entropy length = %d, want 32", len(entropy))
	}
}

func TestReadEntropyInputRejectsOversizedInput(t *testing.T) {
	reader := strings.NewReader(strings.Repeat("a", maxInputBytes+1))
	if _, err := readEntropyInput(reader); err == nil {
		t.Fatal("oversized entropy input should fail")
	}
}

func TestReadEntropyStdinFromPipe(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	original := os.Stdin
	os.Stdin = reader
	defer func() {
		os.Stdin = original
		reader.Close()
	}()

	const valid = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"
	go func() {
		_, _ = writer.WriteString(valid + "\n")
		writer.Close()
	}()

	raw, err := readEntropyStdin()
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != valid+"\n" {
		t.Fatalf("read %q, want the piped entropy", raw)
	}
}
