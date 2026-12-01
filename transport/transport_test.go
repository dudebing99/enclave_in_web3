package transport

import (
	"runtime"
	"testing"

	"enclave_in_web3/config"
)

func resetTransport(t *testing.T) {
	t.Helper()
	config.ResetTransportConfig()
	t.Cleanup(config.ResetTransportConfig)
}

func TestModeAuto(t *testing.T) {
	resetTransport(t)
	t.Setenv(config.EnvTransport, "")
	t.Setenv(config.EnvTCPAddr, "127.0.0.1:11234")

	mode := Mode()
	if runtime.GOOS == "linux" {
		if mode != ModeVsock {
			t.Fatalf("auto mode on linux = %q, want %q", mode, ModeVsock)
		}
		return
	}
	if mode != ModeTCP {
		t.Fatalf("auto mode on %s = %q, want %q", runtime.GOOS, mode, ModeTCP)
	}
}

func TestModeEnvironmentOverride(t *testing.T) {
	resetTransport(t)
	t.Setenv(config.EnvTransport, "tcp")
	if mode := Mode(); mode != ModeTCP {
		t.Fatalf("ENCLAVE_TRANSPORT=tcp resolved to %q", mode)
	}

	config.ResetTransportConfig()
	t.Setenv(config.EnvTransport, "vsock")
	if mode := Mode(); mode != ModeVsock {
		t.Fatalf("ENCLAVE_TRANSPORT=vsock resolved to %q", mode)
	}
}

func TestEndpoint(t *testing.T) {
	resetTransport(t)
	t.Setenv(config.EnvTransport, "tcp")
	t.Setenv(config.EnvTCPAddr, "127.0.0.1:11234")
	if endpoint := Endpoint(); endpoint != "tcp://127.0.0.1:11234" {
		t.Fatalf("unexpected TCP endpoint %q", endpoint)
	}

	config.ResetTransportConfig()
	t.Setenv(config.EnvTransport, "vsock")
	t.Setenv(config.EnvVsockCID, "22")
	t.Setenv(config.EnvVsockPort, "1024")
	if endpoint := Endpoint(); endpoint != "vsock://cid=22,port=1024" {
		t.Fatalf("unexpected vsock endpoint %q", endpoint)
	}
}
