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

// Package tui provides the terminal user interface for steamer.
package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ghchinoy/steamer/internal/porkbun"
	"github.com/ghchinoy/steamer/internal/theme"
)

const (
	defaultViewportHeight = 24
	domainsChromeLines    = 7
	recordsChromeLines    = 8
)

// DomainClient fetches domains and DNS records for the TUI.
type DomainClient interface {
	ListDomains(ctx context.Context) ([]porkbun.Domain, error)
	RetrieveRecords(ctx context.Context, domain string) ([]porkbun.DNSRecord, error)
}

type state int

const (
	viewDomains state = iota
	viewRecords
)

// Model is the Bubble Tea model for the steamer TUI.
type Model struct {
	client       DomainClient
	newContext   func() (context.Context, context.CancelFunc)
	cancelFetch  context.CancelFunc
	state        state
	domains      []porkbun.Domain
	records      []porkbun.DNSRecord
	recordsCache map[string][]porkbun.DNSRecord
	cursor       int
	domainCursor int
	offset       int
	height       int
	err          error
	loading      bool
	domain       string // currently viewed domain
}

// NewModel creates a new TUI model.
func NewModel(client DomainClient, initialDomain string, newContext func() (context.Context, context.CancelFunc)) Model {
	if newContext == nil {
		newContext = func() (context.Context, context.CancelFunc) {
			return context.TODO(), func() {}
		}
	}
	initialState := viewDomains
	if initialDomain != "" {
		initialState = viewRecords
	}
	return Model{
		client:       client,
		newContext:   newContext,
		state:        initialState,
		recordsCache: make(map[string][]porkbun.DNSRecord),
		height:       defaultViewportHeight,
		loading:      true,
		domain:       initialDomain,
	}
}

// Init initializes the TUI.
func (m Model) Init() tea.Cmd {
	ctx, cancel := m.newContext()
	if m.domain != "" {
		return m.fetchRecordsCmd(ctx, cancel, m.domain)
	}
	return m.fetchDomainsCmd(ctx, cancel)
}

// Update handles messages and updates the model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Height > 0 {
			m.height = msg.Height
			m.syncViewport()
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.cancelActiveFetch()
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				m.syncViewport()
			}
		case "down", "j":
			if m.cursor < m.activeLen()-1 {
				m.cursor++
				m.syncViewport()
			}
		case "enter":
			if m.state == viewDomains && len(m.domains) > 0 {
				m.cancelActiveFetch()
				m.domainCursor = m.cursor
				m.domain = m.domains[m.cursor].Domain
				m.state = viewRecords
				m.cursor = 0
				m.offset = 0
				m.err = nil
				if cached, ok := m.recordsCache[m.domain]; ok {
					m.records = cached
					m.loading = false
					return m, nil
				}
				m.records = nil
				m.loading = true
				ctx, cancel := m.newContext()
				m.cancelFetch = cancel
				return m, m.fetchRecordsCmd(ctx, cancel, m.domain)
			}
		case "r":
			m.cancelActiveFetch()
			m.err = nil
			m.loading = true
			if m.state == viewRecords && m.domain != "" {
				ctx, cancel := m.newContext()
				m.cancelFetch = cancel
				return m, m.fetchRecordsCmd(ctx, cancel, m.domain)
			}
			ctx, cancel := m.newContext()
			m.cancelFetch = cancel
			return m, m.fetchDomainsCmd(ctx, cancel)
		case "esc", "backspace":
			if m.state == viewRecords {
				m.cancelActiveFetch()
				m.state = viewDomains
				m.cursor = min(m.domainCursor, max(0, len(m.domains)-1))
				m.offset = 0
				m.loading = false
				m.err = nil
				m.records = nil
				m.syncViewport()
			}
		}

	case domainsMsg:
		m.cancelFetch = nil
		m.loading = false
		m.domains = msg
		m.cursor = min(m.cursor, max(0, len(m.domains)-1))
		m.syncViewport()
	case recordsMsg:
		if m.recordsCache == nil {
			m.recordsCache = make(map[string][]porkbun.DNSRecord)
		}
		m.recordsCache[msg.domain] = msg.records
		// Ignore late responses for domains no longer active in the view.
		if m.state != viewRecords || msg.domain != m.domain {
			return m, nil
		}
		m.cancelFetch = nil
		m.loading = false
		m.records = msg.records
		m.cursor = min(m.cursor, max(0, len(m.records)-1))
		m.syncViewport()
	case errorMsg:
		if errors.Is(msg.err, context.Canceled) {
			return m, nil
		}
		if msg.domain != "" && (m.state != viewRecords || msg.domain != m.domain) {
			return m, nil
		}
		m.cancelFetch = nil
		m.loading = false
		m.err = msg.err
	}

	return m, nil
}

