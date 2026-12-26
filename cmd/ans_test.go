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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"

	"github.com/ghchinoy/steamer/internal/porkbun"
)

func TestANSCmd_LifecycleAndConfirmationGuards(t *testing.T) {
	revoked := 0
	registered := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/ans/listAll":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agents":[{"agentId":"ag-1","ansName":"ans://v1.0.0.bot.example.com","host":"bot.example.com","version":"1.0.0","status":"ACTIVE"}]}`))
		case "/ans/get/ag-1":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agent":{"agentId":"ag-1","ansName":"ans://v1.0.0.bot.example.com","host":"bot.example.com","version":"1.0.0","status":"ACTIVE"}}`))
		case "/ans/register":
			registered++
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agentStatus":"PENDING_VALIDATION","agentId":"ag-2","ansName":"ans://v1.0.0.new.example.com"}`))
		case "/ans/advance/ag-2":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agentStatus":"ACTIVE"}`))
		case "/ans/check/ag-1":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","verdict":"PASS","proofs":{"identity":"pass","liveness":"pass","possession":"pass"}}`))
		case "/ans/certificates/ag-1":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agentId":"ag-1","ansName":"ans://v1.0.0.bot.example.com","identityCertificates":[{"fingerprint":"abc","certificatePEM":"-----BEGIN CERTIFICATE-----\nCERT\n-----END CERTIFICATE-----\n","signsWith":"ES256","newest":true}]}`))
		case "/ans/enableDnssec/ag-1":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","domain":"example.com","message":"DNSSEC enabled"}`))
		case "/ans/rotateIdentity/ag-1":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agentId":"ag-1","ansName":"ans://v1.0.0.bot.example.com","csrStatus":"SIGNED"}`))
		case "/ans/revoke/ag-1":
			revoked++
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agentStatus":"REVOKED"}`))
		case "/ans/search":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","results":[{"ansName":"ans://v1.0.0.bot.example.com","displayName":"Bot\u001b[2J","description":"Helper"}]}`))
		default:
			http.NotFound(w, r)
		}
	})

	// List & get.
	listOut, _, err := executeWithMockHandler(t, handler, nil, "ans", "list")
	if err != nil {
		t.Fatalf("ans list unexpected error: %v", err)
	}
	if !strings.Contains(listOut, "ans://v1.0.0.bot.example.com") {
		t.Errorf("ans list stdout = %q, want ANS name", listOut)
	}

	getOut, _, err := executeWithMockHandler(t, handler, nil, "ans", "get", "ag-1", "--json")
	if err != nil {
		t.Fatalf("ans get --json unexpected error: %v", err)
	}
	var agent porkbun.ANSAgent
	if err := json.Unmarshal([]byte(getOut), &agent); err != nil {
		t.Fatalf("json.Unmarshal(ans get %q) unexpected error: %v", getOut, err)
	}
	if got, want := agent.AgentID, "ag-1"; got != want {
		t.Errorf("ans get --json AgentID = %q, want %q", got, want)
	}

	// Register requires confirmation unless --dry-run or --yes.
	dir := t.TempDir()
	csrPath := filepath.Join(dir, "identity.csr")
	if err := os.WriteFile(csrPath, []byte("-----BEGIN CERTIFICATE REQUEST-----\nCSR\n-----END CERTIFICATE REQUEST-----\n"), 0o600); err != nil {
		t.Fatalf("writing CSR fixture: %v", err)
	}

	_, errOut, err := executeWithMockHandler(t, handler, strings.NewReader("n\n"), "ans", "register", "--endpoint", "https://new.example.com/mcp", "--csr", csrPath)
	if err != nil {
		t.Fatalf("ans register declined unexpected error: %v", err)
	}
	if registered != 0 || !strings.Contains(errOut, "Aborted") {
		t.Errorf("ans register declined: registered=%d stderr=%q, want 0 and Aborted", registered, errOut)
	}

	if _, _, err := executeWithMockHandler(t, handler, nil, "ans", "register", "--endpoint", "https://new.example.com/mcp", "--csr", csrPath, "--yes"); err != nil {
		t.Fatalf("ans register --yes unexpected error: %v", err)
	}
	if got, want := registered, 1; got != want {
		t.Errorf("ans register --yes count = %d, want %d", got, want)
	}

	// Advance, check, enable-dnssec, rotate-identity.
	if _, _, err := executeWithMockHandler(t, handler, nil, "ans", "advance", "ag-2"); err != nil {
		t.Fatalf("ans advance unexpected error: %v", err)
	}
	if out, _, err := executeWithMockHandler(t, handler, nil, "ans", "check", "ag-1"); err != nil || !strings.Contains(out, "PASS") {
		t.Fatalf("ans check = (%q, %v), want PASS without error", out, err)
	}
	if _, _, err := executeWithMockHandler(t, handler, nil, "ans", "enable-dnssec", "ag-1", "--dry-run"); err != nil {
		t.Fatalf("ans enable-dnssec unexpected error: %v", err)
	}
	if _, _, err := executeWithMockHandler(t, handler, nil, "ans", "rotate-identity", "ag-1", "--csr", csrPath); err != nil {
		t.Fatalf("ans rotate-identity unexpected error: %v", err)
	}

	// Certs --out-dir saves identity.pem atomically.
	certOutDir := filepath.Join(dir, "certs")
	if _, _, err := executeWithMockHandler(t, handler, nil, "ans", "certs", "ag-1", "--out-dir", certOutDir); err != nil {
		t.Fatalf("ans certs --out-dir unexpected error: %v", err)
	}
	root, err := os.OpenRoot(certOutDir)
	if err != nil {
		t.Fatalf("os.OpenRoot(%q) unexpected error: %v", certOutDir, err)
	}
	defer func() { _ = root.Close() }()
	if saved, err := root.ReadFile("identity.pem"); err != nil || !strings.Contains(string(saved), "BEGIN CERTIFICATE") {
		t.Errorf("ans certs saved identity.pem = (%q, %v), want PEM certificate", string(saved), err)
	}

	// Revoke declines on 'n' and succeeds on '--yes'.
	if _, _, err := executeWithMockHandler(t, handler, strings.NewReader("n\n"), "ans", "revoke", "ag-1"); err != nil {
		t.Fatalf("ans revoke declined unexpected error: %v", err)
	}
	if revoked != 0 {
		t.Errorf("ans revoke declined count = %d, want 0", revoked)
	}
	if _, _, err := executeWithMockHandler(t, handler, nil, "ans", "revoke", "ag-1", "--reason", "KEY_COMPROMISE", "--yes"); err != nil {
		t.Fatalf("ans revoke --yes unexpected error: %v", err)
	}
	if got, want := revoked, 1; got != want {
		t.Errorf("ans revoke --yes count = %d, want %d", got, want)
	}

	// Search sanitizes untrusted publisher display names.
	searchOut, _, err := executeWithMockHandler(t, handler, nil, "ans", "search", "bot")
	if err != nil {
		t.Fatalf("ans search unexpected error: %v", err)
	}
	if strings.Contains(searchOut, "\x1b[2J") {
		t.Errorf("ans search stdout leaked raw ANSI escape sequence: %q", searchOut)
	}
}

func TestANSCmd_PublicVerifyWorksWithoutCredentials(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/ans/verifyHost/bot.example.com":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","host":"bot.example.com","verdict":"PASS","proofs":{"identity":"pass","liveness":"pass","possession":"pass"}}`))
		case "/ans/verifyArtifact":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","url":"https://example.com/a.txt","provenance":"verified"}`))
		case "/ans/verifyManifest":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","authentic":true,"inconclusive":false}`))
		default:
			http.NotFound(w, r)
		}
	})

	app := &cliApp{
		v: viper.New(),
		newClient: func() (*porkbun.Client, error) {
			return nil, os.ErrPermission // must NOT be called by public verification commands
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

	cases := [][]string{
		{"verify-host", "bot.example.com"},
		{"verify-artifact", "https://example.com/a.txt"},
		{"verify-manifest", "https://example.com/.well-known/apm.json"},
	}
	for _, args := range cases {
		cmd := newANSCmd(app)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs(args)
		if err := cmd.ExecuteContext(t.Context()); err != nil {
			t.Errorf("ans %v without credentials unexpected error: %v", args, err)
		}
	}
}
