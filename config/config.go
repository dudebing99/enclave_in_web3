package config

import (
	"enclave_in_web3/utils"
	"flag"
	"github.com/spf13/viper"
)

var (
	config string
)

func InitConfig() {
	flag.StringVar(&config, "config", "./conf/application.yml", "")
	flag.Parse()

	viper.SetConfigFile(config)
	viper.SetConfigType("yaml")
	err := viper.ReadInConfig()
	utils.CheckError(err)
}

type VsockConfig struct {
	Cid  uint32
	Port uint32
}

var vsockConfig *VsockConfig

func GetVsockConfig() *VsockConfig {
	if vsockConfig == nil {
		vsockConfig = &VsockConfig{
			Cid:  viper.GetUint32("gateway.cid"),
			Port: viper.GetUint32("gateway.port"),
		}
	}

	return vsockConfig
}
