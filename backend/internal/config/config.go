package config

import (
	"log"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Env  string
	HTTP struct {
		Host string
		Port string
	}
}

func MustLoad() *Config {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		log.Fatal("CONFIG_PATH is not set")
	}

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(configPath)

	if err := viper.ReadInConfig(); err != nil {
		log.Fatal("Can not find config file")
	}

	var cfg Config

	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatal("Can not unmarshall config file")
	}

	return &cfg
}
