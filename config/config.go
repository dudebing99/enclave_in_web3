package config

import (
	"flag"
	"os"
	"strconv"
	"strings"

	"enclave_in_web3/utils"

	"github.com/spf13/viper"
)

var (
	config string
)

// Environment variables that override the transport section in the YAML file.
const (
	EnvTransport = "ENCLAVE_TRANSPORT"  // auto, tcp or vsock
	EnvTCPAddr   = "ENCLAVE_TCP_ADDR"   // host:port used for TCP mode
	EnvVsockCID  = "ENCLAVE_VSOCK_CID"  // remote CID used by the client
	EnvVsockPort = "ENCLAVE_VSOCK_PORT" // vsock port used by both sides
)

func InitConfig() {
	flag.StringVar(&config, "config", "./conf/application.yml", "")
	flag.Parse()

	viper.SetConfigFile(config)
	viper.SetConfigType("yaml")
	err := viper.ReadInConfig()
	utils.CheckError(err)
}

// TransportConfig describes how the gRPC client and server communicate.
type TransportConfig struct {
	// Mode is "auto", "tcp" or "vsock".
	Mode string
	// TCPAddr is the address the keeper listens on and the client dials
	// (for example "127.0.0.1:1024").
	TCPAddr string
	// VsockCID is the enclave CID used by the client.
	VsockCID uint32
	// VsockPort is the vsock port used by both sides.
	VsockPort uint32
}

var transportConfig *TransportConfig

// GetTransportConfig returns the transport configuration. Values from the
// environment take precedence over the YAML configuration.
func GetTransportConfig() *TransportConfig {
	if transportConfig != nil {
		return transportConfig
	}

	tcpAddr := firstNonEmpty(
		os.Getenv(EnvTCPAddr),
		viper.GetString("transport.tcp-addr"),
	)
	if tcpAddr == "" {
		tcpAddr = "127.0.0.1:1024"
	}

	vsockCID := envUint32(EnvVsockCID, viper.GetUint32("transport.vsock-cid"))
	if vsockCID == 0 {
		// Backwards compatibility with the old gateway.cid key.
		vsockCID = viper.GetUint32("gateway.cid")
	}
	if vsockCID == 0 {
		vsockCID = 22
	}

	vsockPort := envUint32(EnvVsockPort, viper.GetUint32("transport.vsock-port"))
	if vsockPort == 0 {
		// Backwards compatibility with the old keeper.port / gateway.port keys.
		vsockPort = viper.GetUint32("keeper.port")
	}
	if vsockPort == 0 {
		vsockPort = viper.GetUint32("gateway.port")
	}
	if vsockPort == 0 {
		vsockPort = 1024
	}

	mode := strings.ToLower(firstNonEmpty(
		os.Getenv(EnvTransport),
		viper.GetString("transport.mode"),
	))
	if mode == "" {
		mode = "auto"
	}

	transportConfig = &TransportConfig{
		Mode:      mode,
		TCPAddr:   tcpAddr,
		VsockCID:  vsockCID,
		VsockPort: vsockPort,
	}
	return transportConfig
}

// ResetTransportConfig is only used by tests to reload configuration.
func ResetTransportConfig() {
	transportConfig = nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func envUint32(key string, fallback uint32) uint32 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseUint(value, 10, 32)
	if err != nil {
		return fallback
	}
	return uint32(parsed)
}
