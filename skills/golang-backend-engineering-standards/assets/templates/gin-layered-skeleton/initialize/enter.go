package initialize

import (
	"context"

	"gin-layered-skeleton/config"
	"gin-layered-skeleton/global"
	"gin-layered-skeleton/logger"

	"github.com/gin-gonic/gin"
)

// GlobalInit initializes global dependencies and returns the router.
func GlobalInit() (*gin.Engine, error) {
	global.Config = config.InitLoadConfig()
	log, err := logger.InitLogger(global.Config.App.Name, global.Config.Log.Level, global.Config.Log.Format)
	if err != nil {
		return nil, err
	}
	global.Log = log
	logger.Info(context.Background(), "bootstrap", "init", "GlobalInit", "configuration loaded", "env", global.Config.App.Env)
	global.DB = initDatabase()

	services := initAppServices()
	return routerInit(services), nil
}
