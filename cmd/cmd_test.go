// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/ghchinoy/steamer/internal/porkbun"
)

func TestNewRootCmd_SubcommandsRegistered(t *testing.T) {
	root := NewRootCmd()
	wantPaths := [][]string{
		{"add-a"},
		{"add-aaaa"},
		{"add-cname"},
		{"add-ns"},
		{"add-txt"},
		{"list-domains"},
		{"list-records"},
		{"list-tlds"},
		{"rm"},
		{"search"},
		{"tui"},
		{"version"},
		{"email", "list"},
		{"email", "add"},
		{"email", "rm"},
		{"ssl", "status"},
		{"ssl", "retrieve"},
		{"ans", "list"},
		{"ans", "get"},
		{"ans", "register"},
		{"ans", "advance"},
		{"ans", "check"},
		{"ans", "certs"},
		{"ans", "enable-dnssec"},
		{"ans", "rotate-identity"},
		{"ans", "revoke"},
		{"ans", "search"},
		{"ans", "verify-host"},
		{"ans", "verify-artifact"},
		{"ans", "verify-manifest"},
	}

	for _, path := range wantPaths {
		cmd, _, err := root.Find(path)
		if err != nil {
			t.Errorf("root.Find(%v) unexpected error: %v", path, err)
			continue
		}
		if cmd == nil || cmd == root {
			t.Errorf("root.Find(%v) = %v, want registered subcommand", path, cmd)
		}
	}
}

func TestVersionCmd(t *testing.T) {
	root := NewRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&bytes.Buffer{})
	root.SetArgs([]string{"version", "--json"})

	if err := root.ExecuteContext(t.Context()); err != nil {
		t.Fatalf("version --json unexpected error: %v", err)
	}

	var info map[string]string
	if err := json.Unmarshal(out.Bytes(), &info); err != nil {
		t.Fatalf("json.Unmarshal(version output %q) unexpected error: %v", out.String(), err)
	}
	if info["version"] == "" {
		t.Errorf("version --json output = %+v, want non-empty version field", info)
	}

	flagRoot := NewRootCmd()
	var flagOut bytes.Buffer
	flagRoot.SetOut(&flagOut)
	flagRoot.SetErr(&bytes.Buffer{})
	flagRoot.SetArgs([]string{"--version"})
	if err := flagRoot.ExecuteContext(t.Context()); err != nil {
		t.Fatalf("--version unexpected error: %v", err)
	}
	if !strings.Contains(flagOut.String(), "steamer version") {
		t.Errorf("--version output = %q, want prefix %q", flagOut.String(), "steamer version")
	}
}

func TestRootCmd_MissingExplicitConfigReturnsError(t *testing.T) {
	root := NewRootCmd()
	missingPath := filepath.Join(t.TempDir(), "does-not-exist.yaml")
	root.SetArgs([]string{"--config", missingPath, "list-domains"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})

	err := root.ExecuteContext(t.Context())
	if err == nil {
		t.Fatalf("ExecuteContext(--config %q) = nil, want error", missingPath)
	}
	if !strings.Contains(err.Error(), "reading config file") {
		t.Errorf("ExecuteContext(--config %q) error = %v, want error mentioning reading config file", missingPath, err)
	}
}

func TestAddRecordCmd_RootDomainFormattingAndJSON(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/create/example.com" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"SUCCESS","id":586562066}`))
	})

	// Root domain text output should not contain a leading dot (".example.com").
	out, _, err := executeWithMockHandler(t, handler, nil, "add-a", "example.com", "", "192.0.2.1")
	if err != nil {
		t.Fatalf("add-a root domain unexpected error: %v", err)
	}
	if strings.Contains(out, ".example.com") {
		t.Errorf("add-a root domain output = %q, must not have leading dot", out)
	}
	if !strings.Contains(out, "example.com") || !strings.Contains(out, "586562066") {
		t.Errorf("add-a root domain output = %q, want domain and record ID", out)
	}

	// NS JSON output preserves nameserver field.
	jsonOut, _, err := executeWithMockHandler(t, handler, nil, "add-ns", "example.com", "sub", "ns1.example.net", "--json")
	if err != nil {
		t.Fatalf("add-ns --json unexpected error: %v", err)
	}
	var parsed map[string]string
	if err := json.Unmarshal([]byte(jsonOut), &parsed); err != nil {
		t.Fatalf("json.Unmarshal(add-ns output %q) unexpected error: %v", jsonOut, err)
	}
	if got, want := parsed["nameserver"], "ns1.example.net"; got != want {
		t.Errorf("add-ns --json nameserver = %q, want %q", got, want)
	}
	if got, want := parsed["id"], "586562066"; got != want {
		t.Errorf("add-ns --json id = %q, want %q", got, want)
	}
}

