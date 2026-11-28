// Package topics holds the tracker-aware topic-creation logic shared by
// the HTTP handler (POST /topics) and any headless creator such as the
// Sonarr poller. Centralising it here means the "match URL → parse →
// resolve metadata → build → persist" sequence lives in exactly one place.
package topics

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
)

// metadataTimeout bounds the best-effort title/poster lookup at add time.
const metadataTimeout = 8 * time.Second

// credentialWarmTimeout bounds the session warm-up that precedes that lookup.
// It is a SEPARATE budget, not a slice of metadataTimeout: warming means a
// login round-trip against the same tracker that is about to be fetched, so
// sharing one deadline lets a slow login spend the whole of it and leave the
// page fetch to fail instantly on an expired context — the exact failure the
// warm exists to prevent.
const credentialWarmTimeout = 5 * time.Second

// DefaultCheckIntervalSec is the built-in interval used when neither the caller
// nor the instance settings supply one.
const DefaultCheckIntervalSec = 900 // 15 min

// The range a user may choose for a topic's check interval (issue #204). The
// floor keeps one topic from hammering a tracker; the ceiling catches a units
// mistake rather than expressing a real need — a release that updates less
// than weekly is still worth seeing within the week.
const (
	MinCheckIntervalSec = 300     // 5 min
	MaxCheckIntervalSec = 604_800 // 7 days
)

// ValidCheckInterval reports whether sec is inside the user-selectable range.
func ValidCheckInterval(sec int) bool {
	return sec >= MinCheckIntervalSec && sec <= MaxCheckIntervalSec
}

// Sentinels let callers map failures back to their own error surface
// (HTTP problem documents, log lines, metrics) without string matching.
var (
	// ErrNoTracker means no installed tracker plugin claims the URL.
	ErrNoTracker = errors.New("no tracker plugin matches this url")
	// ErrParse wraps a tracker's Parse failure; the underlying message is
	// preserved via %w so callers can surface it.
	ErrParse = errors.New("parse failed")
	// ErrQualityUnsupported means the requested quality is not in the
	// tracker's declared quality list.
	ErrQualityUnsupported = errors.New("quality not supported by this tracker")
	// ErrCheckIntervalOutOfRange means a non-zero check interval falls outside
	// [MinCheckIntervalSec, MaxCheckIntervalSec].
	ErrCheckIntervalOutOfRange = fmt.Errorf("check_interval_sec must be between %d and %d seconds",
		MinCheckIntervalSec, MaxCheckIntervalSec)
)

// Store is the minimal persistence seam BuildAndCreate needs. *repo.Topics
// satisfies it.
type Store interface {
	Create(ctx context.Context, t *domain.Topic) (*domain.Topic, error)
}

// CreateInput carries everything needed to build and persist a topic. All
// capability fields are optional; the tracker plugin's Parse defaults fill
// the gaps.
type CreateInput struct {
	UserID           uuid.UUID
	URL              string
	DisplayName      string // optional; falls back to tracker Parse / metadata
	ClientID         *uuid.UUID
	NotifierID       *uuid.UUID
	DownloadDir      string
	Category         string
	CheckIntervalSec int
	// ReplaceOnUpdate opts the topic into the "replace previous version" policy
	// (issue #101). Callers resolve its default before creating the topic.
	// ReplaceDeleteData is an explicit choice about deleting the old data;
	// nil uses DefaultReplaceDeleteData and the shared safety guards.
	ReplaceOnUpdate   bool
	ReplaceDeleteData *bool
	// DefaultReplaceDeleteData is the creator's resolved default (global or
	// Sonarr instance). Nil means the built-in true. Only-new-files or a
	// folder name overrides it to false, so an inherited default cannot cause
	// ErrOnlyNewFilesDeletesData / ErrFolderNameDeletesData.
	DefaultReplaceDeleteData *bool
	// NotifyOnly makes the topic watch-only (issue #184): monitored and
	// announced, never submitted to a client. NotifyOnlyAnnounceCurrent
	// additionally announces the release already present at the first check.
	NotifyOnly                bool
	NotifyOnlyAnnounceCurrent bool
	// AddPausedOnUpdate / OnlyNewFiles are the update policy (issue #205).
	AddPausedOnUpdate bool
	OnlyNewFiles      bool
	// FolderNameMode / FolderName name the torrent's top folder in the client
	// (issue #225). An empty mode is the default mode.
	FolderNameMode domain.FolderNameMode
	FolderName     string
	// FollowTrackerTitle seeds the topic's follow-the-tracker-title flag: the
	// scheduler keeps the display name in sync with the tracker's title while
	// it is set. Callers resolve the instance-wide default themselves (the
	// HTTP handler and the Sonarr poller both read settings and fold it in
	// when the creator sent no explicit choice), so this value is always the
	// concrete one to store.
	FollowTrackerTitle bool
	Quality            string
	StartSeason        *int
	StartEpisode       *int
	// Source tags how the topic was created (e.g. "sonarr"). Stored in
	// extra["source"] so the UI can badge auto-imported topics. Empty for
	// manually-added topics.
	Source string
	// Extra carries trusted creator-specific tracker metadata. Values are
	// merged over the tracker's Parse defaults before the shared capability
	// fields below are applied. Callers must not supply tracker routing keys
	// such as "provider", "alias", or "slug"; those remain owned by Parse.
	Extra map[string]any
	// Credentials optionally supplies the creator's warmed tracker credential
	// for metadata resolution. Nil resolves anonymously, which is correct for
	// every tracker whose pages are public and useless for one that gates
	// them. A function rather than a value so the credential is only loaded
	// and its session only warmed when a tracker actually implements
	// WithMetadata.
	Credentials func(context.Context, registry.Tracker) *domain.TrackerCredential
}

