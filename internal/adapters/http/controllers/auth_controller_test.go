package controllers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AdagaDigital/url-redirect-service/internal/domain/ports/model/response"
	"github.com/AdagaDigital/url-redirect-service/internal/domain/ports/services"
	"github.com/BrunoPolaski/go-crud/src/configuration/rest_err"
	"github.com/gin-gonic/gin"
)

type fakeAuthService struct {
	services.AuthService
}

func (fakeAuthService) RefreshToken(token string) (*response.LoginResponse, *rest_err.RestErr) {
	if token == "good" {
		return &response.LoginResponse{AccessToken: "a", RefreshToken: "r"}, nil
	}

	return nil, rest_err.NewUnauthorizedError("invalid token")
}

func TestRefreshTokenStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cases := []struct {
		name string
		body string
		want int
	}{
		{"valid", `{"refresh_token":"good"}`, http.StatusOK},
		{"rejected", `{"refresh_token":"used"}`, http.StatusUnauthorized},
		{"missing", `{}`, http.StatusBadRequest},
		{"no body", ``, http.StatusBadRequest},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := gin.New()
			r.POST("/auth/refresh", NewAuthController(fakeAuthService{}).RefreshToken)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(c.body)))

			if w.Code != c.want {
				t.Fatalf("got %d, want %d: %s", w.Code, c.want, w.Body.String())
			}
		})
	}
}
