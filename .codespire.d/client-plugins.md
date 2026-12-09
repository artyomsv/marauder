---
paths: ["backend/internal/plugins/clients/**", "backend/internal/plugins/notifiers/**", "backend/internal/plugins/registry/**", "backend/internal/api/handlers/clients.go", "backend/internal/api/handlers/notifiers.go", "backend/internal/api/handlers/system.go", "backend/cmd/server/main.go"]
blocking: true
---
# Torrent client and notifier plugins

## Client contract
- `rawConfig` is decrypted plaintext JSON. It is never logged and never put in an error message. `GET /clients` builds every `clientView` with a nil `Config` and `notifierView` has no config field; only the owner's user-scoped single-item GET returns a decrypted config (the client one also audits `client_config_read`).
- The save path is computed only with `registry.EffectiveDownloadDir(base, opts.DownloadDir, opts.Category)`. qBittorrent also sends `registry.SanitizeCategory(opts.Category)` as its native `category` field (Sonarr finds torrents by it); keep both.
- `domain.Payload` carries exactly one of `MagnetURI` / `TorrentFile`. Every client resolves `MagnetURI` first when both are set, and keeps that order.
- `AddOptions.Paused` is honoured or the plugin does not claim to pause. qBittorrent sends both `paused` and `stopped` (5.0 renamed the field; each version ignores the other).
- A version-specific endpoint fallback triggers only on the specific "unknown endpoint" answer (qBittorrent `torrents/start` falls back to `torrents/resume` only on 404), never on any error.
- Login handshakes accept every documented success form of the supported versions (qBittorrent: `200 "Ok."` before 5.2, `204` empty body from 5.2) and reject everything else.
- `WithFileSelection.Files` returns an empty list, not an error, while the client does not know the torrent yet (qBittorrent adds asynchronously; Transmission answers `torrents: []`; Deluge `{}`). File indices are the client's own ids, not `.torrent` positions.
- `WithRemoval` is implemented by every networked client. `downloadfolder` implements no network capability.
- Capability interfaces stay dumb: waiting for file lists, matching files and deciding what to skip live in the scheduler, not in a client plugin.
- A new capability that the UI offers a control for is surfaced as a `supports_*` flag on the `/system/info` `clients[]` entry so the UI can hide the control; `supports_rename` stays true only when `WithFileSelection` is also implemented.

## Registry
- New tracker or client capabilities are separate optional interfaces in `registry`, detected by type assertion. The base `Tracker` / `Client` / `Notifier` interfaces do not grow.
- Typed sentinels in `registry` (`ErrSessionExpired`, `ErrCloudflareChallenge`, `ErrClearanceUnavailable`, `ErrClearanceNotConfigured`, `ErrVerifyUnsupported`, `ErrNoPendingEpisodes`, ...) keep their wrapping relationships: `ErrClearanceUnavailable` and `ErrClearanceNotConfigured` do not wrap `ErrCloudflareChallenge`.
- Plugins self-register in `init()` and are wired with a blank import in `cmd/server/main.go`.

## Notifiers
- Telegram uses `parse_mode: HTML` with `html.EscapeString` on every field; a dot-less host in a link falls back to a labelled plain URL.
- Every notifier omits an empty `SourceURL` / `AuthorComment` rather than printing a blank label.
- An unknown or empty `Event` renders without a marker; it is not an error.
