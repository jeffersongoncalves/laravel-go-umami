// Package umami renders the Umami Analytics script for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same umami group as the PHP package.
// [Render] returns the HTML for your layout, [Script] renders given settings.
package umami

import (
	"context"
	"fmt"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the umami settings group.
type Settings struct {
	// WebsiteID is the website ID. Empty = no script.
	WebsiteID *string `json:"website_id"`
	// HostAnalytics is where script.js is served from.
	HostAnalytics string `json:"host_analytics"`
	// HostURL is data-host-url: where events are sent, when not HostAnalytics.
	HostURL   *string `json:"host_url"`
	AutoTrack bool    `json:"auto_track"`
	// Domains is data-domains: only track on these (comma-separated).
	Domains *string `json:"domains"`
	// Tag is data-tag.
	Tag           *string `json:"tag"`
	ExcludeSearch bool    `json:"exclude_search"`
	ExcludeHash   bool    `json:"exclude_hash"`
}

// Group is the settings group, the same as the PHP package's.
func (Settings) Group() string { return "umami" }

// Defaults are the PHP settings migration's values, used for properties without a row.
func (Settings) Defaults() Settings {
	return Settings{HostAnalytics: "https://cloud.umami.is", AutoTrack: true}
}

// Script returns the Umami <script>, or "" without a website ID.
// nonce is the CSP nonce, "" for none.
func Script(s Settings, nonce string) template.HTML {
	id := deref(s.WebsiteID)
	if id == "" {
		return ""
	}
	var optional strings.Builder
	for _, o := range []struct {
		name  string
		value *string
	}{{"host-url", s.HostURL}, {"domains", s.Domains}, {"tag", s.Tag}} {
		if value := deref(o.value); value != "" {
			fmt.Fprintf(&optional, ` data-%s="%s"`, o.name, e(value))
		}
	}
	return template.HTML(fmt.Sprintf(`<script%s async defer data-website-id="%s" src="%s/script.js"%s data-auto-track="%t" data-exclude-search="%t" data-exclude-hash="%t"></script>`,
		nonceAttribute(nonce), e(id), e(s.HostAnalytics), optional.String(), s.AutoTrack, s.ExcludeSearch, s.ExcludeHash))
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce], set by
// e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes, like Blade's {{ }}.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
