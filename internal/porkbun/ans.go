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
	"context"
	"fmt"
	"net/url"
)

// ANSAgent represents an AI agent registered in Porkbun's Agent Naming Service (ANS).
type ANSAgent struct {
	AgentID     string `json:"agentId"`
	ANSName     string `json:"ansName"`
	Host        string `json:"host"`
	Version     string `json:"version"`
	Status      string `json:"status"`
	CertExpires string `json:"certExpires,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
}

// ANSListResponse is the response from /ans/listAll.
type ANSListResponse struct {
	APIResponse
	Agents []ANSAgent `json:"agents"`
}

// ANSGetResponse is the response from /ans/get/{agentId}.
type ANSGetResponse struct {
	APIResponse
	Agent ANSAgent `json:"agent"`
}

// ANSDNSResult reports a single DNS record required by the ANS registry and whether Porkbun published it.
type ANSDNSResult struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Value     string `json:"value"`
	Published bool   `json:"published"`
	Message   string `json:"message,omitempty"`
}

// ANSRegisterRequest is the request body for /ans/register.
type ANSRegisterRequest struct {
	BaseRequest
	EndpointURL          string   `json:"endpointUrl"`
	IdentityCSRPEM       string   `json:"identityCsrPEM"`
	Version              string   `json:"version,omitempty"`
	Protocol             string   `json:"protocol,omitempty"`
	DisplayName          string   `json:"displayName,omitempty"`
	Description          string   `json:"description,omitempty"`
	Capabilities         []string `json:"capabilities,omitempty"`
	MetaDataURL          string   `json:"metaDataUrl,omitempty"`
	Transports           []string `json:"transports,omitempty"`
	AgentHost            string   `json:"agentHost,omitempty"`
	ServerCertificatePEM string   `json:"serverCertificatePEM,omitempty"`
	DryRun               bool     `json:"dryRun,omitempty"`
}

// ANSRegisterResponse is the response from /ans/register.
type ANSRegisterResponse struct {
	APIResponse
	AgentStatus string         `json:"agentStatus"`
	AgentID     string         `json:"agentId"`
	ANSName     string         `json:"ansName"`
	DNSResults  []ANSDNSResult `json:"dnsResults,omitempty"`
}

// ANSDryRunRequest is a credentialed request with an optional dryRun flag.
type ANSDryRunRequest struct {
	BaseRequest
	DryRun bool `json:"dryRun,omitempty"`
}

// ANSAdvanceResponse is the response from /ans/advance/{agentId}.
type ANSAdvanceResponse struct {
	APIResponse
	AgentStatus string         `json:"agentStatus"`
	DNSResults  []ANSDNSResult `json:"dnsResults,omitempty"`
}

// ANSProofs summarizes the three ANS-6 trust proofs for an agent.
type ANSProofs struct {
	Identity   string `json:"identity"`
	Liveness   string `json:"liveness"`
	Possession string `json:"possession"`
}

// ANSTransparencyLog identifies the transparency log that attested an agent.
type ANSTransparencyLog struct {
	Host     string `json:"host"`
	Registry string `json:"registry"`
}

// ANSCheckItem represents a single verification check detail.
type ANSCheckItem struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// ANSCheckResponse is the response from /ans/check/{agentId}.
type ANSCheckResponse struct {
	APIResponse
	Verdict string              `json:"verdict"`
	Proofs  ANSProofs           `json:"proofs"`
	Log     *ANSTransparencyLog `json:"log,omitempty"`
	Checks  []ANSCheckItem      `json:"checks,omitempty"`
}

// ANSIdentityCertificate represents an agent's attested identity certificate.
type ANSIdentityCertificate struct {
	Fingerprint    string `json:"fingerprint"`
	CertificatePEM string `json:"certificatePEM,omitempty"`
	ChainPEM       string `json:"chainPEM,omitempty"`
	X5C            string `json:"x5c,omitempty"`
	KeyType        string `json:"keyType,omitempty"`
	SignsWith      string `json:"signsWith,omitempty"`
	ValidFrom      string `json:"validFrom,omitempty"`
	ValidTo        string `json:"validTo,omitempty"`
	SerialNumber   string `json:"serialNumber,omitempty"`
	Issuer         string `json:"issuer,omitempty"`
	Newest         bool   `json:"newest,omitempty"`
}

// ANSCertificatesResponse is the response from GET /ans/certificates/{agentId}.
type ANSCertificatesResponse struct {
	APIResponse
	AgentID              string                   `json:"agentId"`
	ANSName              string                   `json:"ansName"`
	IdentityRootURL      string                   `json:"identityRootUrl,omitempty"`
	IdentityCertificates []ANSIdentityCertificate `json:"identityCertificates"`
}

// ANSDNSSECResponse is the response from /ans/enableDnssec/{agentId}.
type ANSDNSSECResponse struct {
	APIResponse
	Domain string `json:"domain"`
}

// ANSRotateIdentityRequest is the request body for /ans/rotateIdentity/{agentId}.
type ANSRotateIdentityRequest struct {
	BaseRequest
	IdentityCSRPEM string `json:"identityCsrPEM"`
	DryRun         bool   `json:"dryRun,omitempty"`
}

// ANSRotateIdentityResponse is the response from /ans/rotateIdentity/{agentId}.
type ANSRotateIdentityResponse struct {
	APIResponse
	AgentID              string                   `json:"agentId"`
	ANSName              string                   `json:"ansName"`
	CSRStatus            string                   `json:"csrStatus,omitempty"`
	IdentityCertificates []ANSIdentityCertificate `json:"identityCertificates,omitempty"`
	Note                 string                   `json:"note,omitempty"`
}

// ANSRevokeRequest is the request body for /ans/revoke/{agentId}.
type ANSRevokeRequest struct {
	BaseRequest
	Reason   string `json:"reason,omitempty"`
	Comments string `json:"comments,omitempty"`
	DryRun   bool   `json:"dryRun,omitempty"`
	Confirm  string `json:"confirm"`
}

// ANSRevokeResponse is the response from /ans/revoke/{agentId}.
type ANSRevokeResponse struct {
	APIResponse
	AgentStatus      string   `json:"agentStatus"`
	ManualDNSCleanup []string `json:"manualDnsCleanup,omitempty"`
	AlreadyRevoked   bool     `json:"alreadyRevoked,omitempty"`
}

// ANSSearchRequest is the request body for /ans/search.
type ANSSearchRequest struct {
	BaseRequest
	Query        string   `json:"query"`
	Tags         []string `json:"tags,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
	PageSize     int      `json:"pageSize,omitempty"`
	PageToken    string   `json:"pageToken,omitempty"`
}

