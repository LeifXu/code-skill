package middleware

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"gin-layered-skeleton/global"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestRecoveryDoesNotAppendOrExposePanic(t *testing.T) {
	core, logs := observer.New(zap.ErrorLevel)
	previous := global.Log
	global.Log = zap.New(core)
	t.Cleanup(func() { global.Log = previous })
	router := gin.New()
	router.Use(Recovery())
	router.GET("/before", func(c *gin.Context) { panic("token=test-secret") })
	router.GET("/after", func(c *gin.Context) { c.String(202, "accepted"); panic("token=test-secret") })
	for _, tc := range []struct {
		path   string
		status int
		body   string
	}{
		{"/before", 500, `{"code":500,"message":"internal server error"}`},
		{"/after", 202, "accepted"},
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest("GET", tc.path, nil))
		if rec.Code != tc.status || rec.Body.String() != tc.body {
			t.Errorf("%s: got %d %q", tc.path, rec.Code, rec.Body.String())
		}
		entries := logs.TakeAll()
		if len(entries) != 1 || strings.Contains(fmt.Sprint(entries[0].ContextMap()), "test-secret") {
			t.Fatalf("%s: expected one sanitized panic log", tc.path)
		}
	}
}
