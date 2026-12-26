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
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"

	"github.com/ghchinoy/steamer/internal/porkbun"
	"github.com/ghchinoy/steamer/internal/theme"
)

func newANSCmd(app *cliApp) *cobra.Command {
	ansCmd := &cobra.Command{
		Use:     "ans",
		Short:   "Manage and verify AI agents with Porkbun Agent Naming (ANS)",
		GroupID: GroupANS,
		Long:    `Register, validate, inspect, rotate, and revoke AI agents in Porkbun's Agent Naming Service (ANS), search the public agent directory, and verify agent hosts, artifacts, and signed manifests.`,
		Example: `  # List registered AI agents in your account
  steamer ans list

  # Publicly verify any ANS agent by hostname (no API key required)
  steamer ans verify-host myagent.example.com

  # Search the public ANS agent directory
  steamer ans search "domain search" --json`,
	}

	ansCmd.AddCommand(
		newANSListCmd(app),
		newANSGetCmd(app),
		newANSRegisterCmd(app),
		newANSAdvanceCmd(app),
		newANSCheckCmd(app),
		newANSCertsCmd(app),
		newANSEnableDNSSECCmd(app),
		newANSRotateIdentityCmd(app),
		newANSRevokeCmd(app),
		newANSSearchCmd(app),
		newANSVerifyHostCmd(app),
		newANSVerifyArtifactCmd(app),
		newANSVerifyManifestCmd(app),
	)
	return ansCmd
}