// Result reports what happened. Created is false (with a nil Topic) when an
// identical (user, url) topic already existed — an idempotent no-op, not an
// error.
type Result struct {
	Topic   *domain.Topic
	Created bool
}

// BuildAndCreate matches the URL to a tracker, parses it, best-effort
// resolves a real title + poster (fail-open), overlays optional capability
// fields, and persists the topic. A unique-constraint violation on
// (user_id, url) is treated as an idempotent skip (Result{Created:false}).
func BuildAndCreate(ctx context.Context, store Store, in CreateInput) (*Result, error) {
	// Zero means "use the default"; anything else must be in range. Checked
	// before Parse so a bad request costs no tracker work.
	if in.CheckIntervalSec != 0 && !ValidCheckInterval(in.CheckIntervalSec) {
		return nil, ErrCheckIntervalOutOfRange
	}
	folderName, err := NormalizeFolderName(in.FolderNameMode, in.FolderName)
	if err != nil {
		return nil, err
	}
	folderMode := in.FolderNameMode
	if folderMode == "" {
		folderMode = domain.FolderNameDefault
	}
	tracker := registry.FindTrackerForURL(in.URL)
	if tracker == nil {
		return nil, ErrNoTracker
	}
	in.URL = CanonicalTopicURL(tracker, in.URL)

	parsed, err := tracker.Parse(ctx, in.URL)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrParse, err)
	}

	interval := in.CheckIntervalSec
	if interval == 0 {
		interval = DefaultCheckIntervalSec
	}
	displayName := in.DisplayName
	resolved := in.DisplayName != "" // caller-supplied name is authoritative
	if displayName == "" {
		displayName = parsed.DisplayName
	}

	// Best-effort metadata: a real title + poster straight from the page so
	// a fresh topic isn't a "RuTracker topic 123" placeholder. Fail-open —
	// any error leaves the placeholder and never blocks creation; the
	// scheduler self-heals the title on the first check.
	imageURL := resolveMetadata(ctx, tracker, in, &displayName, &resolved)

	extra := parsed.Extra
	if extra == nil {
		extra = map[string]any{}
	}
	for key, value := range in.Extra {
		extra[key] = value
	}
	if in.Quality != "" {
		if wq, ok := tracker.(registry.WithQuality); ok && !slices.Contains(wq.Qualities(), in.Quality) {
			return nil, fmt.Errorf("%w: %q", ErrQualityUnsupported, in.Quality)
		}
		extra["quality"] = in.Quality
	}
	if in.StartSeason != nil {
		extra["start_season"] = *in.StartSeason
	}
	if in.StartEpisode != nil {
		extra["start_episode"] = *in.StartEpisode
	}
	if in.Source != "" {
		extra["source"] = in.Source
	}

	// Inherit the creator's default, or the historical true when unset. Keep
	// the files with only-new-files or a shared folder: an inherited default
	// must never cause a policy rejection. An explicit true is still checked.
	base := Resolve(in.DefaultReplaceDeleteData, BuiltinReplaceDefaults.ReplaceDeleteData)
	replaceDeleteData := base && !in.OnlyNewFiles && !usesFolderName(folderMode)
	if in.ReplaceDeleteData != nil {
		replaceDeleteData = *in.ReplaceDeleteData
	}
	if err := ValidUpdatePolicy(in.ReplaceOnUpdate, replaceDeleteData, in.OnlyNewFiles, folderMode); err != nil {
		return nil, err
	}

	t := &domain.Topic{
		UserID:                    in.UserID,
		TrackerName:               tracker.Name(),
		URL:                       in.URL,
		DisplayName:               displayName,
		DisplayNameIsPlaceholder:  !resolved,
		ImageURL:                  imageURL,
		ClientID:                  in.ClientID,
		NotifierID:                in.NotifierID,
		DownloadDir:               in.DownloadDir,
		Category:                  in.Category,
		ReplaceOnUpdate:           in.ReplaceOnUpdate,
		ReplaceDeleteData:         replaceDeleteData,
		NotifyOnly:                in.NotifyOnly,
		NotifyOnlyAnnounceCurrent: in.NotifyOnlyAnnounceCurrent,
		AddPausedOnUpdate:         in.AddPausedOnUpdate,
		OnlyNewFiles:              in.OnlyNewFiles,
		FolderNameMode:            folderMode,
		FolderName:                folderName,
		FollowTrackerTitle:        in.FollowTrackerTitle,
		Extra:                     extra,
		CheckIntervalSec:          interval,
		NextCheckAt:               time.Now().UTC(),
		Status:                    domain.TopicStatusActive,
	}

	created, err := store.Create(ctx, t)
	if err != nil {
		if isUniqueViolation(err) {
			return &Result{Created: false}, nil
		}
		return nil, err
	}
	return &Result{Topic: created, Created: true}, nil
}

