package logger

import (
	"errors"
	"go.uber.org/zap"
	"strings"
	"testing"
)

func TestLoggerConfiguration(t *testing.T) {
	log, err := InitLogger("test", "debug", "console")
	if err != nil {
		t.Fatal(err)
	}
	if !log.Core().Enabled(zap.DebugLevel) {
		t.Fatal("debug logging disabled")
	}
	for _, cfg := range [][2]string{{"invalid", "json"}, {"info", "invalid"}} {
		if _, err := InitLogger("test", cfg[0], cfg[1]); err == nil {
			t.Errorf("accepted invalid settings %v", cfg)
		}
	}
}

func TestErrorSummaryOmitsUntrustedText(t *testing.T) {
	if got := ErrorSummary(errors.New("Authorization: test-secret")); strings.Contains(got, "test-secret") {
		t.Fatalf("unsafe summary %q", got)
	}
}