func newANSListCmd(app *cliApp) *cobra.Command {
	var outputJSON bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all AI agents registered in your account",
		Long:  `Retrieves and displays all ANS agents registered under your Porkbun account, newest first.`,
		Example: `  # List registered ANS agents
  steamer ans list

  # Output agents as JSON
  steamer ans list --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := app.newClient()
			if err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(cmd.Context(), defaultRequestTimeout)
			defer cancel()

			agents, err := client.ListANSAgents(ctx)
			if err != nil {
				return fmt.Errorf("listing ANS agents: %w", err)
			}

			if outputJSON {
				return printJSON(cmd.OutOrStdout(), agents)
			}

			out := cmd.OutOrStdout()
			if len(agents) == 0 {
				_, err = fmt.Fprintln(out, "No ANS agents registered.")
				return err
			}

			_, _ = fmt.Fprintf(out, "%s %s %s %s %s\n",
				theme.Accent.Render(fmt.Sprintf("%-36s", "AGENT ID")),
				theme.Accent.Render(fmt.Sprintf("%-34s", "ANS NAME")),
				theme.Accent.Render(fmt.Sprintf("%-18s", "STATUS")),
				theme.Accent.Render(fmt.Sprintf("%-10s", "VERSION")),
				theme.Accent.Render("CERT EXPIRES"),
			)
			for _, a := range agents {
				_, _ = fmt.Fprintf(out, "%s %-34s %s %-10s %s\n",
					theme.ID.Render(fmt.Sprintf("%-36s", theme.Sanitize(a.AgentID))),
					theme.Sanitize(a.ANSName),
					ansStatusStyle(a.Status).Render(fmt.Sprintf("%-18s", theme.Sanitize(a.Status))),
					theme.Sanitize(a.Version),
					theme.Muted.Render(theme.Sanitize(a.CertExpires)),
				)
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output agents in JSON format")
	return cmd
}

func newANSGetCmd(app *cliApp) *cobra.Command {
	var outputJSON bool

	cmd := &cobra.Command{
		Use:   "get <agent-id>",
		Short: "Inspect a registered AI agent by ID",
		Long:  `Retrieves a single ANS agent by ID with status refreshed from Porkbun's registry.`,
		Example: `  # Inspect a registered agent
  steamer ans get f746e778-9c72-410d-9177-e0d43fd78f0b

  # Output agent details as JSON
  steamer ans get f746e778-9c72-410d-9177-e0d43fd78f0b --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.newClient()
			if err != nil {
				return err
			}

			agentID := args[0]
			ctx, cancel := context.WithTimeout(cmd.Context(), defaultRequestTimeout)
			defer cancel()

			agent, err := client.FetchANSAgent(ctx, agentID)
			if err != nil {
				return fmt.Errorf("fetching ANS agent %q: %w", agentID, err)
			}

			if outputJSON {
				return printJSON(cmd.OutOrStdout(), agent)
			}

			out := cmd.OutOrStdout()
			_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("Agent ID:"), theme.ID.Render(theme.Sanitize(agent.AgentID)))
			_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("ANS Name:"), theme.Sanitize(agent.ANSName))
			_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("Host:"), theme.Sanitize(agent.Host))
			_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("Version:"), theme.Sanitize(agent.Version))
			_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("Status:"), ansStatusStyle(agent.Status).Render(theme.Sanitize(agent.Status)))
			if agent.CertExpires != "" {
				_, _ = fmt.Fprintf(out, "%s %s\n", theme.Muted.Render("Cert Expires:"), theme.Sanitize(agent.CertExpires))
			}
			if agent.CreatedAt != "" {
				_, _ = fmt.Fprintf(out, "%s %s\n", theme.Muted.Render("Created:"), theme.Sanitize(agent.CreatedAt))
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output agent details in JSON format")
	return cmd
}

func newANSRegisterCmd(app *cliApp) *cobra.Command {
	var (
		endpointURL    string
		csrPath        string
		serverCertPath string
		agentVersion   string
		protocol       string
		displayName    string
		description    string
		capabilities   []string
		metaDataURL    string
		transports     []string
		agentHost      string
		dryRun         bool
		yes            bool
		outputJSON     bool
	)

	cmd := &cobra.Command{
		Use:   "register",
		Short: "Register a new AI agent with Porkbun ANS",
		Long:  `Registers an AI agent with Porkbun's Agent Naming Service (ANS). Registration is public and permanent in Porkbun's transparency log; prompts for confirmation unless --dry-run or --yes is provided.`,
		Example: `  # Dry-run registering an MCP agent
  steamer ans register --endpoint https://myagent.example.com/mcp --csr ./identity.csr --dry-run

  # Register an MCP agent non-interactively
  steamer ans register --endpoint https://myagent.example.com/mcp --csr ./identity.csr --version 1.0.0 --protocol MCP --yes --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			csrPEM, err := readPEMFile("csr", csrPath)
			if err != nil {
				return err
			}
			var serverCertPEM string
			if serverCertPath != "" {
				serverCertPEM, err = readPEMFile("server-cert", serverCertPath)
				if err != nil {
					return err
				}
			}

			client, err := app.newClient()
			if err != nil {
				return err
			}

			if !dryRun {
				prompt := fmt.Sprintf("Register %s publicly and permanently in Porkbun's ANS transparency log?", endpointURL)
				confirmed, confirmErr := confirmAction(cmd, prompt, yes)
				if confirmErr != nil {
					return confirmErr
				}
				if !confirmed {
					return nil
				}
			}

			ctx, cancel := context.WithTimeout(cmd.Context(), defaultRequestTimeout)
			defer cancel()

			res, err := client.RegisterANSAgent(ctx, porkbun.ANSRegisterRequest{
				EndpointURL:          endpointURL,
				IdentityCSRPEM:       csrPEM,
				Version:              agentVersion,
				Protocol:             protocol,
				DisplayName:          displayName,
				Description:          description,
				Capabilities:         capabilities,
				MetaDataURL:          metaDataURL,
				Transports:           transports,
				AgentHost:            agentHost,
				ServerCertificatePEM: serverCertPEM,
				DryRun:               dryRun,
			})
			if err != nil {
				return fmt.Errorf("registering ANS agent: %w", err)
			}

			if outputJSON {
				return printJSON(cmd.OutOrStdout(), res)
			}

			out := cmd.OutOrStdout()
			_, _ = fmt.Fprintf(out, "%s\n", theme.Pass.Render(fmt.Sprintf(
				"Registered ANS agent %s (ID: %s, status: %s)",
				theme.Sanitize(res.ANSName),
				theme.ID.Render(theme.Sanitize(res.AgentID)),
				theme.Sanitize(res.AgentStatus),
			)))
			renderANSDNSResults(out, res.DNSResults)
			return nil
		},
	}

	cmd.Flags().StringVar(&endpointURL, "endpoint", "", "HTTPS URL the agent listens on (required)")
	cmd.Flags().StringVar(&csrPath, "csr", "", "Path to PEM identity CSR file (required)")
	cmd.Flags().StringVar(&serverCertPath, "server-cert", "", "Optional path to server fullchain PEM certificate")
	cmd.Flags().StringVar(&agentVersion, "version", "", "Agent SemVer version (default 1.0.0)")
	cmd.Flags().StringVar(&protocol, "protocol", "", "Agent protocol (MCP, A2A, HTTP-API)")
	cmd.Flags().StringVar(&displayName, "display-name", "", "Display name shown in the public directory")
	cmd.Flags().StringVar(&description, "description", "", "Short agent description for directory search")
	cmd.Flags().StringSliceVar(&capabilities, "capability", nil, "Agent capabilities (repeatable or comma-separated)")
	cmd.Flags().StringVar(&metaDataURL, "metadata-url", "", "Optional capability card URL")
	cmd.Flags().StringSliceVar(&transports, "transport", nil, "Supported transports (repeatable or comma-separated)")
	cmd.Flags().StringVar(&agentHost, "host", "", "Override agent hostname derived from --endpoint")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Validate request without creating a registration")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip interactive confirmation prompt")
	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output result in JSON format")
	_ = cmd.MarkFlagRequired("endpoint")
	_ = cmd.MarkFlagRequired("csr")
	return cmd
}

