package initialize

import (
	"gin-layered-skeleton/global"
	"gin-layered-skeleton/internal/router/admin"
	"gin-layered-skeleton/middleware"

	"github.com/gin-gonic/gin"
)

func routerInit(services *AppServices) *gin.Engine {
	if global.Config != nil && !global.Config.App.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	accountRouter := admin.NewAccountRouter(services.Account)

	r := gin.New()
	r.Use(middleware.RequestID(), middleware.AccessLog(), middleware.Recovery())

	apiRouter := r.Group("/api/v1")
	{
		accountRouter.InitApiRouter(apiRouter)
	}

	return r
}
