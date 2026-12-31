// Package domain defines the core types used throughout the backend.
//
// These types are the contract between the database layer, the service
// layer, the API layer, and the plugin layer. They are pure data — no
// methods, no references to sql/pgx, no references to chi. That makes them
// cheap to move around and easy to mock.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// --- Users --------------------------------------------------------------

// Role is the coarse-grained access control level.
type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

// User is the application user. Local users have a PasswordHash; OIDC-only
// users have OIDCSubject + OIDCIssuer and no password.
type User struct {
	ID           uuid.UUID
	Username     string
	Email        string
	PasswordHash string
	Role         Role
	OIDCSubject  string
	OIDCIssuer   string
	IsDisabled   bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
	LastLoginAt  *time.Time
}

// RefreshToken is a server-side record of an issued refresh token. We store
// only a SHA-256 of the opaque token; the plaintext leaves the server once.
type RefreshToken struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	TokenHash  string
	IssuedAt   time.Time
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	ReplacedBy *uuid.UUID
	UserAgent  string
	IP         string
}

// --- Topics & trackers --------------------------------------------------

// TopicStatus enumerates the lifecycle states of a monitored topic.
type TopicStatus string

const (
	TopicStatusActive TopicStatus = "active"
	TopicStatusPaused TopicStatus = "paused"
	TopicStatusError  TopicStatus = "error"
)

// FolderNameMode is how a topic names its torrent's top folder in the client
// (issue #225).
type FolderNameMode string

const (
	// FolderNameDefault keeps the tracker's name.
	FolderNameDefault FolderNameMode = "default"
	// FolderNameCustom uses the name the user typed (Topic.FolderName).
	FolderNameCustom FolderNameMode = "custom"
	// FolderNameKeep gives every update the name the previous version has in
	// the client, so a rename done by hand there survives updates.
	FolderNameKeep FolderNameMode = "keep"
)

