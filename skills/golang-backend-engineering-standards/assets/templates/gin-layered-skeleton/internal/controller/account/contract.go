package account

import (
	"context"

	"gin-layered-skeleton/internal/do"
)

// Service describes the minimal service capability required by the controller.
type Service interface {
	Get(ctx context.Context, accountNo string) (do.Account, error)
}