func newANSAdvanceCmd(app *cliApp) *cobra.Command {
	var (
		dryRun     bool
		outputJSON bool
	)

	cmd := &cobra.Command{
		Use:   "advance <agent-id>",
		Short: "Advance an agent validation round toward ACTIVE",
		Long:  `Runs one ANS validation round: publishes required DNS challenge/discovery records on Porkbun nameservers and asks the registry to check them. Repeat until agentStatus is ACTIVE.`,
		Example: `  # Advance validation for an agent
  steamer ans advance f746e778-9c72-410d-9177-e0d43fd78f0b

  # Preview what DNS records would be published
  steamer ans advance f746e778-9c72-410d-9177-e0d43fd78f0b --dry-run --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.newClient()
			if err != nil {
				return err
			}

			agentID := args[0]
			ctx, cancel := context.WithTimeout(cmd.Context(), defaultRequestTimeout)
			defer cancel()

			res, err := client.AdvanceANSAgent(ctx, agentID, dryRun)
			if err != nil {
				return fmt.Errorf("advancing ANS agent %q: %w", agentID, err)
			}

			if outputJSON {
				return printJSON(cmd.OutOrStdout(), res)
			}

			out := cmd.OutOrStdout()
			_, _ = fmt.Fprintf(out, "%s %s\n",
				theme.Accent.Render("Agent Status:"),
				ansStatusStyle(res.AgentStatus).Render(theme.Sanitize(res.AgentStatus)),
			)
			renderANSDNSResults(out, res.DNSResults)
			return nil
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview changes without mutating DNS or registry state")
	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output result in JSON format")
	return cmd
}

func newANSCheckCmd(app *cliApp) *cobra.Command {
	var outputJSON bool

	cmd := &cobra.Command{
		Use:   "check <agent-id>",
		Short: "Independently verify a registered agent's ANS proofs",
		Long:  `Verifies a registered agent from public data only (discovery DNS, transparency log inclusion proof, signed checkpoint, TLS certificate, and DANE).`,
		Example: `  # Check an agent's verification verdict and proofs
  steamer ans check f746e778-9c72-410d-9177-e0d43fd78f0b

  # Output full verification checks as JSON
  steamer ans check f746e778-9c72-410d-9177-e0d43fd78f0b --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.newClient()
			if err != nil {
				return err
			}

			agentID := args[0]
			ctx, cancel := context.WithTimeout(cmd.Context(), defaultRequestTimeout)
			defer cancel()

			res, err := client.CheckANSAgent(ctx, agentID)
			if err != nil {
				return fmt.Errorf("checking ANS agent %q: %w", agentID, err)
			}

			if outputJSON {
				return printJSON(cmd.OutOrStdout(), res)
			}

			renderANSVerdict(cmd.OutOrStdout(), "", "", res.Verdict, res.Proofs, res.Log, res.Checks)
			return nil
		},
	}

	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output verification result in JSON format")
	return cmd
}