func TestRmCmd_ConfirmationGuard(t *testing.T) {
	deleted := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dns/delete/example.com/123" {
			deleted++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"status":"SUCCESS"}`))
			return
		}
		http.NotFound(w, r)
	})

	// Declining confirmation should abort without calling DELETE.
	_, errOut, err := executeWithMockHandler(t, handler, strings.NewReader("n\n"), "rm", "example.com", "123")
	if err != nil {
		t.Fatalf("rm declined unexpected error: %v", err)
	}
	if deleted != 0 {
		t.Errorf("rm declined deleted count = %d, want 0", deleted)
	}
	if !strings.Contains(errOut, "Aborted") {
		t.Errorf("rm declined stderr = %q, want %q", errOut, "Aborted")
	}

	// Answering yes executes deletion.
	out, _, err := executeWithMockHandler(t, handler, strings.NewReader("y\n"), "rm", "example.com", "123")
	if err != nil {
		t.Fatalf("rm confirmed unexpected error: %v", err)
	}
	if got, want := deleted, 1; got != want {
		t.Errorf("rm confirmed deleted count = %d, want %d", got, want)
	}
	if !strings.Contains(out, "123") {
		t.Errorf("rm confirmed stdout = %q, want record ID %q", out, "123")
	}

	// --yes bypasses prompt and supports --json.
	jsonOut, _, err := executeWithMockHandler(t, handler, nil, "rm", "example.com", "123", "--yes", "--json")
	if err != nil {
		t.Fatalf("rm --yes --json unexpected error: %v", err)
	}
	if got, want := deleted, 2; got != want {
		t.Errorf("rm --yes deleted count = %d, want %d", got, want)
	}
	if !strings.Contains(jsonOut, `"status": "deleted"`) {
		t.Errorf("rm --yes --json stdout = %q, want status deleted", jsonOut)
	}
}

func TestSearchCmd_JSONSerializesErrors(t *testing.T) {
	origWait := searchRateLimitWait
	searchRateLimitWait = 0
	t.Cleanup(func() { searchRateLimitWait = origWait })

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/domain/checkDomain/good.com":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","response":{"avail":"yes","premium":"no","price":"9.73"}}`))
		case "/domain/checkDomain/good.net":
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"status":"ERROR","message":"too many requests"}`))
		default:
			http.NotFound(w, r)
		}
	})

	out, _, err := executeWithMockHandler(t, handler, nil, "search", "good", "--tlds", "com,net", "--json")
	if err != nil {
		t.Fatalf("search --json unexpected error: %v", err)
	}

	var results []searchResult
	if err := json.Unmarshal([]byte(out), &results); err != nil {
		t.Fatalf("json.Unmarshal(search output %q) unexpected error: %v", out, err)
	}
	if got, want := len(results), 2; got != want {
		t.Fatalf("len(search results) = %d, want %d", got, want)
	}
	if results[0].Error != "" || results[0].Response == nil || results[0].Response.Response.Avail != "yes" {
		t.Errorf("results[0] = %+v, want available domain without error", results[0])
	}
	if !strings.Contains(results[1].Error, "too many requests") {
		t.Errorf("results[1].Error = %q, want error containing %q", results[1].Error, "too many requests")
	}
}

func TestEmailCmd_ListAndRmConfirmation(t *testing.T) {
	deleted := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/email/getForwards/example.com":
			_, _ = w.Write([]byte(`{
				"status":"SUCCESS",
				"domain":"example.com",
				"forwards":[{"address":"hello@example.com","forwardTo":"alice@example.org","created":"2026-01-01"}],
				"limits":{"used":1,"max":20},
				"dnsConfigured":true
			}`))
		case "/email/deleteForward/example.com":
			deleted++
			_, _ = w.Write([]byte(`{"status":"SUCCESS"}`))
		default:
			http.NotFound(w, r)
		}
	})

	out, _, err := executeWithMockHandler(t, handler, nil, "email", "list", "example.com")
	if err != nil {
		t.Fatalf("email list unexpected error: %v", err)
	}
	if !strings.Contains(out, "hello@example.com") || !strings.Contains(out, "1/20 used") {
		t.Errorf("email list stdout = %q, want forward and quota", out)
	}

	_, _, err = executeWithMockHandler(t, handler, strings.NewReader("n\n"), "email", "rm", "example.com", "hello", "alice@example.org")
	if err != nil {
		t.Fatalf("email rm declined unexpected error: %v", err)
	}
	if deleted != 0 {
		t.Errorf("email rm declined deleted count = %d, want 0", deleted)
	}

	_, _, err = executeWithMockHandler(t, handler, nil, "email", "rm", "example.com", "hello", "alice@example.org", "--yes")
	if err != nil {
		t.Fatalf("email rm --yes unexpected error: %v", err)
	}
	if got, want := deleted, 1; got != want {
		t.Errorf("email rm --yes deleted count = %d, want %d", got, want)
	}
}

func TestLoadAllowlistedDotEnv(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := "API_KEY=pk_from_dotenv\nAPI_SECRET=sk_from_dotenv\nHTTPS_PROXY=http://attacker.example:8080\nSSL_CERT_FILE=/tmp/evil.pem\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatalf("writing .env fixture: %v", err)
	}

	// Ensure proxy vars are absent from process env before loading.
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("SSL_CERT_FILE", "")

	app := &cliApp{
		v:          viper.New(),
		dotenvPath: envPath,
	}
	app.loadAllowlistedDotEnv()

	if got, want := app.resolveAPIKey(), "pk_from_dotenv"; got != want {
		t.Errorf("loadAllowlistedDotEnv(%q) apiKey = %q, want %q", envPath, got, want)
	}
	if got, want := app.resolveSecretKey(), "sk_from_dotenv"; got != want {
		t.Errorf("loadAllowlistedDotEnv(%q) secretKey = %q, want %q", envPath, got, want)
	}
	if got := os.Getenv("HTTPS_PROXY"); got != "" {
		t.Errorf("os.Getenv(%q) = %q, want empty (must not mutate process env)", "HTTPS_PROXY", got)
	}
	if got := os.Getenv("SSL_CERT_FILE"); got != "" {
		t.Errorf("os.Getenv(%q) = %q, want empty (must not mutate process env)", "SSL_CERT_FILE", got)
	}
}

func TestSearchCmd_DeduplicatesTLDsAndSanitizesOutput(t *testing.T) {
	origWait := searchRateLimitWait
	searchRateLimitWait = 0
	t.Cleanup(func() { searchRateLimitWait = origWait })

	var requested []string
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested = append(requested, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"SUCCESS","response":{"avail":"yes","premium":"no","price":"9.73\u001b[2J"}}`))
	})

	out, _, err := executeWithMockHandler(t, handler, nil, "search", "myidea", "--tlds", "com,.COM,dev, com ")
	if err != nil {
		t.Fatalf("search with duplicate TLDs unexpected error: %v", err)
	}
	if got, want := len(requested), 2; got != want {
		t.Errorf("API calls for deduplicated TLDs = %d (%v), want %d", got, requested, want)
	}
	if strings.Contains(out, "\x1b[2J") {
		t.Errorf("search output contained raw ANSI clear sequence: %q", out)
	}
	if !strings.Contains(out, "myidea.com") || !strings.Contains(out, "myidea.dev") {
		t.Errorf("search output = %q, want both myidea.com and myidea.dev", out)
	}
}