// resolveMetadata returns the poster URL and, when the user didn't supply a
// name, upgrades displayName in place and flips *resolved to true. Fail-open:
// errors are swallowed, leaving the placeholder name and *resolved unchanged.
func resolveMetadata(ctx context.Context, tracker registry.Tracker, in CreateInput, displayName *string, resolved *bool) string {
	wm, ok := tracker.(registry.WithMetadata)
	if !ok {
		return ""
	}
	// Credentials matter for a tracker that gates its pages: an anonymous
	// read of a Toloka topic returns a stub, so the topic was stored with no
	// poster and never got one — the scheduler self-heals a placeholder
	// display name on the first check, but nothing backfills an image.
	var creds *domain.TrackerCredential
	if in.Credentials != nil {
		cctx, ccancel := context.WithTimeout(ctx, credentialWarmTimeout)
		creds = in.Credentials(cctx, tracker)
		ccancel()
	}
	mctx, cancel := context.WithTimeout(ctx, metadataTimeout)
	defer cancel()
	meta, err := wm.ResolveMetadata(mctx, in.URL, creds)
	if err != nil || meta == nil {
		return ""
	}
	if in.DisplayName == "" && meta.Title != "" {
		*displayName = meta.Title
		*resolved = true
	}
	return SafeImageURL(meta.ImageURL)
}

// SafeImageURL drops a poster URL that is not plain http(s). The value is
// scraped off a tracker page, persisted, and later rendered straight into an
// <img src> for everyone who views the topic, so a hostile or compromised page
// offering javascript:/data:/file: would be stored once and replayed in every
// viewer's browser. Enforced here rather than per plugin so the rule covers
// every current and future WithMetadata tracker. Exported because the preview
// endpoint hands the same scraped value straight to the browser without going
// through BuildAndCreate, so it must apply the identical rule.
func SafeImageURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return ""
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	return trimmed
}

// CanonicalTopicURL rewrites a mirror-host topic URL onto the tracker's
// canonical (default) domain so the same topic added via different mirrors
// dedups to one row. The active mirror is a fetch-time concern
// (effectiveDomain) — stored identity stays stable across rotations.
//
// Exported so headless creators (e.g. the Sonarr poller) can canonicalize a
// raw URL themselves before a store lookup, not only at persist time inside
// BuildAndCreate — otherwise a mirror-host URL would miss a dedup pre-check
// against a row already stored under the canonical host.
func CanonicalTopicURL(tr registry.Tracker, rawURL string) string {
	wd, ok := tr.(registry.WithDomains)
	if !ok || len(wd.Domains()) == 0 {
		return rawURL
	}
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return rawURL
	}
	// A scheme-less input (e.g. "kinozal.me/details?id=1") parses with an empty
	// Host and the text in Path; rewriting Host would produce a garbage URL, so
	// leave such input untouched (topic URLs are scheme-validated upstream).
	if u.Hostname() == "" {
		return rawURL
	}
	canonical := wd.Domains()[0]
	if strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") ==
		strings.TrimPrefix(strings.ToLower(canonical), "www.") {
		return rawURL
	}
	u.Scheme = "https"
	u.Host = canonical
	rewritten := u.String()
	// Domains() lists mirrors of ONE site, but a tracker can also accept a
	// host that is not a mirror: AniLiberty parses aniliberty.top release
	// pages while its Domains() is the legacy anilibria.tv. Moving such a
	// URL onto the canonical host produces a page the tracker rejects, so
	// every topic add failed with "not an anilibria release URL" (issue
	// #262). Rewrite only when the result is still the tracker's URL.
	if !tr.CanParse(rewritten) {
		return rawURL
	}
	return rewritten
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