func newANSCertsCmd(app *cliApp) *cobra.Command {
	var (
		outDir     string
		outputJSON bool
	)

	cmd := &cobra.Command{
		Use:   "certs <agent-id>",
		Short: "Fetch an agent's attested identity certificates",
		Long:  `Retrieves the agent's attested identity certificates (newest first), including SHA-256 fingerprints, JWS algorithm, x5c header values, and PEM certificates. Optionally writes the newest certificate to --out-dir/identity.pem atomically.`,
		Example: `  # Inspect identity certificates for an agent
  steamer ans certs dd31b44e-2546-4a7c-af0d-313a8c8e8bb1

  # Save newest identity certificate PEM to ./certs/identity.pem
  steamer ans certs dd31b44e-2546-4a7c-af0d-313a8c8e8bb1 --out-dir ./certs`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.newClient()
			if err != nil {
				return err
			}

			agentID := args[0]
			ctx, cancel := context.WithTimeout(cmd.Context(), defaultRequestTimeout)
			defer cancel()

			res, err := client.FetchANSCertificates(ctx, agentID)
			if err != nil {
				return fmt.Errorf("fetching ANS certificates for %q: %w", agentID, err)
			}

			var savedPath string
			if trimmedDir := strings.TrimSpace(outDir); trimmedDir != "" && len(res.IdentityCertificates) > 0 && res.IdentityCertificates[0].CertificatePEM != "" {
				if err := os.MkdirAll(trimmedDir, 0o700); err != nil {
					return fmt.Errorf("creating output directory %q: %w", trimmedDir, err)
				}
				root, err := os.OpenRoot(trimmedDir)
				if err != nil {
					return fmt.Errorf("opening output directory %q: %w", trimmedDir, err)
				}
				defer func() { _ = root.Close() }()

				pemData := res.IdentityCertificates[0].CertificatePEM
				if res.IdentityCertificates[0].ChainPEM != "" {
					pemData = res.IdentityCertificates[0].ChainPEM
				}
				if _, err := writeFileIfChangedAtomic(root, "identity.pem", []byte(pemData), 0o644); err != nil {
					return fmt.Errorf("writing identity certificate: %w", err)
				}
				savedPath = filepath.Join(trimmedDir, "identity.pem")
			}

			if outputJSON {
				return printJSON(cmd.OutOrStdout(), res)
			}

			out := cmd.OutOrStdout()
			_, _ = fmt.Fprintf(out, "%s %s (%s)\n",
				theme.Accent.Render("ANS Name:"),
				theme.Sanitize(res.ANSName),
				theme.ID.Render(theme.Sanitize(res.AgentID)),
			)
			if res.IdentityRootURL != "" {
				_, _ = fmt.Fprintf(out, "%s %s\n", theme.Muted.Render("Root CA:"), theme.Sanitize(res.IdentityRootURL))
			}
			for i, cert := range res.IdentityCertificates {
				label := fmt.Sprintf("Cert #%d", i+1)
				if cert.Newest || i == 0 {
					label += " (newest)"
				}
				_, _ = fmt.Fprintf(out, "\n%s\n", theme.Accent.Render(label))
				_, _ = fmt.Fprintf(out, "  Fingerprint: %s\n", theme.Sanitize(cert.Fingerprint))
				if cert.KeyType != "" || cert.SignsWith != "" {
					_, _ = fmt.Fprintf(out, "  Key / Alg:   %s / %s\n", theme.Sanitize(cert.KeyType), theme.Sanitize(cert.SignsWith))
				}
				if cert.ValidTo != "" {
					_, _ = fmt.Fprintf(out, "  Valid To:    %s\n", theme.Sanitize(cert.ValidTo))
				}
			}
			if savedPath != "" {
				_, _ = fmt.Fprintf(out, "\n%s\n", theme.Pass.Render(fmt.Sprintf("Saved identity certificate to %s", theme.Sanitize(savedPath))))
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&outDir, "out-dir", "", "Optional directory to atomically write newest identity.pem (0644)")
	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output certificate bundle in JSON format")
	return cmd
}

func newANSEnableDNSSECCmd(app *cliApp) *cobra.Command {
	var (
		dryRun     bool
		outputJSON bool
	)

	cmd := &cobra.Command{
		Use:   "enable-dnssec <agent-id>",
		Short: "Enable DNSSEC for an agent's Porkbun domain",
		Long:  `Signs the agent domain's DNS zone and publishes the DS record at the registry in one step.`,
		Example: `  # Preview DNSSEC enablement
  steamer ans enable-dnssec f746e778-9c72-410d-9177-e0d43fd78f0b --dry-run

  # Enable DNSSEC for the agent's domain
  steamer ans enable-dnssec f746e778-9c72-410d-9177-e0d43fd78f0b`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.newClient()
			if err != nil {
				return err
			}

			agentID := args[0]
			ctx, cancel := context.WithTimeout(cmd.Context(), defaultRequestTimeout)
			defer cancel()

			res, err := client.EnableANSDNSSEC(ctx, agentID, dryRun)
			if err != nil {
				return fmt.Errorf("enabling DNSSEC for ANS agent %q: %w", agentID, err)
			}

			if outputJSON {
				return printJSON(cmd.OutOrStdout(), res)
			}

			msg := res.Message
			if msg == "" {
				msg = fmt.Sprintf("DNSSEC enabled for %s", res.Domain)
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), theme.Pass.Render(theme.Sanitize(msg)))
			return err
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview changes without modifying DNSSEC")
	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output result in JSON format")
	return cmd
}

func newANSRotateIdentityCmd(app *cliApp) *cobra.Command {
	var (
		csrPath    string
		dryRun     bool
		outputJSON bool
	)

	cmd := &cobra.Command{
		Use:   "rotate-identity <agent-id>",
		Short: "Re-issue an agent's identity certificate against a new key",
		Long:  `Issues a new identity certificate for an existing agent using a new PEM CSR (ECDSA P-256/P-384 with matching URI SAN) without changing its ans:// name or version.`,
		Example: `  # Rotate an agent's identity certificate
  steamer ans rotate-identity dd31b44e-2546-4a7c-af0d-313a8c8e8bb1 --csr ./new-identity.csr

  # Dry-run key rotation
  steamer ans rotate-identity dd31b44e-2546-4a7c-af0d-313a8c8e8bb1 --csr ./new-identity.csr --dry-run --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			csrPEM, err := readPEMFile("csr", csrPath)
			if err != nil {
				return err
			}

			client, err := app.newClient()
			if err != nil {
				return err
			}

			agentID := args[0]
			ctx, cancel := context.WithTimeout(cmd.Context(), defaultRequestTimeout)
			defer cancel()

			res, err := client.RotateANSIdentity(ctx, agentID, csrPEM, dryRun)
			if err != nil {
				return fmt.Errorf("rotating identity for ANS agent %q: %w", agentID, err)
			}

			if outputJSON {
				return printJSON(cmd.OutOrStdout(), res)
			}

			out := cmd.OutOrStdout()
			_, _ = fmt.Fprintln(out, theme.Pass.Render(fmt.Sprintf(
				"Rotated identity certificate for %s (CSR status: %s)",
				theme.Sanitize(res.ANSName),
				theme.Sanitize(res.CSRStatus),
			)))
			if res.Note != "" {
				_, _ = fmt.Fprintln(out, theme.Muted.Render(theme.Sanitize(res.Note)))
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&csrPath, "csr", "", "Path to new PEM identity CSR file (required)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview rotation without issuing a certificate")
	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output result in JSON format")
	_ = cmd.MarkFlagRequired("csr")
	return cmd
}

func newANSRevokeCmd(app *cliApp) *cobra.Command {
	var (
		reason     string
		comments   string
		dryRun     bool
		yes        bool
		outputJSON bool
	)

	cmd := &cobra.Command{
		Use:   "revoke <agent-id>",
		Short: "Permanently revoke an AI agent in the ANS transparency log",
		Long:  `Seals a permanent, public revocation into Porkbun's transparency log and removes its discovery DNS records on Porkbun nameservers. Prompts for confirmation unless --dry-run or --yes is provided.`,
		Example: `  # Preview revoking an agent
  steamer ans revoke f746e778-9c72-410d-9177-e0d43fd78f0b --dry-run

  # Permanently revoke an agent non-interactively
  steamer ans revoke f746e778-9c72-410d-9177-e0d43fd78f0b --reason KEY_COMPROMISE --yes --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.newClient()
			if err != nil {
				return err
			}

			agentID := args[0]
			if !dryRun {
				prompt := fmt.Sprintf("Permanently revoke ANS agent %s (reason: %s)?", agentID, reason)
				confirmed, confirmErr := confirmAction(cmd, prompt, yes)
				if confirmErr != nil {
					return confirmErr
				}
				if !confirmed {
					return nil
				}
			}

			ctx, cancel := context.WithTimeout(cmd.Context(), defaultRequestTimeout)
			defer cancel()

			res, err := client.RevokeANSAgent(ctx, agentID, porkbun.ANSRevokeRequest{
				Reason:   reason,
				Comments: comments,
				DryRun:   dryRun,
				Confirm:  "revoke",
			})
			if err != nil {
				return fmt.Errorf("revoking ANS agent %q: %w", agentID, err)
			}

			if outputJSON {
				return printJSON(cmd.OutOrStdout(), res)
			}

			out := cmd.OutOrStdout()
			_, _ = fmt.Fprintln(out, theme.Pass.Render(fmt.Sprintf(
				"Revoked ANS agent %s (status: %s)",
				theme.ID.Render(theme.Sanitize(agentID)),
				theme.Sanitize(res.AgentStatus),
			)))
			for _, rec := range res.ManualDNSCleanup {
				_, _ = fmt.Fprintf(out, "  %s %s\n", theme.Warn.Render("Manual DNS cleanup:"), theme.Sanitize(rec))
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&reason, "reason", "CESSATION_OF_OPERATION", "Revocation reason (CESSATION_OF_OPERATION, KEY_COMPROMISE, AFFILIATION_CHANGED, SUPERSEDED, PRIVILEGE_WITHDRAWN)")
	cmd.Flags().StringVar(&comments, "comments", "", "Optional revocation comments (max 200 chars)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview revocation without mutating registry or DNS")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip interactive confirmation prompt")
	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output result in JSON format")
	return cmd
}

func newANSSearchCmd(app *cliApp) *cobra.Command {
	var (
		tags         []string
		capabilities []string
		pageSize     int
		pageToken    string
		outputJSON   bool
	)

	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search Porkbun's public AI agent directory",
		Long:  `Searches active agents registered in Porkbun's ANS directory by name, description, tags, or capabilities.`,
		Example: `  # Search the ANS directory
  steamer ans search "domain search"

  # Filter by tag and output JSON
  steamer ans search dns --tag mcp --page-size 10 --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.newClient()
			if err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(cmd.Context(), defaultRequestTimeout)
			defer cancel()

			res, err := client.SearchANSAgents(ctx, porkbun.ANSSearchRequest{
				Query:        args[0],
				Tags:         tags,
				Capabilities: capabilities,
				PageSize:     pageSize,
				PageToken:    pageToken,
			})
			if err != nil {
				return fmt.Errorf("searching ANS directory: %w", err)
			}

			if outputJSON {
				return printJSON(cmd.OutOrStdout(), res)
			}

			out := cmd.OutOrStdout()
			if len(res.Results) == 0 {
				_, err = fmt.Fprintln(out, "No matching ANS agents found.")
				return err
			}

			for _, item := range res.Results {
				name := item.DisplayName
				if name == "" {
					name = item.ANSName
				}
				_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render(theme.Sanitize(name)), theme.ID.Render(theme.Sanitize(item.ANSName)))
				if item.Description != "" {
					_, _ = fmt.Fprintf(out, "  %s\n", theme.Sanitize(item.Description))
				}
				if item.AgentURL != "" {
					_, _ = fmt.Fprintf(out, "  %s %s\n", theme.Muted.Render("URL:"), theme.Sanitize(item.AgentURL))
				}
				_, _ = fmt.Fprintln(out)
			}
			if res.PageToken != "" {
				_, _ = fmt.Fprintf(out, "%s %s\n", theme.Muted.Render("Next page token:"), theme.Sanitize(res.PageToken))
			}
			return nil
		},
	}

	cmd.Flags().StringSliceVar(&tags, "tag", nil, "Filter to agents with any of these tags")
	cmd.Flags().StringSliceVar(&capabilities, "capability", nil, "Filter to agents with any of these capabilities")
	cmd.Flags().IntVar(&pageSize, "page-size", 20, "Number of results per page (1-100)")
	cmd.Flags().StringVar(&pageToken, "page-token", "", "Pagination token from a previous search")
	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output search results in JSON format")
	return cmd
}

func newANSVerifyHostCmd(app *cliApp) *cobra.Command {
	var (
		agentVersion string
		outputJSON   bool
	)

	cmd := &cobra.Command{
		Use:   "verify-host <host>",
		Short: "Publicly verify any ANS agent by hostname (no API key needed)",
		Long:  `Independently verifies any ANS agent hostname from public DNS, trusted transparency logs, TLS certificates, and DANE. Does not require Porkbun API credentials.`,
		Example: `  # Verify an agent hostname publicly
  steamer ans verify-host myagent.example.com

  # Verify a specific published version as JSON
  steamer ans verify-host myagent.example.com --version 1.0.0 --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client := app.newPublicClient()
			host := args[0]

			ctx, cancel := context.WithTimeout(cmd.Context(), defaultRequestTimeout)
			defer cancel()

			res, err := client.VerifyANSHost(ctx, host, agentVersion)
			if err != nil {
				return fmt.Errorf("verifying ANS host %q: %w", host, err)
			}

			if outputJSON {
				return printJSON(cmd.OutOrStdout(), res)
			}

			renderANSVerdict(cmd.OutOrStdout(), res.Host, res.ANSName, res.Verdict, res.Proofs, res.Log, res.Checks)
			return nil
		},
	}

	cmd.Flags().StringVar(&agentVersion, "version", "", "Specific published version to verify")
	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output verification result in JSON format")
	return cmd
}

