package cli

import (
	"strings"
	"testing"
)

func TestEndpointURL(t *testing.T) {
	cases := map[string]string{
		":8080":          "http://localhost:8080/mcp",
		"0.0.0.0:8080":   "http://localhost:8080/mcp",
		"127.0.0.1:8077": "http://127.0.0.1:8077/mcp",
		"localhost:9000": "http://localhost:9000/mcp",
	}
	for addr, want := range cases {
		if got := endpointURL(addr); got != want {
			t.Errorf("endpointURL(%q) = %q, want %q", addr, got, want)
		}
	}
}

func TestListenAddrDefaultsToLoopback(t *testing.T) {
	cases := map[string]string{
		":8080":          "127.0.0.1:8080",
		"8080":           "127.0.0.1:8080",
		"0.0.0.0:8080":   "0.0.0.0:8080",
		"localhost:9000": "localhost:9000",
	}
	for in, want := range cases {
		if got := listenAddr(in); got != want {
			t.Errorf("listenAddr(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHTTPTokenFromEnv(t *testing.T) {
	t.Setenv("MCPIFY_HTTP_TOKEN", "from-env")
	if got := httpToken(); got != "from-env" {
		t.Fatalf("httpToken() = %q, want from-env", got)
	}
}

func TestHTTPTokenIsRandomWithoutEnv(t *testing.T) {
	t.Setenv("MCPIFY_HTTP_TOKEN", "")
	first, second := httpToken(), httpToken()
	if len(first) != 64 || first == second {
		t.Fatalf("want two different 64-char tokens, got %q and %q", first, second)
	}
}

func TestSlug(t *testing.T) {
	cases := map[string]string{
		"OmniDimension API": "omnidimension-api",
		"Petstore":          "petstore",
		"  --weird-- ":      "weird",
		"":                  "mcpify",
	}
	for in, want := range cases {
		if got := slug(in); got != want {
			t.Errorf("slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestConfigArgs(t *testing.T) {
	o := options{
		spec:     "spec.yaml",
		base:     "https://api.example.com",
		readOnly: true,
		headers:  map[string]string{"Authorization": "Bearer x"},
	}
	args := configArgs(o)
	// spec must be last; base and read-only flags must be present.
	if args[len(args)-1] != "spec.yaml" {
		t.Fatalf("spec should be last: %v", args)
	}
	joined := ""
	for _, a := range args {
		joined += a + " "
	}
	for _, want := range []string{"--base", "https://api.example.com", "--read-only", "-H", "Authorization: Bearer x"} {
		if !contains2(args, want) {
			t.Errorf("missing %q in %v", want, args)
		}
	}
	_ = joined
}

func TestConfigArgsIncludeTags(t *testing.T) {
	o := options{
		spec:    "spec.yaml",
		include: []string{"pet", "order*"},
		tags:    []string{"user"},
	}
	args := configArgs(o)
	if args[len(args)-1] != "spec.yaml" {
		t.Fatalf("spec should be last: %v", args)
	}
	for _, want := range []string{"--include", "pet", "order*", "--tag", "user"} {
		if !contains2(args, want) {
			t.Errorf("missing %q in %v", want, args)
		}
	}
}

func contains2(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}

func TestConfigArgsHeaderEnv(t *testing.T) {
	o := options{
		spec:      "spec.yaml",
		headers:   map[string]string{"Authorization": "Bearer secret", "X-Trace": "1"},
		headerEnv: map[string]string{"Authorization": "AUTH_TOKEN"},
	}
	args := configArgs(o)
	if !contains2(args, "--header-env") || !contains2(args, "Authorization=AUTH_TOKEN") {
		t.Errorf("env-sourced header should be an env reference: %v", args)
	}
	if !contains2(args, "-H") || !contains2(args, "X-Trace: 1") {
		t.Errorf("literal header should stay a -H: %v", args)
	}
	for _, a := range args {
		if strings.Contains(a, "secret") {
			t.Fatalf("secret leaked into config args: %v", args)
		}
	}
}