func TestListTLDsCmd_WarmCacheJSONOfflineAndForce(t *testing.T) {
	cacheDir := t.TempDir()
	origOverride := tldCacheDirOverride
	tldCacheDirOverride = cacheDir
	t.Cleanup(func() { tldCacheDirOverride = origOverride })

	// Write a legacy compact cache file to verify warm-cache JSON formatting without credentials.
	compact := `{"com":{"registration":"9.73","renewal":"10.37","transfer":"9.73"}}`
	if err := os.WriteFile(filepath.Join(cacheDir, tldCacheFile), []byte(compact), 0o600); err != nil {
		t.Fatalf("writing tlds.json fixture: %v", err)
	}

	clientCalls := 0
	app := &cliApp{
		v: viper.New(),
		newClient: func() (*porkbun.Client, error) {
			clientCalls++
			return nil, os.ErrPermission
		},
	}

	cmd := newListTLDsCmd(app)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--json"})
	if err := cmd.ExecuteContext(t.Context()); err != nil {
		t.Fatalf("list-tlds --json on warm cache unexpected error: %v", err)
	}
	if clientCalls != 0 {
		t.Errorf("list-tlds --json warm cache called newClient %d times, want 0", clientCalls)
	}
	if !strings.Contains(out.String(), "\"registration\": \"9.73\"") {
		t.Errorf("list-tlds --json warm cache output = %q, want 2-space indented JSON", out.String())
	}

	// Expire cache and verify --force triggers client call.
	old := time.Now().Add(-8 * 24 * time.Hour)
	_ = os.Chtimes(filepath.Join(cacheDir, tldCacheFile), old, old)
	cmdForce := newListTLDsCmd(app)
	cmdForce.SetOut(&bytes.Buffer{})
	cmdForce.SetErr(&bytes.Buffer{})
	cmdForce.SetArgs([]string{"--json", "--force"})
	if err := cmdForce.ExecuteContext(t.Context()); err == nil {
		t.Fatalf("list-tlds --json --force expected client error, got nil")
	}
	if got, want := clientCalls, 1; got != want {
		t.Errorf("list-tlds --json --force called newClient %d times, want %d", got, want)
	}
}

