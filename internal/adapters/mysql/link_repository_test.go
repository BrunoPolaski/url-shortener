package mysql

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/AdagaDigital/url-redirect-service/internal/domain/entities"
)

type fakeDriver struct {
	url string
	err error
}

func (d fakeDriver) Open(string) (driver.Conn, error) { return fakeConn(d), nil }

type fakeConn fakeDriver

func (c fakeConn) Prepare(string) (driver.Stmt, error) { return fakeStmt(c), nil }
func (c fakeConn) Close() error                        { return nil }
func (c fakeConn) Begin() (driver.Tx, error)           { return nil, errors.New("unused") }

type fakeStmt fakeConn

func (s fakeStmt) Close() error                               { return nil }
func (s fakeStmt) NumInput() int                              { return -1 }
func (s fakeStmt) Exec([]driver.Value) (driver.Result, error) { return nil, errors.New("unused") }
func (s fakeStmt) Query([]driver.Value) (driver.Rows, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &fakeRows{url: s.url}, nil
}

type fakeRows struct {
	url  string
	done bool
}

func (r *fakeRows) Columns() []string { return []string{"url"} }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.done || r.url == "" {
		return io.EOF
	}
	r.done = true
	dest[0] = r.url
	return nil
}

func newRepo(t *testing.T, name string, d fakeDriver) *linkRepositoryMySQL {
	t.Helper()
	sql.Register(name, d)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return &linkRepositoryMySQL{database: db}
}

func TestGetByUUIDUnknownLinkIsNotFound(t *testing.T) {
	repo := newRepo(t, "fake-empty", fakeDriver{})

	_, err := repo.GetByUUID("3f0a1c2e-0000-4000-8000-000000000000")

	if err == nil || err.Code != http.StatusNotFound || err.Message != "link not found" {
		t.Fatalf("got %+v", err)
	}
}

func TestGetByUUIDDatabaseFailureStaysInternalServerError(t *testing.T) {
	repo := newRepo(t, "fake-fail", fakeDriver{err: errors.New("connection lost")})

	_, err := repo.GetByUUID("3f0a1c2e-0000-4000-8000-000000000000")

	if err == nil || err.Code != http.StatusInternalServerError {
		t.Fatalf("got %+v", err)
	}
}

func TestGetByUUIDReturnsStoredURL(t *testing.T) {
	t.Setenv("AES_KEY", "0123456789abcdef0123456789abcdef")
	r := entities.NewRedirect("id", "https://example.com/a")
	if err := r.EncryptURL(); err != nil {
		t.Fatal(err)
	}
	repo := newRepo(t, "fake-found", fakeDriver{url: r.GetURL()})

	got, err := repo.GetByUUID("3f0a1c2e-0000-4000-8000-000000000000")

	if err != nil || got != "https://example.com/a" {
		t.Fatalf("got %q %+v", got, err)
	}
}
