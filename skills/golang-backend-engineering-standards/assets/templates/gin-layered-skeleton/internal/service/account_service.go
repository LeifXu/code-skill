package service

import (
	"context"

	"gin-layered-skeleton/common/e"
	"gin-layered-skeleton/internal/do"
)

// AccountReader supplies the account lookup required by this use case.
type AccountReader interface {
	GetByAccountNo(ctx context.Context, accountNo string) (do.Account, bool, error)
}

// AccountService resolves account snapshots for the account API.
type AccountService struct {
	accounts AccountReader
}

// NewAccountService creates the account service.
func NewAccountService(accounts AccountReader) *AccountService {
	return &AccountService{accounts: accounts}
}

// Get returns the account snapshot or a business error.
func (s *AccountService) Get(ctx context.Context, accountNo string) (do.Account, error) {
	account, found, err := s.accounts.GetByAccountNo(ctx, accountNo)
	if err != nil {
		return do.Account{}, e.Wrap(e.InternalServerError, "", err)
	}
	if !found {
		return do.Account{}, e.New(e.NotFound, "")
	}
	return account, nil
}