func newANSVerifyArtifactCmd(app *cliApp) *cobra.Command {
	var (
		fresh      bool
		outputJSON bool
	)

	cmd := &cobra.Command{
		Use:   "verify-artifact <url>",
		Short: "Publicly verify content provenance for any published URL (no API key needed)",
		Long:  `Discovers whether an AI agent claims authorship of the given HTTPS URL and whether the served bytes match its signed manifest. Does not require Porkbun API credentials.`,
		Example: `  # Verify provenance of a published URL
  steamer ans verify-artifact https://example.com/guide.html

  # Bypass cache and output JSON
  steamer ans verify-artifact https://example.com/guide.html --fresh --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client := app.newPublicClient()
			targetURL := args[0]

			ctx, cancel := context.WithTimeout(cmd.Context(), defaultRequestTimeout)
			defer cancel()

			res, err := client.VerifyANSArtifact(ctx, targetURL, fresh)
			if err != nil {
				return fmt.Errorf("verifying artifact %q: %w", targetURL, err)
			}

			if outputJSON {
				return printJSON(cmd.OutOrStdout(), res)
			}

			out := cmd.OutOrStdout()
			provStyle := theme.Muted
			switch res.Provenance {
			case "verified":
				provStyle = theme.Pass
			case "altered":
				provStyle = theme.Fail
			case "unclaimed", "inconclusive":
				provStyle = theme.Warn
			}

			_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("URL:"), theme.Sanitize(res.URL))
			_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("Provenance:"), provStyle.Render(theme.Sanitize(res.Provenance)))
			if res.DiscoveredVia != "" {
				_, _ = fmt.Fprintf(out, "%s %s\n", theme.Muted.Render("Discovered via:"), theme.Sanitize(res.DiscoveredVia))
			}
			if res.ManifestURL != "" {
				_, _ = fmt.Fprintf(out, "%s %s\n", theme.Muted.Render("Manifest:"), theme.Sanitize(res.ManifestURL))
			}
			if res.SignedBy != nil && res.SignedBy.ANSName != "" {
				_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("Signed by:"), theme.Sanitize(res.SignedBy.ANSName))
			}
			if res.SHA256 != "" {
				_, _ = fmt.Fprintf(out, "%s %s\n", theme.Muted.Render("SHA-256:"), theme.Sanitize(res.SHA256))
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&fresh, "fresh", false, "Bypass cache and re-verify now")
	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output provenance result in JSON format")
	return cmd
}

func newANSVerifyManifestCmd(app *cliApp) *cobra.Command {
	var (
		skipArtifacts bool
		fresh         bool
		outputJSON    bool
	)

	cmd := &cobra.Command{
		Use:   "verify-manifest <url>",
		Short: "Publicly verify a signed agent provenance manifest URL (no API key needed)",
		Long:  `Verifies a signed JSON manifest (JWS over RFC 8785 JCS) against public DNS and transparency logs, and optionally hashes all listed artifacts. Does not require Porkbun API credentials.`,
		Example: `  # Verify a signed provenance manifest and its listed artifacts
  steamer ans verify-manifest https://example.com/.well-known/apm.json

  # Verify signature only (skip hashing listed artifacts)
  steamer ans verify-manifest https://example.com/.well-known/apm.json --skip-artifacts --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client := app.newPublicClient()
			targetURL := args[0]

			ctx, cancel := context.WithTimeout(cmd.Context(), defaultRequestTimeout)
			defer cancel()

			res, err := client.VerifyANSManifest(ctx, targetURL, !skipArtifacts, fresh)
			if err != nil {
				return fmt.Errorf("verifying manifest %q: %w", targetURL, err)
			}

			if outputJSON {
				return printJSON(cmd.OutOrStdout(), res)
			}

			out := cmd.OutOrStdout()
			verdict := theme.Fail.Render("INVALID")
			switch {
			case res.Inconclusive:
				verdict = theme.Warn.Render("INCONCLUSIVE")
			case res.Authentic:
				verdict = theme.Pass.Render("AUTHENTIC")
			}

			_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("Manifest:"), theme.Sanitize(targetURL))
			_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("Signature:"), verdict)
			if res.ArtifactsOK != nil {
				artStatus := theme.Fail.Render("MISMATCH")
				if *res.ArtifactsOK {
					artStatus = theme.Pass.Render("OK")
				}
				_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("Artifacts:"), artStatus)
			}
			if res.SignedBy != nil && res.SignedBy.ANSName != "" {
				_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("Signed by:"), theme.Sanitize(res.SignedBy.ANSName))
			}
			if res.ManifestSHA256 != "" {
				_, _ = fmt.Fprintf(out, "%s %s\n", theme.Muted.Render("SHA-256:"), theme.Sanitize(res.ManifestSHA256))
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&skipArtifacts, "skip-artifacts", false, "Skip fetching and hashing files listed in the manifest")
	cmd.Flags().BoolVar(&fresh, "fresh", false, "Bypass cache and re-verify now")
	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output verification result in JSON format")
	return cmd
}

