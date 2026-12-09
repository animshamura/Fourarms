package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/fourarms/backend/internal/db"
)

const pw = "correct-horse-battery"

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("FOURARMS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("FOURARMS_TEST_DATABASE_URL not set")
	}
	d, err := db.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(context.Background(), d); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

type env struct {
	t  *testing.T
	db *sql.DB
	h  http.Handler
}

func newEnv(t *testing.T, rate int) *env {
	d := testDB(t)
	s := NewServer(d, Config{JWTSecret: []byte("test-secret-not-for-production-0123456789"),
		PasswordIterations: 1000, AuthRatePerMinute: rate}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	return &env{t: t, db: d, h: s.Handler()}
}

func (e *env) do(method, path, token string, body any) (int, string) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rd)
	req.RemoteAddr = "10.0.0.1:1234"
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func (e *env) register(slug string) string {
	code, body := e.do("POST", "/api/v1/auth/register", "", map[string]string{
		"organization_name": strings.ToUpper(slug), "organization_slug": slug, "email": "admin@example.com",
		"full_name": "Admin", "password": pw})
	if code != 201 {
		e.t.Fatalf("register %s: %d %s", slug, code, body)
	}
	var out tokenOut
	_ = json.Unmarshal([]byte(body), &out)
	return out.AccessToken
}

func TestTenantIsolationLists(t *testing.T) {
	e := newEnv(t, 0)
	a, b := e.register("acme"), e.register("globex")
	e.do("POST", "/api/v1/departments", a, map[string]string{"name": "Finance"})
	_, la := e.do("GET", "/api/v1/departments", a, nil)
	_, lb := e.do("GET", "/api/v1/departments", b, nil)
	if !strings.Contains(la, "Finance") || strings.TrimSpace(lb) != "[]" {
		t.Fatalf("isolation broken: a=%s b=%s", la, lb)
	}
}

func TestCrossTenantDepartmentReferenceRejected(t *testing.T) {
	e := newEnv(t, 0)
	a, b := e.register("acme"), e.register("globex")
	_, body := e.do("POST", "/api/v1/departments", a, map[string]string{"name": "Finance"})
	var d department
	_ = json.Unmarshal([]byte(body), &d)
	code, _ := e.do("POST", "/api/v1/employees", b, map[string]any{"full_name": "Eve", "department_id": d.ID})
	if code != 422 {
		t.Fatalf("want 422, got %d", code)
	}
	// Database-level backstop: even raw SQL cannot link across tenants.
	var orgB string
	_ = e.db.QueryRow(`SELECT id FROM organizations WHERE slug='globex'`).Scan(&orgB)
	_, err := e.db.Exec(`INSERT INTO employees (organization_id, department_id, full_name) VALUES ($1,$2,'X')`, orgB, d.ID)
	if err == nil {
		t.Fatal("composite FK failed to block cross-tenant link")
	}
}

func TestSameDepartmentNameAcrossTenants(t *testing.T) {
	e := newEnv(t, 0)
	a, b := e.register("acme"), e.register("globex")
	for _, tok := range []string{a, b} {
		if code, _ := e.do("POST", "/api/v1/departments", tok, map[string]string{"name": "HR"}); code != 201 {
			t.Fatalf("got %d", code)
		}
	}
	if code, _ := e.do("POST", "/api/v1/departments", a, map[string]string{"name": "HR"}); code != 409 {
		t.Fatalf("duplicate in same tenant should be 409, got %d", code)
	}
}

func (e *env) memberToken() string {
	admin := e.register("acme")
	code, body := e.do("POST", "/api/v1/users", admin, map[string]string{
		"email": "bob@example.com", "full_name": "Bob", "password": "another-long-password", "role": "Member"})
	if code != 201 {
		e.t.Fatalf("create user: %d %s", code, body)
	}
	_, body = e.do("POST", "/api/v1/auth/login", "", map[string]string{
		"organization_slug": "acme", "email": "bob@example.com", "password": "another-long-password"})
	var out tokenOut
	_ = json.Unmarshal([]byte(body), &out)
	return out.AccessToken
}

func TestMemberPermissions(t *testing.T) {
	e := newEnv(t, 0)
	m := e.memberToken()
	if c, _ := e.do("GET", "/api/v1/audit-logs", m, nil); c != 403 {
		t.Fatalf("audit: %d", c)
	}
	if c, _ := e.do("POST", "/api/v1/departments", m, map[string]string{"name": "X"}); c != 403 {
		t.Fatalf("write: %d", c)
	}
	if c, _ := e.do("POST", "/api/v1/users", m, map[string]string{"email": "z@example.com", "full_name": "Z", "password": pw, "role": "Admin"}); c != 403 {
		t.Fatalf("privilege escalation not blocked: %d", c)
	}
	if c, _ := e.do("GET", "/api/v1/departments", m, nil); c != 200 {
		t.Fatalf("read: %d", c)
	}
}

