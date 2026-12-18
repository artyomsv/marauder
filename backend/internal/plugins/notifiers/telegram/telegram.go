// Package telegram implements a notifier plugin that sends messages via
// the Telegram Bot API.
//
// Users create a bot with @BotFather, obtain a token, start a chat, and
// record their chat ID. Marauder then sends short notifications on topic
// updates or failures.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/events"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
)

// Config is the stored config for this notifier.
type Config struct {
	BotToken string `json:"bot_token"`
	ChatID   string `json:"chat_id"`
}

type plugin struct {
	http *http.Client
}

func init() {
	registry.RegisterNotifier(&plugin{http: &http.Client{Timeout: 10 * time.Second}})
}

func (p *plugin) Name() string        { return "telegram" }
func (p *plugin) DisplayName() string { return "Telegram" }

func (p *plugin) ConfigSchema() map[string]any {
	return map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"bot_token": map[string]any{"type": "string", "title": "Bot token", "format": "password"},
			"chat_id":   map[string]any{"type": "string", "title": "Chat ID"},
		},
		"required": []string{"bot_token", "chat_id"},
	}
}

func (p *plugin) Test(ctx context.Context, rawConfig []byte) error {
	return p.Send(ctx, rawConfig, domain.Message{
		Title:    "Marauder",
		Body:     "Test notification - your Telegram integration is working.",
		Event:    testEventKey,
		Severity: "info",
	})
}

func (p *plugin) Send(ctx context.Context, rawConfig []byte, msg domain.Message) error {
	var c Config
	if err := json.Unmarshal(rawConfig, &c); err != nil {
		return fmt.Errorf("bad config: %w", err)
	}
	if c.BotToken == "" || c.ChatID == "" {
		return errors.New("bot_token and chat_id are required")
	}
	body := map[string]any{
		"chat_id":    c.ChatID,
		"text":       formatMessage(msg),
		"parse_mode": "HTML",
	}
	buf, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.telegram.org/bot"+c.BotToken+"/sendMessage", bytes.NewReader(buf))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("telegram: %d %s", resp.StatusCode, string(b))
	}
	return nil
}

// eventIcons marks what happened in the message head. Telegram's HTML parse
// mode has no text colour, so the icon carries both roles: the event marker
// and the colour cue (blue-ish actions, green done, red failure, amber
// warning). Keyed on the canonical events.Type — plus the plugin-local
// "test" key Test() stamps its own message with, which is deliberately not
// an events.Type (nothing to check, nothing to record). A message with an
// unknown or empty Event renders without an icon.
var eventIcons = map[string]string{
	string(events.ReleaseFound):      "🆕",
	string(events.DownloadSubmitted): "📤",
	string(events.DownloadCompleted): "✅",
	string(events.ImportCompleted):   "📺",
	string(events.ImportBlocked):     "⛔",
	string(events.CheckFailed):       "⚠️",
	string(events.SessionExpired):    "🔑",
	string(events.SeriesMissing):     "🕓",
	string(events.SeriesReturned):    "↩️",
	string(events.TopicRemoved):      "🗑️",
	string(events.TopicPaused):       "⏸️",
	string(events.CleanupHeld):       "✋",
	testEventKey:                     "🧪",
}

// testEventKey is the Event value a notifier's own Test() message carries.
// Not an events.Type: it exists only so the formatter can draw the test
// marker, and is free-form precisely because no event taxonomy entry backs
// it. Shared by the map above and Test() so the two cannot drift.
const testEventKey = "test"

// severityIcons prefix the head only for non-info severities, so a problem
// stands out in a chat list without reading the title while ordinary
// updates stay compact.
var severityIcons = map[string]string{
	"warn":  "🟡",
	"error": "🔴",
}

// formatMessage renders for Telegram's HTML parse mode. HTML is used instead
// of (legacy) Markdown because tracker URLs and release titles routinely
// contain _/*/[ — in Markdown mode an unbalanced metacharacter makes the Bot
// API reject the whole message with 400 "can't parse entities", silently
// dropping the notification. html.EscapeString is a complete escape for the
// HTML entity set, so any title/body/URL renders verbatim.
//
// Layout: one head line (severity dot + event icon + bold title), blank
// lines separating body, the author-update block, and a single footer line
// of links, so long release titles don't read as one wall of text.
func formatMessage(m domain.Message) string {
	s := headLine(m) + "\n\n" + html.EscapeString(m.Body)
	if m.AuthorComment != "" {
		s += "\n\n💬 <i>" + html.EscapeString(m.AuthorComment) + "</i>"
	}
	var links []string
	if m.SourceURL != "" {
		links = append(links, linkOrLabel("Source", m.SourceURL))
	}
	if m.Link != "" {
		links = append(links, linkOrLabel("Marauder", m.Link))
	}
	if len(links) > 0 {
		s += "\n\n" + strings.Join(links, " · ")
	}
	return s
}

// headLine is the message head: a severity dot for warn/error, the event
// icon, then the bold title. The markers sit outside the bold run so
// copying the title out of the chat yields clean text.
func headLine(m domain.Message) string {
	var prefix string
	if dot, ok := severityIcons[m.Severity]; ok {
		prefix += dot + " "
	}
	if icon, ok := eventIcons[m.Event]; ok {
		prefix += icon + " "
	}
	return prefix + "<b>" + html.EscapeString(m.Title) + "</b>"
}

// linkOrLabel renders a URL as a short <a> anchor when Telegram will accept
// it, else as a labeled plain URL. Telegram rejects href targets whose host
// has no dot (localhost, bare docker service names) with a 400 that drops
// the whole message — those must stay plain text (and Telegram won't
// auto-link them either, but the notification survives).
func linkOrLabel(label, raw string) string {
	if u, err := url.Parse(raw); err == nil &&
		(u.Scheme == "http" || u.Scheme == "https") && strings.Contains(u.Host, ".") {
		return `<a href="` + html.EscapeString(raw) + `">` + label + `</a>`
	}
	return label + ": " + html.EscapeString(raw)
}