// Topic represents a URL that Marauder is monitoring.
type Topic struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	TrackerName string
	URL         string
	DisplayName string
	ImageURL    string
	// DisplayNameIsPlaceholder is true while DisplayName is a tracker-generated
	// placeholder (e.g. "Kinozal topic 123") eligible for scheduler self-heal.
	// Set false once a real title is resolved (metadata, first self-heal, or a
	// user rename) so self-heal can never downgrade a good title. See issue #90.
	DisplayNameIsPlaceholder bool
	// FollowTrackerTitle opts the topic out of the #90 lock: while set, the
	// scheduler keeps DisplayName in sync with the title the tracker reports
	// on each check, exactly like the placeholder self-heal but for a resolved
	// name too. Off by default so a good title is never downgraded by a noisier
	// Check title; a user rename clears it (see repo.Topics.Update). The
	// instance-wide default for new topics lives in settings
	// (follow_tracker_title_default) and is materialised here at create time,
	// so changing the default never touches existing topics.
	FollowTrackerTitle bool
	ClientID           *uuid.UUID
	NotifierID         *uuid.UUID
	DownloadDir        string
	Category           string
	// ReplaceOnUpdate enables the "replace previous version" delivery policy
	// (issue #101): when a single-release topic gets a new infohash, the
	// scheduler removes the previously delivered torrent from its client
	// instead of leaving updated releases to accumulate duplicate downloads.
	// ReplaceDeleteData additionally deletes the old torrent's files from disk.
	// Defaults are (false, true) — opt-in, but delete data once enabled. The
	// policy only applies to single-release topics; per-episode trackers keep
	// every episode (see scheduler.isEpisodic).
	ReplaceOnUpdate   bool
	ReplaceDeleteData bool
	// NotifyOnly turns the topic into a watch-only entry (issue #184): the
	// scheduler still checks it on schedule and still emits release.found, but
	// never resolves a client and never submits a payload, so no download
	// client is required. Per-episode trackers still have their pending
	// episodes marked seen, so switching back to download mode fetches only
	// what appears afterwards rather than the accumulated backlog.
	NotifyOnly bool
	// NotifyOnlyAnnounceCurrent announces the release already on the page at
	// the topic's first check — and the first check after a reset, which also
	// clears LastHash. Off by default so adding a topic is silent.
	NotifyOnlyAnnounceCurrent bool
	// AddPausedOnUpdate adds every update of the topic to the client paused
	// (issue #205), so the user can pick files by hand. An update is a
	// delivery made while the topic already has a known release (LastHash is
	// set): the first delivery, and the first after a reset, start normally.
	AddPausedOnUpdate bool
	// OnlyNewFiles skips, on an update, every file the previous version of the
	// torrent already had (same relative path and size) and downloads only the
	// added ones (issue #205). When the scheduler cannot prove which files are
	// new it adds the torrent paused instead. Ignored for per-episode trackers.
	OnlyNewFiles bool
	// FolderNameMode / FolderName name the torrent's top folder in the client
	// (issue #225); FolderName is set only in custom mode. FolderNameSeen is
	// keep mode's memory of the last name the scheduler saw or set, used when
	// the previous torrent is no longer in the client. Ignored for per-episode
	// trackers and notify-only topics.
	FolderNameMode FolderNameMode
	FolderName     string
	FolderNameSeen string
	// SonarrLink is the Sonarr series the topic belongs to, nil when there is
	// none. Not a topics column: the topic handlers fill it for the UI from
	// topic_sonarr_links, and every other reader sees nil.
	SonarrLink        *SonarrLink
	Extra             map[string]any
	LastHash          string
	LastCheckedAt     *time.Time
	LastUpdatedAt     *time.Time
	NextCheckAt       time.Time
	CheckIntervalSec  int
	ConsecutiveErrors int
	Status            TopicStatus
	LastError         string
	// LastErrorCode is a stable, machine-readable classification of
	// LastError (timeout / unreachable / auth / cloudflare / solver / parse /
	// plugin_missing / unknown) so the UI can render a localised,
	// user-friendly message while LastError keeps the raw detail for
	// debugging. Empty when the last check succeeded.
	//
	// This list is the third copy of the same vocabulary — keep it in step
	// with the errCode* constants in internal/scheduler/scheduler.go and the
	// CODE_KEYS map in frontend/src/components/topics/TopicError.tsx.
	LastErrorCode string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// TrackerCredential holds a user's login details for a tracker plugin.
// The secret is stored encrypted at rest.
type TrackerCredential struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	TrackerName      string
	Username         string
	SecretEnc        []byte // nil if not set
	SecretNonce      []byte
	SessionEnc       []byte // encrypted JSON cookie map; plaintext JSON in-memory after decrypt
	SessionNonce     []byte
	SessionExpiredAt *time.Time // non-nil when the stored session failed validation; cleared on re-auth
	Extra            map[string]any
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// TopicDelivery records one torrent Marauder pushed to a client for a
// topic. Infohash is the BitTorrent v1 infohash of the pushed payload —
// the key used to query the client for live download status. Label is the
// human-readable form: "s02e06" for episodic trackers, the release/display
// name for single-torrent topics.
type TopicDelivery struct {
	ID          uuid.UUID
	TopicID     uuid.UUID
	Infohash    string
	Label       string
	ClientID    *uuid.UUID
	DeliveredAt time.Time
	// Files is the delivered torrent's file list (issue #205), the baseline
	// the next update of the topic is compared with. Nil when unknown: a
	// magnet delivery, a delivery from before migration 0017, or a torrent
	// whose list could not be read or was too long to store.
	Files []TorrentFile
	// Completed is true once the progress watcher saw the download finish. A
	// client without live status never reports that, so it stays false there.
	// Filled by Deliveries.ListForTopic.
	Completed bool
	// ImportState is what Sonarr did with the delivery, empty when nobody
	// asks. ImportDetail is the imported episodes or Sonarr's reason.
	ImportState  ImportState
	ImportDetail string
}

// ImportState is the result of a delivery in Sonarr.
type ImportState string