func TestAuthRejections(t *testing.T) {
	e := newEnv(t, 0)
	if c, _ := e.do("GET", "/api/v1/departments", "", nil); c != 401 {
		t.Fatal(c)
	}
	if c, _ := e.do("GET", "/api/v1/me", "nope", nil); c != 401 {
		t.Fatal(c)
	}
}

func TestUniformLoginErrors(t *testing.T) {
	e := newEnv(t, 0)
	e.register("acme")
	c1, b1 := e.do("POST", "/api/v1/auth/login", "", map[string]string{"organization_slug": "acme", "email": "admin@example.com", "password": "wrong-password-1"})
	c2, b2 := e.do("POST", "/api/v1/auth/login", "", map[string]string{"organization_slug": "nope", "email": "admin@example.com", "password": "wrong-password-1"})
	if c1 != 401 || c2 != 401 || b1 != b2 {
		t.Fatalf("non-uniform: %d %q / %d %q", c1, b1, c2, b2)
	}
}

func TestNoSecretsInResponsesOrAudit(t *testing.T) {
	e := newEnv(t, 0)
	a := e.register("acme")
	for _, p := range []string{"/api/v1/me", "/api/v1/audit-logs", "/api/v1/me/permissions"} {
		_, body := e.do("GET", p, a, nil)
		if strings.Contains(strings.ToLower(body), "password") || strings.Contains(body, "pbkdf2") {
			t.Fatalf("%s leaks credential material: %s", p, body)
		}
	}
	var n int
	_ = e.db.QueryRow(`SELECT count(*) FROM audit_logs WHERE detail::text ILIKE '%pbkdf2%' OR detail::text ILIKE '%password%'`).Scan(&n)
	if n != 0 {
		t.Fatal("audit detail contains credential material")
	}
}

func TestAuditPerTenantAndAppendOnly(t *testing.T) {
	e := newEnv(t, 0)
	a, b := e.register("acme"), e.register("globex")
	e.do("POST", "/api/v1/departments", a, map[string]string{"name": "Ops"})
	_, la := e.do("GET", "/api/v1/audit-logs", a, nil)
	_, lb := e.do("GET", "/api/v1/audit-logs", b, nil)
	if !strings.Contains(la, "department.created") || strings.Contains(lb, "department.created") {
		t.Fatal("audit scoping wrong")
	}
	if _, err := e.db.Exec(`DELETE FROM audit_logs`); err == nil {
		t.Fatal("audit_logs should be append-only")
	}
	if _, err := e.db.Exec(`UPDATE audit_logs SET action='x'`); err == nil {
		t.Fatal("audit_logs should be append-only")
	}
}

func TestValidationAndDuplicateSlug(t *testing.T) {
	e := newEnv(t, 0)
	bad := map[string]string{"organization_name": "A1", "organization_slug": "a1", "email": "x@example.com", "full_name": "X", "password": "short"}
	if c, _ := e.do("POST", "/api/v1/auth/register", "", bad); c != 422 {
		t.Fatalf("weak password: %d", c)
	}
	e.register("acme")
	dup := map[string]string{"organization_name": "Acme2", "organization_slug": "acme", "email": "y@example.com", "full_name": "Y", "password": pw}
	if c, _ := e.do("POST", "/api/v1/auth/register", "", dup); c != 409 {
		t.Fatalf("duplicate slug: %d", c)
	}
	// Unknown JSON fields are rejected.
	if c, _ := e.do("POST", "/api/v1/auth/login", "", map[string]string{"organization_slug": "acme", "email": "a@example.com", "password": "x", "is_admin": "true"}); c != 422 {
		t.Fatalf("unknown field: %d", c)
	}
}

func TestDeactivatedUserTokenStopsWorking(t *testing.T) {
	e := newEnv(t, 0)
	a := e.register("acme")
	if c, _ := e.do("GET", "/api/v1/me", a, nil); c != 200 {
		t.Fatal(c)
	}
	_, _ = e.db.Exec(`UPDATE users SET is_active=false`)
	if c, _ := e.do("GET", "/api/v1/me", a, nil); c != 401 {
		t.Fatalf("deactivated user still authorized: %d", c)
	}
}

func TestAuthRateLimit(t *testing.T) {
	e := newEnv(t, 3)
	body := map[string]string{"organization_slug": "acme", "email": "a@example.com", "password": "x"}
	var last int
	for i := 0; i < 5; i++ {
		last, _ = e.do("POST", "/api/v1/auth/login", "", body)
	}
	if last != 429 {
		t.Fatalf("expected 429, got %d", last)
	}
}