// ANSSearchItem represents one agent entry in the public ANS directory.
type ANSSearchItem struct {
	ANSName      string   `json:"ansName"`
	DisplayName  string   `json:"displayName,omitempty"`
	Description  string   `json:"description,omitempty"`
	Version      string   `json:"version,omitempty"`
	Type         string   `json:"type,omitempty"`
	AgentURL     string   `json:"agentUrl,omitempty"`
	Capabilities []any    `json:"capabilities,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	UpdatedAt    string   `json:"updatedAt,omitempty"`
	Score        int      `json:"score,omitempty"`
}

// ANSSearchResponse is the response from /ans/search.
type ANSSearchResponse struct {
	APIResponse
	Results   []ANSSearchItem `json:"results"`
	PageToken string          `json:"pageToken,omitempty"`
}

// ANSVerifyHostResponse is the response from public GET /ans/verifyHost/{host}.
type ANSVerifyHostResponse struct {
	APIResponse
	Host    string              `json:"host"`
	ANSName string              `json:"ansName,omitempty"`
	Verdict string              `json:"verdict"`
	Proofs  ANSProofs           `json:"proofs"`
	Log     *ANSTransparencyLog `json:"log,omitempty"`
	Checks  []ANSCheckItem      `json:"checks,omitempty"`
}

// ANSSignerInfo identifies the signing agent for a verified artifact or manifest.
type ANSSignerInfo struct {
	ANSName     string `json:"ansName,omitempty"`
	Host        string `json:"host,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
}

// ANSVerifyArtifactResponse is the response from public GET /ans/verifyArtifact.
type ANSVerifyArtifactResponse struct {
	APIResponse
	URL              string         `json:"url"`
	Provenance       string         `json:"provenance"`
	DiscoveredVia    string         `json:"discoveredVia,omitempty"`
	ManifestURL      string         `json:"manifestUrl,omitempty"`
	SHA256           string         `json:"sha256,omitempty"`
	ExpectedSHA256   string         `json:"expectedSha256,omitempty"`
	SignedBy         *ANSSignerInfo `json:"signedBy,omitempty"`
	ManifestSignedBy *ANSSignerInfo `json:"manifestSignedBy,omitempty"`
	IdenticalTo      string         `json:"identicalTo,omitempty"`
}

// ANSVerifyManifestResponse is the response from public GET /ans/verifyManifest.
type ANSVerifyManifestResponse struct {
	APIResponse
	Authentic      bool           `json:"authentic"`
	Inconclusive   bool           `json:"inconclusive"`
	ManifestSHA256 string         `json:"manifestSha256,omitempty"`
	ManifestBytes  int            `json:"manifestBytes,omitempty"`
	ArtifactsOK    *bool          `json:"artifactsOk,omitempty"`
	PendingPublish bool           `json:"pendingPublish,omitempty"`
	Superseded     bool           `json:"superseded,omitempty"`
	SignedBy       *ANSSignerInfo `json:"signedBy,omitempty"`
}

