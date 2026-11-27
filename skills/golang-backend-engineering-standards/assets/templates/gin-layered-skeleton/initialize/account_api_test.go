package initialize

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"gin-layered-skeleton/common/e"
	"gin-layered-skeleton/global"
	"gin-layered-skeleton/internal/do"
	"gin-layered-skeleton/internal/service"
	"gin-layered-skeleton/logger"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

type testAccounts map[string]do.Account

func (accounts testAccounts) GetByAccountNo(_ context.Context, accountNo string) (do.Account, bool, error) {
	account, found := accounts[accountNo]
	return account, found, nil
}

type accountLookup func(context.Context, string) (do.Account, error)

func (lookup accountLookup) Get(ctx context.Context, no string) (do.Account, error) {
	return lookup(ctx, no)
}

func TestAccountAPI(t *testing.T) {
	for _, tc := range []struct {
		name, query  string
		status, code int
		message      string
		data         map[string]string
	}{
		{"success", "?accountNo=A1", http.StatusOK, 0, "success", map[string]string{"accountNo": "A1", "currency": "USD", "balance": "100.00"}},
		{"missing parameter", "", http.StatusBadRequest, 400, "invalid params", nil},
		{"account not found", "?accountNo=missing", http.StatusNotFound, 404, "resource not found", nil},
		{"system error", "?accountNo=failed", http.StatusInternalServerError, 500, "internal server error", nil},
		{"unknown code", "?accountNo=unmapped", http.StatusInternalServerError, 500, "internal server error", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			lookup := accountLookup(func(_ context.Context, no string) (do.Account, error) {
				called = true
				switch no {
				case "A1":
					return do.Account{AccountNo: no, Currency: "USD", Balance: "100.00"}, nil
				case "failed":
					return do.Account{}, e.New(e.InternalServerError, "private diagnostic")
				case "unmapped":
					return do.Account{}, e.New(10001, "private diagnostic")
				case "missing":
					return do.Account{}, e.New(e.NotFound, "")
				default:
					t.Fatalf("unexpected account number %q", no)
					return do.Account{}, nil
				}
			})
			router := routerInit(&AppServices{Account: lookup})
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/v1/accounts/single"+tc.query, nil)
			router.ServeHTTP(rec, req)
			if called != (tc.query != "") {
				t.Fatalf("unexpected service invocation: called=%t", called)
			}
			var got struct {
				Code    *int
				Message string
				Data    map[string]string
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tc.status || got.Code == nil || *got.Code != tc.code || got.Message != tc.message || !reflect.DeepEqual(got.Data, tc.data) {
				t.Fatalf("unexpected response: HTTP %d, body %s", rec.Code, rec.Body.String())
			}
		})
	}
}

type unavailableAccounts struct{}

func (unavailableAccounts) GetByAccountNo(context.Context, string) (do.Account, bool, error) {
	return do.Account{}, false, fmt.Errorf("token=test-secret: %w", driver.ErrBadConn)
}

func TestAccountErrorLogs(t *testing.T) {
	core, logs := observer.New(zap.ErrorLevel)
	previous := global.Log
	global.Log = zap.New(core)
	t.Cleanup(func() { global.Log = previous })

	lookup := func(reader service.AccountReader) *httptest.ResponseRecorder {
		router := routerInit(&AppServices{Account: service.NewAccountService(reader)})
		req := httptest.NewRequest(http.MethodGet, "/api/v1/accounts/single?accountNo=A1", nil)
		req.Header.Set(logger.RequestIDHeader, "request-123")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	if rec := lookup(testAccounts{}); rec.Code != http.StatusNotFound || logs.Len() != 0 {
		t.Fatalf("missing account: HTTP %d, %d error logs", rec.Code, logs.Len())
	}
	rec := lookup(unavailableAccounts{})
	var body struct {
		Code    int
		Message string
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusInternalServerError || body.Code != 500 || body.Message != "internal server error" || strings.Contains(rec.Body.String(), "db unavailable") {
		t.Fatalf("unexpected HTTP %d: %s", rec.Code, rec.Body.String())
	}
	if logs.Len() != 1 {
		t.Fatalf("got %d error logs, want one", logs.Len())
	}
	fields := logs.All()[0].ContextMap()
	if strings.Contains(fmt.Sprint(fields)+rec.Body.String(), "test-secret") {
		t.Fatal("credential exposed")
	}
	if fields["error"] != "db unavailable" || fields["code"] != int64(500) || fields["request_id"] != "request-123" || fields["account_no"] != "A1" {
		t.Fatalf("unexpected error fields: %v", fields)
	}
}
