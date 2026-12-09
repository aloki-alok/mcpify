package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const testToken = "test-token-123"

const initializeBody = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`

func postMCP(t *testing.T, h http.Handler, headers map[string]string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/mcp", strings.NewReader(initializeBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func testHandler() http.Handler {
	srv := sdk.NewServer(&sdk.Implementation{Name: "t", Version: "0"}, nil)
	return Handler(srv, testToken, "info")
}

func TestHandlerRejectsMissingToken(t *testing.T) {
	if code := postMCP(t, testHandler(), nil); code != http.StatusUnauthorized {
		t.Fatalf("no token: got %d, want 401", code)
	}
}

func TestHandlerRejectsWrongToken(t *testing.T) {
	code := postMCP(t, testHandler(), map[string]string{"Authorization": "Bearer wrong"})
	if code != http.StatusUnauthorized {
		t.Fatalf("wrong token: got %d, want 401", code)
	}
}

func TestHandlerRejectsForeignOrigin(t *testing.T) {
	for _, origin := range []string{
		"https://evil.example",
		"null",
		"http://localhost.evil.com",
		"http://127.0.0.1.evil.com",
		"http://127.0.0.1@evil.com",
		"file://localhost",
	} {
		code := postMCP(t, testHandler(), map[string]string{
			"Authorization": "Bearer " + testToken,
			"Origin":        origin,
		})
		if code != http.StatusForbidden {
			t.Fatalf("origin %q: got %d, want 403", origin, code)
		}
	}
}

func TestHandlerAcceptsTokenFromLocalOrigin(t *testing.T) {
	for _, origin := range []string{"", "http://localhost:3000", "http://LOCALHOST:3000", "http://127.0.0.1:8080", "http://[::1]:9000"} {
		headers := map[string]string{"Authorization": "Bearer " + testToken}
		if origin != "" {
			headers["Origin"] = origin
		}
		if code := postMCP(t, testHandler(), headers); code != http.StatusOK {
			t.Fatalf("origin %q: got %d, want 200", origin, code)
		}
	}
}

func TestHandlerInfoPageNeedsNoToken(t *testing.T) {
	rec := httptest.NewRecorder()
	testHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "info" {
		t.Fatalf("info page: got %d %q", rec.Code, rec.Body.String())
	}
}