// ListANSAgents retrieves all AI agents registered in the user's Porkbun account.
func (c *Client) ListANSAgents(ctx context.Context) ([]ANSAgent, error) {
	var res ANSListResponse
	if err := c.post(ctx, "ans/listAll", c.baseRequest(), &res); err != nil {
		return nil, err
	}
	if err := checkAPIStatus("api error", res.APIResponse); err != nil {
		return nil, err
	}
	return res.Agents, nil
}

// FetchANSAgent retrieves one registered AI agent by ID with status refreshed from the registry.
func (c *Client) FetchANSAgent(ctx context.Context, agentID string) (*ANSAgent, error) {
	if err := validatePathSegment("agent ID", agentID); err != nil {
		return nil, err
	}
	var res ANSGetResponse
	endpoint := fmt.Sprintf("ans/get/%s", url.PathEscape(agentID))
	if err := c.post(ctx, endpoint, c.baseRequest(), &res); err != nil {
		return nil, err
	}
	if err := checkAPIStatus("api error", res.APIResponse); err != nil {
		return nil, err
	}
	return &res.Agent, nil
}

// RegisterANSAgent registers a new AI agent with Porkbun's ANS registry.
func (c *Client) RegisterANSAgent(ctx context.Context, req ANSRegisterRequest) (*ANSRegisterResponse, error) {
	req.BaseRequest = c.baseRequest()
	var res ANSRegisterResponse
	if err := c.post(ctx, "ans/register", req, &res); err != nil {
		return nil, err
	}
	if err := checkAPIStatus("api error", res.APIResponse); err != nil {
		return nil, err
	}
	return &res, nil
}

// AdvanceANSAgent runs one ANS validation round for the given agent ID.
func (c *Client) AdvanceANSAgent(ctx context.Context, agentID string, dryRun bool) (*ANSAdvanceResponse, error) {
	if err := validatePathSegment("agent ID", agentID); err != nil {
		return nil, err
	}
	req := ANSDryRunRequest{
		BaseRequest: c.baseRequest(),
		DryRun:      dryRun,
	}
	var res ANSAdvanceResponse
	endpoint := fmt.Sprintf("ans/advance/%s", url.PathEscape(agentID))
	if err := c.post(ctx, endpoint, req, &res); err != nil {
		return nil, err
	}
	if err := checkAPIStatus("api error", res.APIResponse); err != nil {
		return nil, err
	}
	return &res, nil
}

// CheckANSAgent runs an independent verification check for a registered agent ID.
func (c *Client) CheckANSAgent(ctx context.Context, agentID string) (*ANSCheckResponse, error) {
	if err := validatePathSegment("agent ID", agentID); err != nil {
		return nil, err
	}
	var res ANSCheckResponse
	endpoint := fmt.Sprintf("ans/check/%s", url.PathEscape(agentID))
	if err := c.post(ctx, endpoint, c.baseRequest(), &res); err != nil {
		return nil, err
	}
	if err := checkAPIStatus("api error", res.APIResponse); err != nil {
		return nil, err
	}
	return &res, nil
}

// FetchANSCertificates retrieves an agent's attested identity certificates via header-authenticated GET.
func (c *Client) FetchANSCertificates(ctx context.Context, agentID string) (*ANSCertificatesResponse, error) {
	if err := validatePathSegment("agent ID", agentID); err != nil {
		return nil, err
	}
	var res ANSCertificatesResponse
	endpoint := fmt.Sprintf("ans/certificates/%s", url.PathEscape(agentID))
	if err := c.get(ctx, endpoint, true, &res); err != nil {
		return nil, err
	}
	if err := checkAPIStatus("api error", res.APIResponse); err != nil {
		return nil, err
	}
	return &res, nil
}

// EnableANSDNSSEC signs the agent domain's zone and publishes the DS record at the registry.
func (c *Client) EnableANSDNSSEC(ctx context.Context, agentID string, dryRun bool) (*ANSDNSSECResponse, error) {
	if err := validatePathSegment("agent ID", agentID); err != nil {
		return nil, err
	}
	req := ANSDryRunRequest{
		BaseRequest: c.baseRequest(),
		DryRun:      dryRun,
	}
	var res ANSDNSSECResponse
	endpoint := fmt.Sprintf("ans/enableDnssec/%s", url.PathEscape(agentID))
	if err := c.post(ctx, endpoint, req, &res); err != nil {
		return nil, err
	}
	if err := checkAPIStatus("api error", res.APIResponse); err != nil {
		return nil, err
	}
	return &res, nil
}

