package metrics_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestReadmeQuickStart exercises the HTTP handler from the exact README program.
func TestReadmeQuickStart(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(readme), "## Quick start\n")
	_, program, opened := strings.Cut(section, "```go\n")
	program, _, closed := strings.Cut(program, "\n```")
	if !ok || !opened || !closed {
		t.Fatal("missing README quick start program")
	}

	dir := t.TempDir()
	mainFile := filepath.Join(dir, "main.go")
	testFile := filepath.Join(dir, "routes_test.go")
	if err := os.WriteFile(mainFile, []byte(program), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(testFile, []byte(routeTest), 0600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if output, err := exec.CommandContext(ctx, "go", "test", mainFile, testFile).CombinedOutput(); err != nil {
		t.Fatalf("README routes: %v\n%s", err, output)
	}
}

const routeTest = `package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRoutes verifies that a request is reflected in the next scrape.
func TestRoutes(t *testing.T) {
	handler := routes()
	hello := httptest.NewRecorder()
	handler.ServeHTTP(hello, httptest.NewRequest(http.MethodGet, "/hello", nil))
	if hello.Code != http.StatusOK || hello.Body.String() != "hello" {
		t.Fatalf("/hello: got %d %q, want 200 hello", hello.Code, hello.Body.String())
	}

	scrape := httptest.NewRecorder()
	handler.ServeHTTP(scrape, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if scrape.Code != http.StatusOK || !strings.Contains(scrape.Body.String(), "\nhttp_requests_total 1\n") ||
		!strings.Contains(scrape.Body.String(), "\nhttp_request_duration_seconds_count 1\n") {
		t.Fatalf("/metrics: unexpected scrape %d\n%s", scrape.Code, scrape.Body.String())
	}
}
`
