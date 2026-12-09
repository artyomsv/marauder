---
kind: agent
name: tracker-contract
paths: ["backend/internal/plugins/trackers/**", "backend/internal/plugins/registry/**", "backend/internal/plugins/cfclearance/**", "backend/internal/plugins/captchalogin/**", "backend/internal/trackercreds/**", "backend/internal/flaresolverr/**"]
blocking: true
---
Review tracker plugin changes against this contract. Report only breaks of it.

Contract
- `CanParse` is true only for URLs `Parse` can handle. `Parse` makes no HTTP request.
- `Check.Hash` changes only when the release or the topic's pending work changes (LostFilm's `eps:N/done:D/pending:P`). It excludes volatile counts (seeders, leechers, downloads, thanks).
- `Download` returns exactly one of `MagnetURI` / `TorrentFile`. A fetched `.torrent` is used only if `infohash.FromTorrent` reads it (a gated `download.php` answers 200 with HTML).
- `Download` gets the Check the scheduler persists; most plugins ignore it. New or changed `Download` code where `Check.Hash` is an infohash returns a file or fallback magnet of that hash (`infohash.FromPayload`), else an error.
- Per-episode `Download` returns `fmt.Errorf("...: %w", registry.ErrNoPendingEpisodes)` when nothing is pending.
- A `WithFeedTitles` tracker's Check title is never used as a topic name.

Sign-in
- `Verify` never returns `true, nil` without a request. It needs a positive signed-in marker, preferably server-supplied (a cookie carrying the user id), proven present when signed in and absent when anonymous. If none exists, return `false, registry.ErrVerifyUnsupported`.
- `Login` checks status and response for rejection; it does not report success because no known error phrase matched.
- A login-gated page served as a guest stub is `registry.ErrSessionExpired`, not a parse error. A credential-gated search without creds returns `registry.ErrSearchRequiresCredentials`, not zero results.
- New code that calls a plugin's `Login` goes through `trackercreds.EnsureSession` or `trackercreds.Establish`, never directly.
- Credential-validation logins must not reuse a jar that already holds a signed-in session for that user, or a wrong password verifies green.

Network
- New request code uses `http.NewRequestWithContext` with the caller's ctx and reads the body through `io.LimitReader`.
- Mirrorable tracker URLs use `effectiveDomain()` / `registry.ActiveDomain`; hosts pass `registry.DomainAllowed`, redirects too (`CheckRedirect`); it admits only known or admin-custom hosts. A fixed API host (AniLiberty's `anilibria.top/api/v1`) stays fixed.
- `WithDomains` lists the canonical domain first, then live mirrors only. A dead or stale-clone domain stays out of `knownDomains` (keep it in parse-only lists).
- Each candidate host gets its own timeout slice of the parent ctx; the loop stops when the parent is done.
- Cloudflare goes through `cfclearance` (`Apply`, `UserAgent`, `IsChallenge` on `Cf-Mitigated` + 403/503, `RetryOnChallenge` once and only on `ErrCloudflareChallenge`, `Cause`). Send the clearance's User-Agent. Never sniff body text for a challenge.
- A rate-limit refusal names its status in the error (keep the `-> 429` marker) so `classifyError` reads it.

Parsing
- Never anchor a selector on per-viewer markup (classes like `genmed`/`seedmed`/`leechmed`, "you seed this" badges). Anchor on structure or content.
- Charset: transcode HTML pages (windows-1251 sites); never transcode `.torrent` bytes.
- Regexes do not rely on `\s` matching `&nbsp;`; normalise cells first. Avoid lazy `.*?` across cells.
- Scope extraction to the release block (`forumcommon.TagBlockInner`/`TagBlockOuter`) so "similar releases" links are not read.
- A parse failure names the missing field(s) in the error.
- Poster URLs: reject `javascript:`/`data:` before resolving relative URLs; final value passes `topics.SafeImageURL`.
- `WithPageExport` returns only the regions the parser reads, fetched through the plugin's own session and charset path.

Packaging and tests
- Register in `init()` with a blank import in `cmd/server/main.go`; package doc states validation status (alpha unless validated live).
- Tests use recorded fixtures via `httptest` and `e2etest.HostRewriteTransport`; no live sites in the default run.
- Do not re-add removed trackers (hdclub, unionpeer, freetorrents) without live evidence.