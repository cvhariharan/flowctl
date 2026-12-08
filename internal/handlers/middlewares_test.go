package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cvhariharan/flowctl/internal/config"
	"github.com/cvhariharan/flowctl/internal/core/models"
	"github.com/labstack/echo/v4"
)

func TestEnforceTokenAccess(t *testing.T) {
	type auth struct {
		method string
		access any
	}
	readOnly := auth{"pat", models.APITokenAccessReadOnly}
	readWrite := auth{"pat", models.APITokenAccessReadWrite}

	for _, tt := range []struct {
		name   string
		auth   auth
		method string
		path   string
		want   int
	}{
		{"read-only GET", readOnly, http.MethodGet, "/api/v1/default/flows", http.StatusOK},
		{"read-only permission check", readOnly, http.MethodPost, "/api/v1/permissions/check", http.StatusOK},
		{"read-only POST", readOnly, http.MethodPost, "/api/v1/default/flows", http.StatusForbidden},
		{"read-only trigger", readOnly, http.MethodPost, "/api/v1/default/trigger/hello", http.StatusForbidden},
		{"read-only PUT", readOnly, http.MethodPut, "/api/v1/default/flows/hello", http.StatusForbidden},
		{"read-only DELETE", readOnly, http.MethodDelete, "/api/v1/default/flows/hello", http.StatusForbidden},
		{"read-only PATCH", readOnly, http.MethodPatch, "/api/v1/default/flows/hello", http.StatusForbidden},
		{"pat without access", auth{"pat", nil}, http.MethodPost, "/api/v1/default/flows", http.StatusForbidden},
		{"read-write POST", readWrite, http.MethodPost, "/api/v1/default/flows", http.StatusOK},
		{"read-write DELETE", readWrite, http.MethodDelete, "/api/v1/default/flows/hello", http.StatusOK},
		{"session POST", auth{"session", nil}, http.MethodPost, "/api/v1/default/flows", http.StatusOK},
		{"executor POST", auth{"executor", nil}, http.MethodPost, "/api/v1/default/flows", http.StatusOK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(config.Config{})
			e := echo.New()
			e.HTTPErrorHandler = h.ErrorHandler

			ok := func(c echo.Context) error { return c.NoContent(http.StatusOK) }
			api := e.Group("/api/v1", func(next echo.HandlerFunc) echo.HandlerFunc {
				return func(c echo.Context) error {
					c.Set("auth_method", tt.auth.method)
					if tt.auth.access != nil {
						c.Set("token_access", tt.auth.access)
					}
					return next(c)
				}
			}, h.EnforceTokenAccess)
			api.POST("/permissions/check", ok)
			api.GET("/:namespace/flows", ok)
			api.POST("/:namespace/flows", ok)
			api.POST("/:namespace/trigger/:flow", ok)
			api.PUT("/:namespace/flows/:flowID", ok)
			api.PATCH("/:namespace/flows/:flowID", ok)
			api.DELETE("/:namespace/flows/:flowID", ok)

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}
