package config

import (
	"fmt"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

type Config struct {
	DBDriver string `mapstructure:"db_driver"`
	DBSource string `mapstructure:"db_source"`
	Server   string `mapstructure:"server"`
	Port     int    `mapstructure:"port"`
}

func LoadConfig(path string) (*Config, error) {
	const op = "config.LoadConfig"
	viper.AddConfigPath(path)
	viper.SetConfigName("config")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	viper.OnConfigChange(func(in fsnotify.Event) {
		fmt.Println("Current config file changed", in.Name, in.Op, in.String())
	})
	viper.WatchConfig()

	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("Error reading config: %s : %s\n", op, err.Error())
		return nil, err
	}
	config := Config{}
	if err := viper.Unmarshal(&config); err != nil {
		fmt.Printf("Error unmarshalling config: %s : %s\n", op, err.Error())
		return nil, err
	} else {
		return &config, nil
	}
}
