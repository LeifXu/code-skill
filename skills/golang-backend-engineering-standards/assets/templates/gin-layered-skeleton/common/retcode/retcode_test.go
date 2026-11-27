package retcode

import (
	"net/http"
	"testing"

	"gin-layered-skeleton/common/e"
)

func TestPublicFailure(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		code, wantCode, status int
		message, wantMessage   string
	}{
		{"unknown code", 10001, 500, 500, "private diagnostic", "internal server error"},
		{"system message", e.InternalServerError, 500, 500, "private diagnostic", "internal server error"},
		{"success used as failure", e.Success, 500, 500, "unexpected", "internal server error"},
		{"public business message", e.Conflict, e.Conflict, http.StatusConflict, "order already closed", "order already closed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, body := Failure(tc.code, tc.message)
			if status != tc.status || body.Code != tc.wantCode || body.Message != tc.wantMessage {
				t.Fatalf("HTTP %d, response %+v", status, body)
			}
		})
	}
}
