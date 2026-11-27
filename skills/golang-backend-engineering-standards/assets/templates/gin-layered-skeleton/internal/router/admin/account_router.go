package admin

import (
	accountcontroller "gin-layered-skeleton/internal/controller/account"

	"github.com/gin-gonic/gin"
)

// AccountRouter registers account endpoints.
type AccountRouter struct {
	accountController *accountcontroller.Controller
}

// NewAccountRouter creates an account router.
func NewAccountRouter(accountService accountcontroller.Service) *AccountRouter {
	return &AccountRouter{
		accountController: accountcontroller.NewController(accountService),
	}
}

// InitApiRouter registers account-related internal APIs.
func (ar *AccountRouter) InitApiRouter(parent *gin.RouterGroup) {
	accounts := parent.Group("/accounts")
	{
		accounts.GET("/single", ar.accountController.Get)
	}
}
