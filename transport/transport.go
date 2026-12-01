// Package transport selects the gRPC network layer used between the enclave
// client and the enclave keeper.
//
// On macOS (and any non-Linux platform) TCP is selected automatically so the
// project can be developed locally. Inside a Nitro Enclave on Linux vsock is
// used. The selection can always be overridden with ENCLAVE_TRANSPORT=tcp or
// ENCLAVE_TRANSPORT=vsock.
package transport

import (
	"context"
	"fmt"
	"net"
	"runtime"
	"strings"

	"enclave_in_web3/config"

	"github.com/mdlayher/vsock"
	"golang.org/x/sys/unix"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	ModeAuto  = "auto"
	ModeTCP   = "tcp"
	ModeVsock = "vsock"
)

// Mode returns the resolved transport mode ("tcp" or "vsock").
//
// Resolution order:
//  1. ENCLAVE_TRANSPORT environment variable
//  2. transport.mode in the YAML configuration
//  3. automatic: TCP on non-Linux (macOS, Windows, ...), vsock on Linux
func Mode() string {
	configured := strings.ToLower(config.GetTransportConfig().Mode)
	switch configured {
	case ModeTCP:
		return ModeTCP
	case ModeVsock:
		return ModeVsock
	default:
		if runtime.GOOS == "linux" {
			return ModeVsock
		}
		return ModeTCP
	}
}

// Endpoint returns a human readable description of the active endpoint.
func Endpoint() string {
	cfg := config.GetTransportConfig()
	if Mode() == ModeTCP {
		return fmt.Sprintf("tcp://%s", cfg.TCPAddr)
	}
	return fmt.Sprintf("vsock://cid=%d,port=%d", cfg.VsockCID, cfg.VsockPort)
}

// Listen creates the keeper gRPC listener according to the active transport.
func Listen() (net.Listener, error) {
	cfg := config.GetTransportConfig()
	if Mode() == ModeTCP {
		listener, err := net.Listen("tcp", cfg.TCPAddr)
		if err != nil {
			return nil, fmt.Errorf("listen on tcp %s: %w", cfg.TCPAddr, err)
		}
		return listener, nil
	}

	listener, err := vsock.ListenContextID(unix.VMADDR_CID_ANY, cfg.VsockPort, nil)
	if err != nil {
		return nil, fmt.Errorf("listen on vsock port %d: %w", cfg.VsockPort, err)
	}
	return listener, nil
}

// DialContext opens a raw connection to the keeper using the active transport.
func DialContext(ctx context.Context) (net.Conn, error) {
	cfg := config.GetTransportConfig()
	if Mode() == ModeTCP {
		var dialer net.Dialer
		conn, err := dialer.DialContext(ctx, "tcp", cfg.TCPAddr)
		if err != nil {
			return nil, fmt.Errorf("dial tcp %s: %w", cfg.TCPAddr, err)
		}
		return conn, nil
	}

	conn, err := vsock.Dial(cfg.VsockCID, cfg.VsockPort, nil)
	if err != nil {
		return nil, fmt.Errorf("dial vsock cid=%d port=%d: %w", cfg.VsockCID, cfg.VsockPort, err)
	}
	return conn, nil
}

// DialGRPC creates a blocking gRPC client connection to the keeper.
func DialGRPC(ctx context.Context) (*grpc.ClientConn, error) {
	cfg := config.GetTransportConfig()
	options := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	if Mode() == ModeTCP {
		return grpc.DialContext(ctx, cfg.TCPAddr, append(options, grpc.WithBlock())...)
	}

	dialer := func(ctx context.Context, _ string) (net.Conn, error) {
		return DialContext(ctx)
	}
	return grpc.DialContext(
		ctx,
		"vsock",
		append(options, grpc.WithContextDialer(dialer), grpc.WithBlock())...,
	)
}