func readPEMFile(flagName, rawPath string) (string, error) {
	cleaned := strings.TrimSpace(rawPath)
	if cleaned == "" {
		return "", fmt.Errorf("invalid --%s: path must not be empty", flagName)
	}
	dir := filepath.Dir(cleaned)
	name, err := cleanFilename(flagName, filepath.Base(cleaned))
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", fmt.Errorf("opening directory for --%s %q: %w", flagName, rawPath, err)
	}
	defer func() { _ = root.Close() }()

	data, err := root.ReadFile(name)
	if err != nil {
		return "", fmt.Errorf("reading --%s %q: %w", flagName, rawPath, err)
	}
	return string(data), nil
}

func ansStatusStyle(status string) lipgloss.Style {
	switch strings.ToUpper(status) {
	case "ACTIVE", "PASS":
		return theme.Pass
	case "REVOKED", "FAIL":
		return theme.Fail
	default:
		return theme.Warn
	}
}

func renderANSDNSResults(out io.Writer, results []porkbun.ANSDNSResult) {
	for _, r := range results {
		pub := theme.Warn.Render("manual")
		if r.Published {
			pub = theme.Pass.Render("published")
		}
		_, _ = fmt.Fprintf(out, "  [%s] %s %s %s\n",
			pub,
			theme.Muted.Render(theme.Sanitize(r.Type)),
			theme.Sanitize(r.Name),
			theme.Sanitize(r.Value),
		)
	}
}

