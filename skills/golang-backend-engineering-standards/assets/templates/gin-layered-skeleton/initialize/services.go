package initialize

import (
	accountcontroller "gin-layered-skeleton/internal/controller/account"
	"gin-layered-skeleton/internal/service"
	"gin-layered-skeleton/internal/storage"
)

// AppServices aggregates startup-built services for router injection.
type AppServices struct {
	Account accountcontroller.Service
}

func initAppServices() *AppServices {
	persistence := storage.NewAccountStorage()
	return &AppServices{
		Account: service.NewAccountService(persistence),
	}
}