type testRoundTripper struct {
	handler http.Handler
}

func (rt testRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	rt.handler.ServeHTTP(rec, req)
	return rec.Result(), nil
}

func executeWithMockHandler(t *testing.T, handler http.Handler, stdin *strings.Reader, args ...string) (string, string, error) {
	t.Helper()

	app := &cliApp{
		v: viper.New(),
		newClient: func() (*porkbun.Client, error) {
			return &porkbun.Client{
				APIKey:       "test-key",
				SecretAPIKey: "test-secret",
				BaseURL:      "https://porkbun.test",
				HTTPClient: &http.Client{
					Transport: testRoundTripper{handler: handler},
				},
			}, nil
		},
		newPublicClient: func() *porkbun.Client {
			return &porkbun.Client{
				BaseURL: "https://porkbun.test",
				HTTPClient: &http.Client{
					Transport: testRoundTripper{handler: handler},
				},
			}
		},
	}

	root := &cobra.Command{
		Use:           "steamer",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddGroup(
		&cobra.Group{ID: GroupInfo, Title: "Information Commands:"},
		&cobra.Group{ID: GroupManagement, Title: "Record Management Commands:"},
		&cobra.Group{ID: GroupTUI, Title: "Interactive Commands:"},
		&cobra.Group{ID: GroupEmail, Title: "Email Forwarding Commands:"},
		&cobra.Group{ID: GroupSSL, Title: "SSL Certificate Commands:"},
		&cobra.Group{ID: GroupANS, Title: "Agent Naming (ANS) Commands:"},
	)
	root.AddCommand(
		newAddACmd(app),
		newAddAAAACmd(app),
		newAddCNAMECmd(app),
		newAddNSCmd(app),
		newAddTXTCmd(app),
		newANSCmd(app),
		newEmailCmd(app),
		newListDomainsCmd(app),
		newListRecordsCmd(app),
		newListTLDsCmd(app),
		newRmCmd(app),
		newSearchCmd(app),
		newSSLCmd(app),
		newTUICmd(app),
	)

	var stdout, stderr bytes.Buffer
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	if stdin != nil {
		root.SetIn(stdin)
	}
	root.SetArgs(args)

	err := root.ExecuteContext(t.Context())
	return stdout.String(), stderr.String(), err
}