// View renders the TUI.
func (m Model) View() string {
	if m.err != nil {
		return theme.Fail.Render(fmt.Sprintf("Error: %s", theme.Sanitize(m.err.Error()))) + "\n\nPress q to quit."
	}

	if m.loading {
		return theme.Muted.Render("Loading...")
	}

	if m.state == viewDomains {
		return m.renderDomainsView()
	}
	return m.renderRecordsView()
}

func (m Model) renderDomainsView() string {
	var b strings.Builder
	b.WriteString(theme.Title.Render("STEAMER - Porkbun Manager"))
	b.WriteString("\n\nYour Domains:\n\n")

	start, end := m.viewportBounds(len(m.domains), domainsChromeLines)
	for i := start; i < end; i++ {
		safeDomain := theme.Sanitize(m.domains[i].Domain)
		line := fmt.Sprintf("  %s", safeDomain)
		if m.cursor == i {
			line = theme.Selected.Render(fmt.Sprintf("> %s", safeDomain))
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}

	if end-start < len(m.domains) {
		b.WriteByte('\n')
		b.WriteString(theme.Muted.Render(fmt.Sprintf("Showing %d-%d of %d domains", start+1, end, len(m.domains))))
	}

	b.WriteString("\n")
	b.WriteString(theme.Muted.Render("(j/k: navigate, enter: view records, r: refresh, q: quit)"))
	return b.String()
}

func (m Model) renderRecordsView() string {
	var b strings.Builder
	b.WriteString(theme.Title.Render("STEAMER - Porkbun Manager"))
	fmt.Fprintf(&b, "\n\nDNS Records for %s:\n\n", theme.Sanitize(m.domain))
	fmt.Fprintf(&b, "%-10s %-25s %-10s %-30s\n", "ID", "NAME", "TYPE", "CONTENT")

	start, end := m.viewportBounds(len(m.records), recordsChromeLines)
	for i := start; i < end; i++ {
		r := m.records[i]
		row := fmt.Sprintf("%-10s %-25s %-10s %-30s",
			theme.Sanitize(string(r.ID)),
			theme.Sanitize(r.Name),
			theme.Sanitize(r.Type),
			theme.Sanitize(r.Content),
		)
		line := "  " + row
		if m.cursor == i {
			line = theme.Selected.Render("> " + row)
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}

	if end-start < len(m.records) {
		b.WriteByte('\n')
		b.WriteString(theme.Muted.Render(fmt.Sprintf("Showing %d-%d of %d records", start+1, end, len(m.records))))
	}

	b.WriteString("\n")
	b.WriteString(theme.Muted.Render("(j/k: navigate, r: refresh, esc: back to domains, q: quit)"))
	return b.String()
}

func (m Model) activeLen() int {
	if m.state == viewRecords {
		return len(m.records)
	}
	return len(m.domains)
}

func (m Model) visibleRows(chromeLines int) int {
	h := m.height
	if h <= 0 {
		h = defaultViewportHeight
	}
	return max(1, h-chromeLines)
}

func (m *Model) syncViewport() {
	chrome := domainsChromeLines
	total := len(m.domains)
	if m.state == viewRecords {
		chrome = recordsChromeLines
		total = len(m.records)
	}
	if total == 0 {
		m.offset = 0
		return
	}
	visible := m.visibleRows(chrome)
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+visible {
		m.offset = m.cursor - visible + 1
	}
	maxOffset := max(0, total-visible)
	if m.offset > maxOffset {
		m.offset = maxOffset
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

func (m Model) viewportBounds(total, chromeLines int) (int, int) {
	if total == 0 {
		return 0, 0
	}
	visible := m.visibleRows(chromeLines)
	start := min(max(0, m.offset), max(0, total-1))
	end := min(total, start+visible)
	return start, end
}

func (m *Model) cancelActiveFetch() {
	if m.cancelFetch != nil {
		m.cancelFetch()
		m.cancelFetch = nil
	}
}

type domainsMsg []porkbun.Domain

type recordsMsg struct {
	domain  string
	records []porkbun.DNSRecord
}

type errorMsg struct {
	domain string
	err    error
}

func (m Model) fetchDomainsCmd(ctx context.Context, cancel context.CancelFunc) tea.Cmd {
	return func() tea.Msg {
		if cancel != nil {
			defer cancel()
		}

		domains, err := m.client.ListDomains(ctx)
		if err != nil {
			return errorMsg{err: err}
		}
		return domainsMsg(domains)
	}
}

func (m Model) fetchRecordsCmd(ctx context.Context, cancel context.CancelFunc, domain string) tea.Cmd {
	return func() tea.Msg {
		if cancel != nil {
			defer cancel()
		}

		records, err := m.client.RetrieveRecords(ctx, domain)
		if err != nil {
			return errorMsg{domain: domain, err: err}
		}
		return recordsMsg{domain: domain, records: records}
	}
}
