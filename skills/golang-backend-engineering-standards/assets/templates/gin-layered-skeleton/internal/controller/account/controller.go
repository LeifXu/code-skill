package account

import (
	"net/http"

	"gin-layered-skeleton/common/e"
	"gin-layered-skeleton/common/retcode"
	"gin-layered-skeleton/internal/assembler"
	"gin-layered-skeleton/internal/dto"
	"gin-layered-skeleton/logger"

	"github.com/gin-gonic/gin"
)

// Controller handles account APIs.
type Controller struct {
	accountService Service
}

// NewController creates an account controller.
func NewController(accountService Service) *Controller {
	return &Controller{accountService: accountService}
}

// Get queries an account.
func (h *Controller) Get(c *gin.Context) {
	var request dto.AccountGetRequest
	if err := c.ShouldBindQuery(&request); err != nil {
		status, body := retcode.Failure(e.InvalidParams, "")
		c.JSON(status, body)
		return
	}

	account, err := h.accountService.Get(c.Request.Context(), request.AccountNo)
	if err != nil {
		cause := err
		code, message := e.InternalServerError, ""
		if appErr, ok := e.As(err); ok {
			code, message = appErr.Code, appErr.Message
			if appErr.Cause != nil {
				cause = appErr.Cause
			}
		}
		status, body := retcode.Failure(code, message)
		if status >= http.StatusInternalServerError {
			logger.Error(c.Request.Context(), "account", "controller", "Get", "query account failed", "code", code, "account_no", request.AccountNo, "error", logger.ErrorSummary(cause))
		}
		c.JSON(status, body)
		return
	}

	c.JSON(http.StatusOK, retcode.Success(assembler.AccountDOToDTO(account)))
}