// RotateANSIdentity re-issues an agent's identity certificate against a new CSR without changing its ANS name.
func (c *Client) RotateANSIdentity(ctx context.Context, agentID, csrPEM string, dryRun bool) (*ANSRotateIdentityResponse, error) {
	if err := validatePathSegment("agent ID", agentID); err != nil {
		return nil, err
	}
	req := ANSRotateIdentityRequest{
		BaseRequest:    c.baseRequest(),
		IdentityCSRPEM: csrPEM,
		DryRun:         dryRun,
	}
	var res ANSRotateIdentityResponse
	endpoint := fmt.Sprintf("ans/rotateIdentity/%s", url.PathEscape(agentID))
	if err := c.post(ctx, endpoint, req, &res); err != nil {
		return nil, err
	}
	if err := checkAPIStatus("api error", res.APIResponse); err != nil {
		return nil, err
	}
	return &res, nil
}

// RevokeANSAgent permanently revokes an AI agent in the ANS transparency log and cleans up Porkbun DNS records.
func (c *Client) RevokeANSAgent(ctx context.Context, agentID string, req ANSRevokeRequest) (*ANSRevokeResponse, error) {
	if err := validatePathSegment("agent ID", agentID); err != nil {
		return nil, err
	}
	req.BaseRequest = c.baseRequest()
	if req.Confirm == "" {
		req.Confirm = "revoke"
	}
	var res ANSRevokeResponse
	endpoint := fmt.Sprintf("ans/revoke/%s", url.PathEscape(agentID))
	if err := c.post(ctx, endpoint, req, &res); err != nil {
		return nil, err
	}
	if err := checkAPIStatus("api error", res.APIResponse); err != nil {
		return nil, err
	}
	return &res, nil
}

// SearchANSAgents searches Porkbun's public active AI agent directory.
func (c *Client) SearchANSAgents(ctx context.Context, req ANSSearchRequest) (*ANSSearchResponse, error) {
	req.BaseRequest = c.baseRequest()
	var res ANSSearchResponse
	if err := c.post(ctx, "ans/search", req, &res); err != nil {
		return nil, err
	}
	if err := checkAPIStatus("api error", res.APIResponse); err != nil {
		return nil, err
	}
	return &res, nil
}

// VerifyANSHost verifies any ANS agent publicly by hostname (no API credentials required).
func (c *Client) VerifyANSHost(ctx context.Context, host, agentVersion string) (*ANSVerifyHostResponse, error) {
	if err := validatePathSegment("host", host); err != nil {
		return nil, err
	}
	endpoint := fmt.Sprintf("ans/verifyHost/%s", url.PathEscape(host))
	if agentVersion != "" {
		params := url.Values{}
		params.Set("version", agentVersion)
		endpoint += "?" + params.Encode()
	}
	var res ANSVerifyHostResponse
	if err := c.get(ctx, endpoint, false, &res); err != nil {
		return nil, err
	}
	if err := checkAPIStatus("api error", res.APIResponse); err != nil {
		return nil, err
	}
	return &res, nil
}

// VerifyANSArtifact publicly verifies content provenance for any published HTTPS URL (no API credentials required).
func (c *Client) VerifyANSArtifact(ctx context.Context, artifactURL string, fresh bool) (*ANSVerifyArtifactResponse, error) {
	if artifactURL == "" {
		return nil, fmt.Errorf("invalid artifact URL: must not be empty")
	}
	params := url.Values{}
	params.Set("url", artifactURL)
	if fresh {
		params.Set("fresh", "1")
	}
	var res ANSVerifyArtifactResponse
	if err := c.get(ctx, "ans/verifyArtifact?"+params.Encode(), false, &res); err != nil {
		return nil, err
	}
	if err := checkAPIStatus("api error", res.APIResponse); err != nil {
		return nil, err
	}
	return &res, nil
}

// VerifyANSManifest publicly verifies a signed agent provenance manifest URL (no API credentials required).
func (c *Client) VerifyANSManifest(ctx context.Context, manifestURL string, checkArtifacts, fresh bool) (*ANSVerifyManifestResponse, error) {
	if manifestURL == "" {
		return nil, fmt.Errorf("invalid manifest URL: must not be empty")
	}
	params := url.Values{}
	params.Set("url", manifestURL)
	if !checkArtifacts {
		params.Set("checkArtifacts", "0")
	}
	if fresh {
		params.Set("fresh", "1")
	}
	var res ANSVerifyManifestResponse
	if err := c.get(ctx, "ans/verifyManifest?"+params.Encode(), false, &res); err != nil {
		return nil, err
	}
	if err := checkAPIStatus("api error", res.APIResponse); err != nil {
		return nil, err
	}
	return &res, nil
}