// Import states. A blocked import can still become imported.
const (
	ImportPending  ImportState = "pending"
	ImportImported ImportState = "imported"
	ImportBlocked  ImportState = "blocked"
)

// OpenImport is a completed delivery whose import is not finished, with its
// topic and the linked series.
type OpenImport struct {
	DeliveryID  uuid.UUID
	TopicID     uuid.UUID
	UserID      uuid.UUID
	NotifierID  *uuid.UUID
	Infohash    string
	DisplayName string
	URL         string
	DeliveredAt time.Time
	// Since is when the watch began: the completion of the download, or the
	// moment the user asked to look again.
	Since  time.Time
	State  ImportState
	Detail string
	// HelpTries and HelpNote describe what Marauder did about a blocked import.
	HelpTries   int
	HelpNote    string
	InstanceID  uuid.UUID
	SeriesTVDB  int
	SeriesTitle string
}

// InFlightDelivery is a not-yet-completed delivery joined with its topic's
// owner, notifier override, display name and tracker URL — the read model the
// progress watcher needs to poll the client and route a download.completed
// event (URL becomes the notification's SourceURL, issue #109).
type InFlightDelivery struct {
	DeliveryID  uuid.UUID
	TopicID     uuid.UUID
	UserID      uuid.UUID
	NotifierID  *uuid.UUID
	ClientID    *uuid.UUID
	Infohash    string
	Label       string
	DisplayName string
	URL         string
}

// TopicEvent is a single entry in a topic's history.
type TopicEvent struct {
	ID        int64
	TopicID   uuid.UUID
	UserID    uuid.UUID
	EventType string // "checked" | "updated" | "error" | "submitted"
	Severity  string // "info" | "warn" | "error"
	Message   string
	Data      map[string]any
	CreatedAt time.Time
}

// --- Torrent clients ----------------------------------------------------

// Client is a torrent client configuration owned by a user.
type Client struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	ClientName  string
	DisplayName string
	ConfigEnc   []byte
	ConfigNonce []byte
	IsDefault   bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// --- Notifiers ----------------------------------------------------------

// Notifier is a notification target owned by a user.
type Notifier struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	NotifierName string
	DisplayName  string
	ConfigEnc    []byte
	ConfigNonce  []byte
	Events       []string
	IsDefault    bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// --- Plugin boundary types ---------------------------------------------

// Check is the result of a tracker plugin's Check call.
//
// Hash is a tracker-specific opaque identifier that the scheduler uses to
// decide whether a topic has been updated. It is usually the sha1 of the
// underlying .torrent file, but for magnet-only trackers it may be derived
// from the magnet's btih / announce list.
type Check struct {
	Hash        string
	DisplayName string
	Extra       map[string]any
}

// Payload is the result of a tracker plugin's Download call.
//
// Exactly one of TorrentFile or MagnetURI must be set.
type Payload struct {
	TorrentFile []byte
	MagnetURI   string
	FileName    string // suggested filename for TorrentFile
}

// AddOptions carries per-add options from Marauder into a torrent client.
type AddOptions struct {
	DownloadDir string
	Category    string
	Paused      bool
	// Title is the name the client shows for the torrent, "" for the
	// torrent's own. Only clients with registry.WithTitle honour it.
	Title string
}

// TorrentFile is one file of a .torrent's content as Marauder stores it per
// delivery (issue #205). Path is relative to the torrent's top folder and
// "/"-separated; Size is in bytes. Two files are "the same" when both match.
type TorrentFile struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// ClientFile is one file of a torrent as a download client lists it. Index is
// the client's own file id — the value it expects back when setting
// priorities, which is not always the position in the .torrent (clients hide
// BEP 47 padding files). Path is whatever the client reports, usually
// prefixed with the torrent's top folder. Wanted is false for a file marked
// "do not download".
type ClientFile struct {
	Index  int
	Path   string
	Size   int64
	Wanted bool
}

