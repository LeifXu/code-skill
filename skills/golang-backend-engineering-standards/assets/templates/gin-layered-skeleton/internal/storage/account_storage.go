package storage

import (
	"context"

	"gin-layered-skeleton/internal/do"
	"gin-layered-skeleton/internal/model"
)

// AccountStorage provides the example account persistence implementation.
type AccountStorage struct{}

// NewAccountStorage creates the storage implementation.
func NewAccountStorage() *AccountStorage {
	return &AccountStorage{}
}

// GetByAccountNo returns a placeholder account snapshot.
func (s *AccountStorage) GetByAccountNo(_ context.Context, accountNo string) (do.Account, bool, error) {
	if accountNo == "" {
		return do.Account{}, false, nil
	}

	record := model.Account{
		AccountNo: accountNo,
		Currency:  "USD",
		Balance:   "100.00",
	}
	return do.Account{
		AccountNo: record.AccountNo,
		Currency:  record.Currency,
		Balance:   record.Balance,
	}, true, nil
}
