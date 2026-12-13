package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRoute_Swagger(t *testing.T) {
	tests := []struct {
		name    string
		webRoot string
	}{
		{name: "default"},
		{name: "web root", webRoot: "/wot"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("WT_SWAGGER_ENABLED", "true")
			t.Setenv("WT_WEB_ROOT", tt.webRoot)
			a := configuredApp(t)

			swaggerPath := tt.webRoot + "/swagger"
			indexPath := swaggerPath + "/index.html"

			// The trailing slash is removed by the router, so both paths end up
			// on the index redirect.
			for _, requestPath := range []string{swaggerPath, swaggerPath + "/"} {
				req := httptest.NewRequest(http.MethodGet, requestPath, nil)
				rec := httptest.NewRecorder()
				a.echo.ServeHTTP(rec, req)
				assert.Equal(t, http.StatusFound, rec.Code)
				assert.Equal(t, indexPath, rec.Header().Get("Location"))
			}

			req := httptest.NewRequest(http.MethodGet, indexPath, nil)
			rec := httptest.NewRecorder()
			a.echo.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Contains(t, rec.Body.String(), "swagger-ui")

			req = httptest.NewRequest(http.MethodGet, swaggerPath+"/swagger-ui.css", nil)
			rec = httptest.NewRecorder()
			a.echo.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusOK, rec.Code)

			req = httptest.NewRequest(http.MethodGet, swaggerPath+"/doc.json", nil)
			rec = httptest.NewRecorder()
			a.echo.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Contains(t, rec.Body.String(), `"basePath": "/api/v1"`)
		})
	}
}

func TestRoute_SwaggerDisabled(t *testing.T) {
	a := configuredApp(t)

	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	// Without WT_SWAGGER_ENABLED the docs are not public; the secure catch-all
	// redirects an unauthenticated request to signout.
	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, "/user/signout", rec.Header().Get("Location"))
}
