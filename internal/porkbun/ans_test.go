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

package porkbun

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestClient_ANSLifecycleEndpoints(t *testing.T) {
	var (
		gotCertAuthHeader string
		gotRevokeReq      ANSRevokeRequest
		gotRotateReq      ANSRotateIdentityRequest
		gotSearchReq      ANSSearchRequest
	)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/ans/listAll":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agents":[{"agentId":"ag-1","ansName":"ans://v1.0.0.bot.example.com","host":"bot.example.com","version":"1.0.0","status":"ACTIVE"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/ans/get/ag-1":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agent":{"agentId":"ag-1","ansName":"ans://v1.0.0.bot.example.com","host":"bot.example.com","version":"1.0.0","status":"ACTIVE"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/ans/register":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agentStatus":"PENDING_VALIDATION","agentId":"ag-2","ansName":"ans://v1.0.0.new.example.com","dnsResults":[{"name":"_ans.new.example.com","type":"TXT","value":"v=ans1","published":true}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/ans/advance/ag-2":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agentStatus":"ACTIVE","dnsResults":[{"name":"_ans-badge.new.example.com","type":"TXT","value":"badge","published":true}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/ans/check/ag-1":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","verdict":"PASS","proofs":{"identity":"pass","liveness":"pass","possession":"pass"},"log":{"host":"tl.ans.porkbun.com","registry":"Porkbun"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/ans/certificates/ag-1":
			gotCertAuthHeader = r.Header.Get("X-API-Key")
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agentId":"ag-1","ansName":"ans://v1.0.0.bot.example.com","identityCertificates":[{"fingerprint":"deadbeef","certificatePEM":"-----BEGIN CERTIFICATE-----\nTEST\n-----END CERTIFICATE-----","signsWith":"ES256","newest":true}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/ans/enableDnssec/ag-1":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","domain":"example.com","message":"DNSSEC enabled"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/ans/rotateIdentity/ag-1":
			_ = json.NewDecoder(r.Body).Decode(&gotRotateReq)
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agentId":"ag-1","ansName":"ans://v1.0.0.bot.example.com","csrStatus":"SIGNED"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/ans/revoke/ag-1":
			_ = json.NewDecoder(r.Body).Decode(&gotRevokeReq)
			_, _ = w.Write([]byte(`{"status":"SUCCESS","agentStatus":"REVOKED"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/ans/search":
			_ = json.NewDecoder(r.Body).Decode(&gotSearchReq)
			_, _ = w.Write([]byte(`{"status":"SUCCESS","results":[{"ansName":"ans://v1.0.0.bot.example.com","displayName":"Bot","score":10}]}`))
		default:
			http.NotFound(w, r)
		}
	})

	client := newTestClient(handler)
	ctx := t.Context()

	agents, err := client.ListANSAgents(ctx)
	if err != nil {
		t.Fatalf("ListANSAgents(ctx) unexpected error: %v", err)
	}
	if got, want := len(agents), 1; got != want {
		t.Fatalf("len(ListANSAgents(ctx)) = %d, want %d", got, want)
	}

	agent, err := client.FetchANSAgent(ctx, "ag-1")
	if err != nil {
		t.Fatalf("FetchANSAgent(ctx, %q) unexpected error: %v", "ag-1", err)
	}
	if got, want := agent.Status, "ACTIVE"; got != want {
		t.Errorf("FetchANSAgent(ctx, %q).Status = %q, want %q", "ag-1", got, want)
	}

	reg, err := client.RegisterANSAgent(ctx, ANSRegisterRequest{
		EndpointURL:    "https://new.example.com/mcp",
		IdentityCSRPEM: "-----BEGIN CERTIFICATE REQUEST-----\nTEST\n-----END CERTIFICATE REQUEST-----",
	})
	if err != nil {
		t.Fatalf("RegisterANSAgent(ctx, req) unexpected error: %v", err)
	}
	if got, want := reg.AgentID, "ag-2"; got != want {
		t.Errorf("RegisterANSAgent(ctx, req).AgentID = %q, want %q", got, want)
	}

	adv, err := client.AdvanceANSAgent(ctx, "ag-2", false)
	if err != nil {
		t.Fatalf("AdvanceANSAgent(ctx, %q, false) unexpected error: %v", "ag-2", err)
	}
	if got, want := adv.AgentStatus, "ACTIVE"; got != want {
		t.Errorf("AdvanceANSAgent(ctx, %q, false).AgentStatus = %q, want %q", "ag-2", got, want)
	}

	chk, err := client.CheckANSAgent(ctx, "ag-1")
	if err != nil {
		t.Fatalf("CheckANSAgent(ctx, %q) unexpected error: %v", "ag-1", err)
	}
	if got, want := chk.Verdict, "PASS"; got != want {
		t.Errorf("CheckANSAgent(ctx, %q).Verdict = %q, want %q", "ag-1", got, want)
	}

	certs, err := client.FetchANSCertificates(ctx, "ag-1")
	if err != nil {
		t.Fatalf("FetchANSCertificates(ctx, %q) unexpected error: %v", "ag-1", err)
	}
	if got, want := gotCertAuthHeader, "test-key"; got != want {
		t.Errorf("FetchANSCertificates X-API-Key header = %q, want %q", got, want)
	}
	if got, want := len(certs.IdentityCertificates), 1; got != want {
		t.Errorf("len(FetchANSCertificates.IdentityCertificates) = %d, want %d", got, want)
	}

	dnssec, err := client.EnableANSDNSSEC(ctx, "ag-1", true)
	if err != nil {
		t.Fatalf("EnableANSDNSSEC(ctx, %q, true) unexpected error: %v", "ag-1", err)
	}
	if got, want := dnssec.Domain, "example.com"; got != want {
		t.Errorf("EnableANSDNSSEC(ctx, %q, true).Domain = %q, want %q", "ag-1", got, want)
	}

	rot, err := client.RotateANSIdentity(ctx, "ag-1", "CSR-PEM", false)
	if err != nil {
		t.Fatalf("RotateANSIdentity(ctx, %q, ...) unexpected error: %v", "ag-1", err)
	}
	if got, want := rot.CSRStatus, "SIGNED"; got != want {
		t.Errorf("RotateANSIdentity(ctx, %q, ...).CSRStatus = %q, want %q", "ag-1", got, want)
	}
	if got, want := gotRotateReq.IdentityCSRPEM, "CSR-PEM"; got != want {
		t.Errorf("RotateANSIdentity request CSR = %q, want %q", got, want)
	}

	rev, err := client.RevokeANSAgent(ctx, "ag-1", ANSRevokeRequest{Reason: "KEY_COMPROMISE"})
	if err != nil {
		t.Fatalf("RevokeANSAgent(ctx, %q, ...) unexpected error: %v", "ag-1", err)
	}
	if got, want := rev.AgentStatus, "REVOKED"; got != want {
		t.Errorf("RevokeANSAgent(ctx, %q, ...).AgentStatus = %q, want %q", "ag-1", got, want)
	}
	if got, want := gotRevokeReq.Confirm, "revoke"; got != want {
		t.Errorf("RevokeANSAgent request Confirm = %q, want %q", got, want)
	}

	srch, err := client.SearchANSAgents(ctx, ANSSearchRequest{Query: "bot", Tags: []string{"mcp"}, PageSize: 10})
	if err != nil {
		t.Fatalf("SearchANSAgents(ctx, req) unexpected error: %v", err)
	}
	if got, want := len(srch.Results), 1; got != want {
		t.Errorf("len(SearchANSAgents.Results) = %d, want %d", got, want)
	}
	if got, want := gotSearchReq.Query, "bot"; got != want {
		t.Errorf("SearchANSAgents request Query = %q, want %q", got, want)
	}
}

func TestClient_ANSPublicVerificationEndpoints(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "" {
			t.Errorf("public endpoint %q unexpectedly sent X-API-Key header", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/ans/verifyHost/bot.example.com":
			if got, want := r.URL.Query().Get("version"), "1.0.0"; got != want {
				t.Errorf("verifyHost query version = %q, want %q", got, want)
			}
			_, _ = w.Write([]byte(`{"status":"SUCCESS","host":"bot.example.com","ansName":"ans://v1.0.0.bot.example.com","verdict":"PASS","proofs":{"identity":"pass","liveness":"pass","possession":"pass"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/ans/verifyArtifact":
			if got, want := r.URL.Query().Get("fresh"), "1"; got != want {
				t.Errorf("verifyArtifact query fresh = %q, want %q", got, want)
			}
			_, _ = w.Write([]byte(`{"status":"SUCCESS","url":"https://example.com/a.txt","provenance":"verified","discoveredVia":"well-known","signedBy":{"ansName":"ans://v1.0.0.bot.example.com"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/ans/verifyManifest":
			if got, want := r.URL.Query().Get("checkArtifacts"), "0"; got != want {
				t.Errorf("verifyManifest query checkArtifacts = %q, want %q", got, want)
			}
			_, _ = w.Write([]byte(`{"status":"SUCCESS","authentic":true,"inconclusive":false,"manifestSha256":"abc123"}`))
		default:
			http.NotFound(w, r)
		}
	})

	client := newTestClient(handler)
	ctx := t.Context()

	hostRes, err := client.VerifyANSHost(ctx, "bot.example.com", "1.0.0")
	if err != nil {
		t.Fatalf("VerifyANSHost(ctx, %q, %q) unexpected error: %v", "bot.example.com", "1.0.0", err)
	}
	if got, want := hostRes.Verdict, "PASS"; got != want {
		t.Errorf("VerifyANSHost.Verdict = %q, want %q", got, want)
	}

	artRes, err := client.VerifyANSArtifact(ctx, "https://example.com/a.txt", true)
	if err != nil {
		t.Fatalf("VerifyANSArtifact(ctx, %q, true) unexpected error: %v", "https://example.com/a.txt", err)
	}
	if got, want := artRes.Provenance, "verified"; got != want {
		t.Errorf("VerifyANSArtifact.Provenance = %q, want %q", got, want)
	}

	manRes, err := client.VerifyANSManifest(ctx, "https://example.com/.well-known/apm.json", false, false)
	if err != nil {
		t.Fatalf("VerifyANSManifest(ctx, ...) unexpected error: %v", err)
	}
	if !manRes.Authentic {
		t.Errorf("VerifyANSManifest.Authentic = false, want true")
	}

	if _, err := client.FetchANSAgent(ctx, "../evil"); err == nil || !strings.Contains(err.Error(), "path traversal") {
		t.Errorf("FetchANSAgent(ctx, %q) error = %v, want path traversal error", "../evil", err)
	}
	if _, err := client.VerifyANSHost(ctx, "bad/host", ""); err == nil || !strings.Contains(err.Error(), "disallowed") {
		t.Errorf("VerifyANSHost(ctx, %q, %q) error = %v, want disallowed character error", "bad/host", "", err)
	}
}
