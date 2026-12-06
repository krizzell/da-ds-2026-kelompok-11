package router

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// NewKeuangan registers the new finance API only. Legacy routes are intentionally
// not registered: the operational database is no longer the legacy nested HKBP.
func NewKeuangan(handler http.Handler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Any("/api/*path", gin.WrapH(handler))
	return r
}
