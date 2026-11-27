package main

import (
	"context"
	"fmt"
	"os"

	"gin-layered-skeleton/global"
	"gin-layered-skeleton/initialize"
	"gin-layered-skeleton/logger"
)

func main() {
	router, err := initialize.GlobalInit()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := router.Run(global.Config.Server.Address()); err != nil {
		logger.Error(context.Background(), "bootstrap", "main", "main", "server start failed", "error", logger.ErrorSummary(err))
		os.Exit(1)
	}
}
