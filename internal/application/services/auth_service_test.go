package services

import (
	"net/http"
	"os"
	"testing"

	"github.com/AdagaDigital/url-redirect-service/internal/config/logger"
	"github.com/AdagaDigital/url-redirect-service/internal/domain/entities"
	"github.com/AdagaDigital/url-redirect-service/internal/domain/ports/repositories"
	internalJwt "github.com/AdagaDigital/url-redirect-service/internal/infra/thirdparty/jwt"
	"github.com/BrunoPolaski/go-crud/src/configuration/rest_err"
	"github.com/google/uuid"
)

func TestMain(m *testing.M) {
	logger.Init()
	os.Exit(m.Run())
}

type fakeAuthRepository struct {
	repositories.AuthRepository
	tokens map[string]bool
}

func (f *fakeAuthRepository) DeleteToken(id string) *rest_err.RestErr {
	if !f.tokens[id] {
		return rest_err.NewNotFoundError("api key refresh token was not found")
	}

	delete(f.tokens, id)

	return nil
}

func (f *fakeAuthRepository) CreateToken(t entities.Token) (entities.Token, *rest_err.RestErr) {
	f.tokens[t.GetUUID()] = true

	return t, nil
}

func TestRefreshTokenRotatesAndRejectsReuse(t *testing.T) {
	t.Setenv("TOKEN_SECRET", "test-secret")

	repo := &fakeAuthRepository{tokens: map[string]bool{}}
	svc := NewAuthService(repo)

	login, restErr := svc.Login(uuid.NewString())
	if restErr != nil {
		t.Fatalf("login: %v", restErr)
	}

	refreshed, restErr := svc.RefreshToken(login.RefreshToken)
	if restErr != nil {
		t.Fatalf("first refresh: %v", restErr)
	}

	if refreshed.AccessToken == "" || refreshed.RefreshToken == "" {
		t.Fatal("expected a new token pair")
	}

	if _, restErr = svc.RefreshToken(login.RefreshToken); restErr == nil || restErr.Code != http.StatusUnauthorized {
		t.Fatalf("reuse: want 401, got %v", restErr)
	}

	if _, restErr = svc.RefreshToken(refreshed.RefreshToken); restErr != nil {
		t.Fatalf("refresh with rotated token: %v", restErr)
	}
}

func TestRefreshTokenRejectsAccessToken(t *testing.T) {
	t.Setenv("TOKEN_SECRET", "test-secret")

	svc := NewAuthService(&fakeAuthRepository{tokens: map[string]bool{}})

	access, restErr := internalJwt.NewJWTAdapter().GenerateToken(uuid.NewString(), uuid.NewString())
	if restErr != nil {
		t.Fatal(restErr)
	}

	if _, restErr = svc.RefreshToken(access); restErr == nil || restErr.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %v", restErr)
	}
}

func TestRefreshTokenMalformed(t *testing.T) {
	t.Setenv("TOKEN_SECRET", "test-secret")

	svc := NewAuthService(&fakeAuthRepository{tokens: map[string]bool{}})

	if _, restErr := svc.RefreshToken("not-a-jwt"); restErr == nil || restErr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %v", restErr)
	}
}
