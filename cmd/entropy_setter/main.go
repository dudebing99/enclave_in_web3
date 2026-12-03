// Command entropy_setter registers a BIP39 entropy with the keeper over gRPC.
//
// It exists so that operators do not have to send entropy through the public
// HTTP gateway: the entropy goes straight from this one-shot process to the
// keeper and never reaches the Gateway or its access log. The tool reads the
// entropy from stdin (with terminal echo disabled), prints only the resulting
// entropy_id, and exits.
package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"enclave_in_web3/config"
	pb "enclave_in_web3/proto"
	"enclave_in_web3/transport"

	"golang.org/x/term"
)

const (
	callTimeout = 10 * time.Second
	// maxInputBytes bounds stdin reads; a 32-byte entropy is 64 hex chars.
	maxInputBytes = 4096
)

func main() {
	config.InitConfig()

	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "entropy_setter:", err)
		os.Exit(1)
	}
}

// run reads the entropy from stdin, registers it with the keeper and prints
// entropy_id. The entropy itself is never echoed, logged or written anywhere.
func run() error {
	raw, err := readEntropyStdin()
	if err != nil {
		return err
	}
	defer clear(raw)

	entropy, err := parseEntropy(raw)
	if err != nil {
		return err
	}
	defer clear(entropy)

	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()

	conn, err := transport.DialGRPC(ctx)
	if err != nil {
		return fmt.Errorf("connect keeper (%s): %w", transport.Endpoint(), err)
	}
	defer conn.Close()

	response, err := pb.NewEnclaveServiceClient(conn).SetEntropy(ctx, &pb.SetEntropyReq{
		Entropy: hex.EncodeToString(entropy),
	})
	if err != nil {
		return fmt.Errorf("call SetEntropy: %w", err)
	}
	if code := response.GetError().GetCode(); code != pb.ErrorCode_ERROR_CODE_OK {
		return fmt.Errorf("keeper rejected entropy (code %d): %s", code, response.GetError().GetMsg())
	}
	if response.GetEntropyId() == "" {
		return errors.New("keeper returned an empty entropy id")
	}

	fmt.Println("entropy id:", response.GetEntropyId())
	return nil
}

// readEntropyStdin reads the entropy from stdin. On a terminal the input is
// read with echo disabled, so the entropy never shows up on screen or in the
// terminal scrollback; piped input is read with a size limit.
func readEntropyStdin() ([]byte, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return readEntropyInput(os.Stdin)
	}

	fmt.Fprint(os.Stderr, "entropy (64 hex chars, input hidden): ")
	defer fmt.Fprintln(os.Stderr)

	data, err := term.ReadPassword(fd)
	if err != nil {
		return nil, fmt.Errorf("read entropy: %w", err)
	}
	if len(data) > maxInputBytes {
		return nil, fmt.Errorf("entropy input exceeds %d bytes", maxInputBytes)
	}
	return data, nil
}

// readEntropyInput reads at most maxInputBytes from reader.
func readEntropyInput(reader io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, maxInputBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read entropy: %w", err)
	}
	if len(data) > maxInputBytes {
		return nil, fmt.Errorf("entropy input exceeds %d bytes", maxInputBytes)
	}
	return data, nil
}

// parseEntropy accepts 64 hex characters, optionally prefixed with 0x, with
// surrounding whitespace.
func parseEntropy(raw []byte) ([]byte, error) {
	value := strings.TrimSpace(string(raw))
	value = strings.TrimPrefix(value, "0x")
	value = strings.TrimPrefix(value, "0X")

	if len(value) != 64 {
		return nil, fmt.Errorf("entropy must be 64 hex characters (32 bytes), got %d", len(value))
	}
	entropy, err := hex.DecodeString(value)
	if err != nil {
		return nil, errors.New("entropy is not valid hex")
	}
	return entropy, nil
}
