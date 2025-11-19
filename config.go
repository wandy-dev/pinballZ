package main

import (
	"github.com/kirsle/configdir"
	"github.com/spf13/viper"
	"os"
)

func ConfigWriteString(key string, value string) bool {
	viper.Set(key, value)
	err := viper.WriteConfig()
	if err != nil {
		// If config file doesn't exist yet, create it
		err = viper.SafeWriteConfig()
		if err != nil {
			return false
		}
	}
	return true
}

func ConfigReadString(key string) string {
	return viper.GetString(key)
}

func ConfigInitialized() bool {
	if err := viper.ReadInConfig(); err != nil {
		if err != nil {
			return false
		} else {
			// Config file was found but another error was produced
			return false
		}
	}
	return true
}

func ConfigInitialize() bool {
	configPath := configdir.LocalConfig("gopinball")
	var err error
	_, err = os.Stat(configPath)
	if os.IsNotExist(err) {
		err = configdir.MakePath(configPath)
		if err != nil {
			return false
		}
	}

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(configPath)

	if err != nil {
			return false
	}
	return true
}
