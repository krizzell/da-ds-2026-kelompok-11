package middleware

import (
	"HKBP/internal/auth"
	"HKBP/internal/config"
	"HKBP/internal/domain"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestWorkspaceRolePermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{JWTSecret: "test-only-secret-for-role-test"}
	r := gin.New()
	r.Use(Authenticate(cfg))
	r.GET("/pusat", RequireRole(cfg, domain.RolePusatHKBP), func(c *gin.Context) { c.Status(200) })
	r.GET("/huria", RequireRole(cfg, domain.RoleHuria), func(c *gin.Context) { c.Status(200) })
	cases := []struct {
		role, id, path string
		want           int
	}{
		{"SuperAdmin", "", "/pusat", 200},
		{"PUSAT_HKBP", "", "/huria", 403},
		{"Admin", "H-1", "/huria", 200},
		{"HURIA", "H-1", "/pusat", 403},
		{"HURIA", "", "/huria", 401},
		{"other", "H-1", "/pusat", 401},
	}
	for _, tc := range cases {
		now := time.Now()
		token, err := auth.Sign(cfg.JWTSecret, auth.Claims{Email: "test@example.com", Role: tc.role, IdHuria: tc.id, IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Hour).Unix()})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s %s got %d want %d", tc.role, tc.path, w.Code, tc.want)
		}
	}
}