// Message is a structured notification body. Link points at the Marauder
// UI; SourceURL is the topic's original tracker page (empty when the event
// has no topic source, e.g. a credential session expiry). AuthorComment is
// the release author's latest tracker comment (issue #110), already
// plain-text and length-capped by the scheduler; empty when the tracker
// can't provide one. Event names what happened and Severity its level
// ("info" / "warn" / "error"): a notifier with a rich layout uses them to
// mark the message, which a plain title/body cannot express — Telegram
// turns them into an event icon and a severity dot. Event is normally the
// canonical events.Type, but not strictly: a notifier's own test message is
// stamped with the plugin-local "test" key (not an events.Type) and renders
// as its own marker (🧪). An unknown or empty Event renders without one.
type Message struct {
	Title         string
	Body          string
	Link          string
	SourceURL     string
	AuthorComment string
	Event         string
	Severity      string
}

// SonarrInstance is the runtime configuration for one Sonarr instance,
// persisted as a row in the sonarr_instances table. It is the plaintext-facing
// view: APIKey is decrypted on read and (when non-empty) encrypted on write. The
// repository never exposes the encrypted bytes past its boundary. Multiple
// instances run independently, each with its own enabled flag and history cursor.
type SonarrInstance struct {
	ID                 uuid.UUID
	Name               string
	Enabled            bool
	URL                string
	APIKey             string // decrypted; empty on read means "no key stored"
	PollIntervalSec    int
	AllowedTrackers    []string // tracker Name()s; empty = all supported
	DefaultClientID    *uuid.UUID
	DefaultCategory    string
	DefaultDownloadDir string
	// Nil replace defaults inherit the instance-wide default, independently.
	DefaultReplaceOnUpdate   *bool
	DefaultReplaceDeleteData *bool
	UpdateExisting           bool
	// DefaultNormalizeTitle is SonarrLink.NormalizeTitle for the topics this
	// instance creates; existing topics keep theirs.
	DefaultNormalizeTitle bool
	// ImportHelp lets Marauder assign the episodes of a blocked download of a
	// linked topic and ask this instance to import it.
	ImportHelp bool
	// CleanupMissing lets Marauder clean up topics whose linked series has been
	// gone from this instance for CleanupGraceDays.
	CleanupMissing   bool
	CleanupGraceDays int
	// CleanupAction is SonarrCleanupDelete or SonarrCleanupPause.
	CleanupAction string
	OwnerUserID   *uuid.UUID
	LastSeenAt    *time.Time // history-poll cursor
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// What the cleanup does with a topic whose series left Sonarr, and the limits of
// its grace period in days.
const (
	SonarrCleanupDelete      = "delete"
	SonarrCleanupPause       = "pause"
	SonarrCleanupDefaultDays = 7
	SonarrCleanupMaxDays     = 90
)

// SonarrSeries is a series as one Sonarr instance knows it. ID is local to the
// instance and changes when the series is deleted and added again; TVDBID is
// the identity that survives that. Type is Sonarr's numbering mode: standard,
// daily or anime.
type SonarrSeries struct {
	ID     int
	TVDBID int
	Title  string
	Year   int
	Type   string
}

// SonarrLink ties a topic to the Sonarr series it downloads for, so an update
// with a new infohash still has a known target (artyomsv/marauder#281).
type SonarrLink struct {
	TopicID    uuid.UUID
	InstanceID uuid.UUID
	Series     SonarrSeries
	// GrabbedTitle and GrabbedDownloadID identify the grab the link came from.
	GrabbedTitle      string
	GrabbedDownloadID string
	// NormalizeTitle gives the topic's torrents a name Sonarr can match.
	NormalizeTitle bool
	// ValidatedAt is when the series was last looked up in Sonarr.
	ValidatedAt time.Time
	// MissingHandledAt is when the cleanup paused the topic because the series
	// left Sonarr; nil once the series is back.
	MissingHandledAt *time.Time
	// CleanupAfter is when the cleanup will run CleanupAction on the topic. Nil
	// and "" while the series is present or the cleanup is off.
	CleanupAfter  *time.Time
	CleanupAction string
}
