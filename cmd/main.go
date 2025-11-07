package main

import (
	"communal-service/internal/config"
	"communal-service/internal/middleware/logger"
	"fmt"

	"go.uber.org/zap"
)

func main() {
	if cfg, err := config.LoadConfig("./config/."); err != nil {
		//fmt.Println("Failed to load config")
		logger.Logger.Error("Failed to load config", zap.String("config", err.Error()))
	} else {
		fmt.Println(cfg)
	}

}
