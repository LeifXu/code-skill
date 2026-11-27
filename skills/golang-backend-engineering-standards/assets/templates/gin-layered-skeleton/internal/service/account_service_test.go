package service

import (
	"context"
	"errors"
	"testing"

	"gin-layered-skeleton/common/e"
	"gin-layered-skeleton/internal/do"
)

type failingAccountReader struct{ err error }

func (r failingAccountReader) GetByAccountNo(context.Context, string) (do.Account, bool, error) {
	return do.Account{}, false, r.err
}

func TestGetPreservesStorageError(t *testing.T) {
	cause := errors.New("db unavailable")
	accounts := NewAccountService(failingAccountReader{err: cause})
	_, err := accounts.Get(context.Background(), "A1")
	appErr, ok := e.As(err)
	if !ok || appErr.Code != e.InternalServerError || !errors.Is(err, cause) {
		t.Fatalf("expected internal error wrapping storage failure, got %v", err)
	}
}