func renderANSVerdict(out io.Writer, host, ansName, verdict string, proofs porkbun.ANSProofs, log *porkbun.ANSTransparencyLog, checks []porkbun.ANSCheckItem) {
	if host != "" {
		_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("Host:"), theme.Sanitize(host))
	}
	if ansName != "" {
		_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("ANS Name:"), theme.Sanitize(ansName))
	}
	_, _ = fmt.Fprintf(out, "%s %s\n", theme.Accent.Render("Verdict:"), ansStatusStyle(verdict).Render(theme.Sanitize(verdict)))
	_, _ = fmt.Fprintf(out, "%s identity=%s  liveness=%s  possession=%s\n",
		theme.Accent.Render("Proofs:"),
		ansStatusStyle(proofs.Identity).Render(theme.Sanitize(proofs.Identity)),
		ansStatusStyle(proofs.Liveness).Render(theme.Sanitize(proofs.Liveness)),
		ansStatusStyle(proofs.Possession).Render(theme.Sanitize(proofs.Possession)),
	)
	if log != nil && log.Host != "" {
		_, _ = fmt.Fprintf(out, "%s %s (%s)\n",
			theme.Muted.Render("Transparency Log:"),
			theme.Sanitize(log.Host),
			theme.Sanitize(log.Registry),
		)
	}
	for _, chk := range checks {
		_, _ = fmt.Fprintf(out, "  - %s: %s %s\n",
			theme.Sanitize(chk.ID),
			ansStatusStyle(chk.Status).Render(theme.Sanitize(chk.Status)),
			theme.Muted.Render(theme.Sanitize(chk.Message)),
		)
	}
}
