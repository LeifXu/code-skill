package e

import (
	"net/http"
	"testing"
)

func TestUnregisteredBusinessCode(t *testing.T) {
	const code = 10001
	if got := HTTPStatus(code); got != http.StatusInternalServerError {
		t.Errorf("HTTPStatus(%d) = %d, want 500", code, got)
	}
	if got := GetMsg(code); got != GetMsg(InternalServerError) {
		t.Errorf("unexpected default message %q", got)
	}
}
