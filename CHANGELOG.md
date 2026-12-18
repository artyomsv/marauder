# Changelog

All notable changes to Marauder will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.36.0] - 2026-12-18

### Added

- **Clean up topics when their series leaves Sonarr.** A new setting of each
  Sonarr instance, off by default. When a linked series is gone from Sonarr for a
  number of days you choose (7 by default), Marauder deletes the topic or pauses
  it. It tells you when the wait starts and when it acts. Torrents and files
  stay. Nothing happens when Sonarr does not answer, has an empty library or
  misses most of the linked series at once.

### Fixed

- A linked series that Sonarr returns without a title is no longer logged as
  removed from Sonarr.
- After a lost connection the topic list is loaded again, so it cannot keep
  showing a topic that was removed in the meantime.
- **Deluge: a torrent that is already there is no longer a failed delivery.** This
  happened when a topic was deleted and added again.

## [1.35.3] - 2026-12-17

### Added

- **The name preview shows Sonarr's custom formats.** It lists the custom formats
  that match the new name, and warns, like the notification, about those that
  match only the tracker's title.

### Fixed

- **Names for Sonarr keep voice studios and other words of the tracker title.**
  Marauder dropped every word it did not know, for example a plain list like
  `LostFilm, HDRezka, RHS` or a warning like `1080p-LQ`, so Sonarr's custom
  formats could not match. Now the title keeps its words, and only what is
  understood is taken out.
- **Russian subtitles no longer count as Russian audio** when the title writes
  them as `Rus Sub`, and a language in the series' own name is ignored.

## [1.35.2] - 2026-12-17

### Fixed

- **Help with blocked Sonarr imports no longer skips an episode with "sample" in
  its title.** The word now marks a sample only when another file has the same
  episode.

## [1.35.1] - 2026-12-17

### Fixed

- **Help with blocked Sonarr imports works for releases with a sample.** The
  sample counted as a second copy of its episode, so the download stayed blocked.

## [1.35.0] - 2026-12-17

### Added

- **Help with blocked Sonarr imports.** Turn it on per Sonarr instance under
  **Integrations** (off by default). When Sonarr blocks a download of a linked
  topic, Marauder tells it which episode each file is and asks it to import them.
  Only files with clear episodes, and only when Sonarr has no objection. The
  topic's edit card can also ask Sonarr about a download that was blocked
  earlier. See [docs/sonarr-integration.md](docs/sonarr-integration.md).

## [1.34.0] - 2026-12-17

### Added

- **See whether Sonarr imported a download.** For a topic with a linked series,
  Marauder asks Sonarr about each finished download and shows the result under
  the topic: the imported episodes, or Sonarr's reason for not importing. Two new
  notifications, "imported by Sonarr" and "not imported by Sonarr"; turn them on
  in a notifier that has a chosen list of events. See
  [docs/sonarr-integration.md](docs/sonarr-integration.md).

### Security

- **Notifications no longer carry secrets in the source link.** The address of a
  Torznab or Newznab topic holds the indexer's API key, and a direct `.torrent`
  link or a magnet can hold a passkey. Every notification sent them as the
  source. Now only pages of the built-in tracker sites are sent, with nothing but
  the topic number. If you use such topics with a notifier, consider a new API
  key.

## [1.33.0] - 2026-12-16

### Added

- **Choose the Sonarr series of a topic.** Link a topic to a series from your
  Sonarr instances when you add it or in its edit card, also for topics added by
  hand. Correct a wrong link, or remove it: Marauder then does not link the topic
  again by itself. The edit card also shows a preview of the name Sonarr would
  see, the episodes, the numbering mode and what is not clear. See
  [docs/sonarr-integration.md](docs/sonarr-integration.md).

## [1.32.0] - 2026-12-16

### Added

- **Updated torrents can get a name Sonarr can read.** A tracker update has a
  new infohash, so Sonarr has to recognise it by its name, and a localized name
  like "Сезон: 4 / Серии: 1-5 из 10" stops the import with "Series title
  mismatch". For topics linked to a series, Marauder can now give the torrent a
  name with the series title, the episodes from the torrent's own files, and
  the quality, language, voice and group from the tracker. Sonarr must confirm
  the name first; otherwise the torrent keeps its own. Files, seeding and the
  infohash do not change. Off by default: turn it on for new topics in the
  Sonarr instance under **Integrations**, and for an existing topic in its edit
  card. Works with qBittorrent and Deluge.
  (artyomsv/marauder#283, part of artyomsv/marauder#281)

## [1.31.0] - 2026-12-16

### Added

- **Topics remember their Sonarr series.** When Sonarr's grab creates a topic,
  Marauder now stores which series it is for, and the topic's **Sonarr** badge
  shows the series name. The link stays when the tracker changes the title or
  replaces the torrent. Older Sonarr topics are linked when Sonarr's history
  still has their grab and it names exactly one series. Deliveries do not
  change yet: this is the base for automatic imports of updated torrents.
  (artyomsv/marauder#282, part of artyomsv/marauder#281)

## [1.30.2] - 2026-12-12

### Fixed

- **Tapochek sign-in works again.** Tapochek began refusing every login from
  Marauder with HTTP 403 (`tapochek POST /login.php -> 403`), even with
  correct credentials. The site now sets a test cookie on its login page and
  expects the same number back in a hidden `cookie_test` form field. Marauder
  now opens the login page first and sends that value with the login.
  (artyomsv/marauder#272)

## [1.30.1] - 2026-11-28

### Fixed

- **AniLiberty topics can be added again.** Adding any `aniliberty.top` link
  failed with "not an anilibria release URL": topic creation moved the link
  onto the legacy `anilibria.tv` host before reading it. Links now keep their
  host when the moved link would not be valid. The site's current
  `https://aniliberty.top/anime/releases/<name>` form is also accepted, next
  to the older `.../releases/release/<name>/` one, and search returns the
  current form. (Ref #262)

## [1.30.0] - 2026-11-28

### Added

- **AniLiberty topics can pick a codec.** Most AniLiberty releases have an AVC
  and an HEVC torrent. The topic's Quality setting now chooses one, and new
  topics default to AVC. Before, Marauder took the newest torrent, so one
  topic could download both codecs. Ref #262.

### Fixed

- **Topics added from anilibria.tv URLs work again.** The old anilibria.tv API
  now answers `410 Gone`. These topics are now checked through the AniLiberty
  API, with the old slug as the release alias. No need to add them again. A
  mirror domain such as `aniliberty.top` is no longer used to build an API host
  that does not exist. Ref #262.

- **Client canary no longer files false issues on a registry quota.**
  lscr.io now reports its pull limit as `error from registry: retry-after:`,
  which the canary did not recognise, so it reported the clients as broken.
  Ref #252, Ref #253.

## [1.29.0] - 2026-11-19

### Added

- **Default check interval for new topics.** Settings → Topic defaults now
  has a check interval (15 min to 7 days, default 15 min). New topics start
  with it, including topics the Sonarr integration creates; the add-topic
  form preselects it and each topic can still choose its own. Existing
  topics keep their interval. Ref #250.

## [1.28.2] - 2026-11-10

### Fixed

- **Gateway no longer loses the backend after it restarts.** The Docker
  Compose gateway resolved `backend` and `frontend` once at startup, so a
  container recreated on a new IP (Watchtower, a single-service `up -d`) left
  every `/api` call answering 502 until the gateway was restarted, while all
  containers still reported healthy. It now resolves both names per request
  through Docker's DNS. Kubernetes is unaffected. Ref #244.

## [1.28.1] - 2026-11-07

### Security

- **Go dependency fixes for six image-scan findings.** `go-jose/v4`
  4.1.4 → 4.1.9 (CVE-2026-116585/116586/116587, used by OIDC login),
  `golang.org/x/net` 0.61.0 → 0.62.0 (CVE-2026-78661, CVE-2026-97045),
  and `golang.org/x/crypto` to the upstream fix commit for GO-2026-5932
  (no tagged release carries it yet).

## [1.28.0] - 2026-11-05

### Added

- **Replace-on-update defaults for new topics.** Admins can set global replace
  and delete-data defaults, with independent per-Sonarr-instance overrides.
  Existing topics keep their own policy. Ref #239.

## [1.27.2] - 2026-10-27

### Fixed

- **Alpine security fixes now reach the container images.** Every image
  build runs `apk upgrade`, but CI cached that layer and only rebuilt it
  when the base image tag moved, so a fix Alpine published in between
  (curl 8.23.0, 24 CVEs on the frontend image) never landed. The runtime
  stage is now rebuilt on every build, and the frontend image drops curl,
  which nothing in it used.

## [1.27.1] - 2026-10-27

### Fixed

- **FlareSolverr browsers no longer leak at shutdown.** When the solver
  forgets a session, Marauder replaces it and asks the solver to destroy the
  old one in the background. Shutdown did not wait for that request, so a
  restart at the wrong moment could leave a ~300 MB browser running on the
  solver. A session still being created at shutdown leaked the same way.
  Shutdown now waits for both, and destroys a session that is created
  after it started (Ref #234).

### Security

- **chi router updated to 5.5.0** for CVE-2026-114437 (GHSA-j6qf-3m9c-vwj3,
  medium). The flaw is in chi's `ClientIPFrom*` middleware, which Marauder
  does not use, but the vulnerable module was in the image (#231).

## [1.27.0] - 2026-10-26

### Added

- **Follow the tracker's title.** A topic can now keep its display name in
  sync with the title the tracker reports: when the tracker renames the
  topic — a repack, a quality bump — Marauder updates the name on the next
  check. Off by default, so a resolved title stays locked exactly as before
  (a noisier check title could never downgrade a good name). Renaming a
  topic by hand turns the option off — a typed name is yours. New topics
  start from an instance-wide default (Settings → Topic defaults), and each
  topic's toggle can override it (Ref #228). See `docs/topic-title.md`.

## [1.26.0] - 2026-10-25

### Added

- **Readable Telegram notifications.** Every message now opens with a
  marker of what happened: an event icon (new release, sent to client,
  finished downloading, check failed, session expired, test) and a
  severity dot for warnings and errors, so a problem stands out in a chat
  list without reading the title. Telegram's HTML mode has no text
  colour, so the icon carries the colour cue. The author-comment block is
  now an italic `💬` line instead of the "Author update:" label (Ref #227).

## [1.25.0] - 2026-10-24

### Added

- **Folder name in the client.** A topic can now name its torrent's top
  folder: the tracker's name (default, unchanged), a custom name, or "keep
  the name from my client", which gives each update the folder name the
  previous version has there, so a folder renamed by hand stays renamed.
  Marauder adds the torrent paused, renames the folder, and has the client
  recheck it, so an update reuses the files already in that folder instead
  of downloading everything again into a second folder. Works with
  qBittorrent, Transmission and Deluge; magnets and single-file torrents
  keep the tracker's name. Combined with replace-on-update, "delete the old
  files" is refused, because both versions share the folder. See
  `docs/folder-name.md`. (Ref #225)

## [1.24.0] - 2026-10-18

### Added

- **Mobile navigation.** On screens narrower than the `md` breakpoint the
  sidebar was hidden and nothing replaced it, so no page was reachable from
  the UI. The header now shows a menu button that opens a slide-out drawer
  with the same page list and sign-out as the sidebar. It closes on a link
  press, Escape, the close button, a backdrop press or any route change.
  The rest of the chrome follows: below `sm` the header keeps only icons,
  page headers stack their title above their buttons, the content gutter
  shrinks, a topic row drops its poster and tightens its spacing, and a
  delivery chip can no longer run past the card edge (which made phone
  browsers zoom the page out, so it looked off-centre). (Ref #199)

### Removed

- **The `cfsolver` Cloudflare sidecar.** Nothing in Marauder called it, and it
  could not pass the current Cloudflare challenge. Cloudflare-gated trackers
  use FlareSolverr (`deploy/docker-compose.solver.yml`). The Helm chart no
  longer deploys a `cfsolver` pod, the Compose stacks lose the `cfsolver`
  profile, and releases stop publishing `ghcr.io/artyomsv/marauder-cfsolver`.
  The unused `MARAUDER_CFSOLVER_ENABLED` and `MARAUDER_CFSOLVER_URL` settings
  are gone; leaving them set does nothing. Kustomize and plain-manifest
  Kubernetes installs must delete the old pod once; see "Upgrades & backups"
  in `docs/kubernetes.md`. A Compose stack started with `--profile cfsolver`
  drops the old container with `docker compose up -d --remove-orphans`.

## [1.23.0] - 2026-10-01

### Added

- **Per-topic "Add updates paused" and "Download only new files" settings.**
  When a torrent is updated (for example a season pack gains an episode),
  Marauder can add the new version paused, or skip the files the previous
  version already had and download only the new ones. A file counts as the
  same when its name and size match. When Marauder cannot tell which files are
  new (a magnet link, or no earlier file list to compare with), it adds the
  torrent paused and says so in the notification. Works with qBittorrent,
  Transmission and Deluge. See `docs/update-policy.md`. Ref #205

## [1.22.0] - 2026-09-29

### Added

- **You can now choose how often each topic is checked.** The add and edit
  topic forms have a "Check interval" list, from 15 minutes to 7 days. A series
  that gets a new episode once a week no longer needs a check every 15 minutes.
  Each topic row shows its interval. The default for a new topic is still
  15 minutes. When you make the interval shorter, the next check moves closer,
  so it comes within the new interval. The API refuses an interval shorter than
  5 minutes or longer than 7 days (`check_interval_sec` on `POST /topics` and
  now also on `PUT /topics/{id}`). Ref #204

### Changed

- **The default branch is now `master` (was `main`).** Links to files on
  GitHub redirect on their own, but raw download links do not: if you saved
  an install command such as
  `curl -fsSLO https://raw.githubusercontent.com/artyomsv/marauder/main/deploy/docker-compose.ghcr.yml`,
  replace `/main/` with `/master/`. The README, the getting-started guide and
  marauder.cc show the new links. A local clone needs
  `git branch -m main master && git fetch origin && git branch -u origin/master master && git remote set-head origin -a`.

## [1.21.3] - 2026-09-24

### Fixed

- **Checking many Tapochek topics at once no longer fails with error 503.**
  Tapochek refuses requests that arrive together, so after v1.21.1 stopped the
  repeated logins, a bulk "Check now" still failed every topic but the first.
  Marauder now starts Tapochek topic checks at least 5 seconds apart, sends
  only one request to the site at a time, and tries a request once more,
  after a short pause, when the site answers 503. The wait for a free slot
  does not count against a check's timeout, and a long queue of Tapochek
  topics no longer delays checks of other trackers. A topic that is reset or
  deleted while it waits is skipped instead of checked. Ref #198.

## [1.21.2] - 2026-09-24

### Fixed

- **Scrolling the Topics page no longer repaints the whole screen.** The soft
  background glow was pinned to the window in a way that made the browser
  repaint the full viewport on every scroll frame, which made scrolling stutter
  on large or high-resolution screens. It now sits on its own layer and looks
  the same. The topic list card also no longer blurs the background behind it,
  and only topics in an error state pulse their status dot. Hovering a button
  such as "Add topic" no longer repaints the whole topic list either: buttons
  now lighten their colour on hover instead of applying a brightness filter.
  Ref #201.

## [1.21.1] - 2026-09-24

### Fixed

- **Tracker logins no longer run before every topic check.** Marauder now
  reuses your tracker session while it is still valid, and logs in only when it
  is missing or has expired. When several of your topics on one tracker are due
  at the same time, they now share a single login. Before, each topic sent its
  own login, and Tapochek answered a burst of them with `503`, so some topics
  failed at random. Applies to every tracker that uses an account.

## [1.21.0] - 2026-09-22

### Added

- **A "Report page HTML" action on each topic**, for when a tracker parses
  fine for one person and not another. It re-fetches that tracker page the way
  a check reads it and offers a file to attach to a bug report. Issue #186
  took five days because the only copy of the page that showed the bug was
  the reporter's, and they had to find it by hand in 110 KB of markup.
  Tapochek only for now; the action is hidden for trackers that cannot export
  their page yet.

  The file holds **only the parts of the page Marauder's parser reads** — for
  Tapochek the title, the torrent table and the opening post — each exactly
  as the tracker sent it, and it says which parts are included and which the
  page did not have. The rest of the page is left out on purpose: that is
  where a tracker keeps your session, your login forms and your username.
  Inside the included parts, session ids, tokens, keys, echoed cookies and
  your tracker username are still replaced with `MARAUDER-REDACTED` as a
  backstop, even if the tracker login fails. The file is redacted, not
  guaranteed clean: the UI says so and asks you to skim it.

## [1.20.3] - 2026-09-22

### Fixed

- **Hardened the Tapochek filename lookup against a trailing `&nbsp;`.** The
  1.20.2 fix anchored the release filename on its `.torrent` suffix followed by
  optional whitespace — but Go's `\s` does not match `&nbsp;`, and this tracker
  emits those freely (its size cell reads `1.39&nbsp;GB`, and its release-type
  banner ends with one). Had the filename cell ever gained one, every Tapochek
  check would have failed at once — issue #186 again, with a new trigger. The
  suffix is now matched after the text is decoded, not inside the pattern.
  Stored change tokens are unaffected. (#186)

### Note on 1.20.1

- The 1.20.1 entry below presents the "your account is not allowed to download
  this release" wording as the answer to #186. That wording describes a real
  Tapochek state and is worth having, but it was **not** the cause of the
  reported failures. The actual cause — the tracker colouring the filename cell
  by the reader's relation to the release — was found and fixed in 1.20.2.

## [1.20.2] - 2026-09-21

### Fixed

- **Tapochek topics you already seed no longer fail every check** with
  `torrent block carried no usable fields`. Tapochek colours the torrent
  header and its download link by *your* relation to the release — one class
  for a stranger, another for someone who already seeds it — and the plugin
  anchored the release filename on the stranger's class. So a topic worked
  until you downloaded it and broke from then on, which is also why it could
  not be reproduced from an account that did not have the torrent. The
  filename is now found by its `.torrent` suffix, which no viewer's state can
  change. (#186)

## [1.20.1] - 2026-09-21

### Fixed

- **Tapochek TV-series topics now show their cover art.** Tapochek serves two
  page templates: film and game topics mark the cover with an aligned `<var>`,
  while series topics use a plain `<img class="poster">`. Only the first was
  read, so every series topic was stored with no image — and nothing backfills
  one afterwards. Screenshots in the same post are still ignored, and a page
  carrying both markers keeps the image it already had. (#186)
- **Tapochek now says when your account is not allowed to download a
  release**, instead of reporting `torrent block carried no usable fields`.
  Tapochek gates downloading on ratio, rank and a daily cap, and a gated
  account still receives the whole torrent table — only the download link is
  replaced. That read as a broken parser. The generic message now also names
  which field it lost, so genuine template drift is diagnosable from the
  topic row. (#186)

## [1.20.0] - 2026-09-21

### Added

- Per-topic **notify-only** mode: watch a tracker page and get a notification
  when a new release appears, without sending anything to a download client.
  No download client is required. An optional sub-setting also announces the
  release already present when the topic is first checked. (#184)

## [1.19.10] - 2026-09-08

### Security

- **The backend image no longer ships the 23 Trivy findings code scanning
  had open against it.** Every one had a published fix. Twenty-one were in
  Alpine's `libssl3`/`libcrypto3` 3.5.7-r0 — one HIGH (CVE-2026-14456, QUIC
  server memory exhaustion), four MEDIUM and the rest LOW, all in QUIC, CMP,
  DTLS or CMS code paths. The Marauder binary is statically linked
  (`CGO_ENABLED=0`) and never loads OpenSSL; the library is in the image only
  because `wget` (the healthcheck) and `apk` depend on it. The other two were
  in `golang.org/x/crypto` v0.55.0 (CVE-2026-56855, CVE-2026-78662), both in
  its `ssh` package; Marauder imports only `argon2`. Low real exposure, but
  the scanner blocks on HIGH and the fixes were free.

  The runtime stage now runs `apk upgrade` before installing packages, so the
  image picks up the v3.24 repo's 3.5.8-r0 instead of whatever the
  `alpine:3.24` tag last baked in — a durable fix, not a one-off tag bump.
  `golang.org/x/crypto` moves to v0.56.0, which requires Go 1.26, so the
  backend's `go` directive, the Go toolchain in its CI jobs, the golangci-lint
  pin (v2.13.2, built with Go 1.26) and the documented dev commands moved from
  1.25 to 1.26 together.

  The frontend image had the same shape of problem one scan later: eight
  findings (seven HIGH) in Alpine's `libuuid` 2.42.1-r0 under `nginx:1.31-alpine`,
  fixed in 2.42.3. Its Dockerfile already ran `apk upgrade`, but only for
  `libexpat`, so every new base-package CVE needed its own edit. It now
  upgrades every package, like the backend.

## [1.19.9] - 2026-09-04

### Added

- **Tapochek works, and every bundled tracker is now validated.** Tapochek
  was the last plugin left at fixture-only "alpha", and it turns out it had
  never worked at all — the same failure Toloka had. It also gains a real
  title and cover art (`WithMetadata`), so a new topic no longer shows as
  "Tapochek topic 289113".

  Verified end-to-end against the live site with a real account on
  2026-09-04: login, rejection of a wrong password, session verification,
  change detection with a stable token, title and poster resolution, and a
  real `.torrent` download whose bytes parse as a torrent. The new
  build-tagged `tapochek_live_test.go` makes that re-runnable and reads
  credentials from the environment, so none are stored in the repo.

### Fixed

- **Tapochek had never worked at all.** `Check` looked for `Info hash:`
  followed by 40 hex characters. That English label does not exist on this
  Russian site — and neither does an infohash or a magnet, on any release
  page, to a guest **or** to a signed-in member (five live releases checked).
  Every Tapochek topic therefore failed with "no infohash found", forever.

  As with AniDub and Toloka, the change token is now derived from the
  release's torrent block: the download id, the `.torrent` filename, the
  release size, and the registration timestamp an uploader's re-upload moves.
  Download and thanks counts are deliberately excluded — they drift on their
  own and would make every check look like a new release. Two traps in that
  block are pinned by tests: the download cell carries "Размер .torrent файла
  9 KB" *above* the release's own `Размер:` row, and the registration `<span>`
  carries a `title` attribute holding a relative age ("10 часов") that changes
  every hour.

- **Tapochek reported a wrong password as a working account, and a live
  session as dead.** `Login` inspected neither the status nor the body, so
  any response counted as success. `Verify` looked for `logout.php?sid=`, a
  string this site has never emitted, so it always answered "not signed in".
  Both signals were broken at once, in opposite directions, which left the
  credentials page unable to say anything true.

  Both now read the server's `bb_data` cookie, whose `uid` field is the
  account id and which a guest is issued **not at all**. A successful login
  answers `302` with an empty body, so there is nothing in the page to match
  on success — the cookie is the only honest signal.

- **The Tapochek plugin dialled any host a stored URL named.** Only
  `CanParse` consulted the domain allowlist; `fetch` had no guard at all,
  unlike rutor/rutracker/nnmclub/toloka. Every request is now checked before
  it is dialled, and again on each redirect hop, and `canonicalURL` forces
  `https` so a stored `http://` topic cannot put the session cookie on the
  wire in plaintext. The guard also trusts the admin's configured active
  domain, which `registry.DomainAllowed` does not consult — without that the
  plugin could build every URL against its own configured host and then
  refuse to dial it.

- **A Tapochek download could hand your torrent client an HTML login page.**
  `download.php` answers a session it does not accept with **200** and a
  login page, so the status check alone let it through. The bytes are now
  required to be bencoded, and the failure is reported as an expired session
  rather than as a parse error.

- **The Tapochek plugin ignored the site's character set.** Every label the
  parser anchors on is Cyrillic and the site serves `windows-1251`, so
  against the raw bytes the regexes matched nothing — the live run found the
  torrent block and then reported it as carrying no fields. Pages are now
  transcoded before parsing while the `.torrent` bytes deliberately are not,
  since decoding binary would corrupt the file. The login failure page needed
  the same treatment: without it a rejected password degraded to a vague "no
  session was established" instead of naming the credentials.

- **The Tapochek unit tests were built on an invented page.** The fixture
  used a `Мультсериал :: Tapochek.net` title and an English `Info hash:`
  label, neither of which the site has ever served, so the tests proved only
  that the regexes matched a page nobody had written. They are replaced with
  markup captured from the live site, including both traps above. Every
  account-scoped value in the new fixtures is invented — the `bb_data` `uk`
  field is a persistent-login key that signs in without the password, and a
  real `.torrent` embeds a per-account passkey in its announce URL.

## [1.19.8] - 2026-09-03

### Added

- **Toloka works, and is now searchable.** The plugin gains `WithSearch`
  (`tracker.php?nm=`, UTF-8 — this tracker is not cp1251 like RuTracker), so
  Toloka releases can be found from **Topics → Add topic → Search trackers**
  with title, size and seeder count. Search is login-gated on Toloka's side,
  so without an account it reports "needs a tracker account" rather than an
  empty result set — a guest gets the search form back with zero rows and no
  error at all, and reporting that as "no matches" would be a lie.

  `Login` and `Verify` now read the server's `toloka_data` cookie, which
  carries a `userid` (`-1` for a guest, the account id once signed in) and is
  re-issued on every response. One server-supplied signal, no language
  matching. Because everything on Toloka is behind login, a missing torrent
  block now asks `Verify` and reports `registry.ErrSessionExpired` instead of
  a parse failure, `Download` refuses a body that is not bencoded (the login
  gate answers `200` with HTML), and an `HTTP 429` is reported as the rate
  limit it is — the tracker throttles after roughly a dozen requests in
  twenty seconds.

  Toloka moves from **alpha** to **validated**: login, rejection of a wrong
  password, session verification in both directions, change detection with a
  stable token, search, and a real `.torrent` download were all exercised
  against the live site with a real account on 2026-09-03. The new
  build-tagged `toloka_live_test.go` makes that re-runnable and reads
  credentials from the environment, so none are stored in the repo.

- **The Add-topic form now says when it is working.** Pasting a URL fires two
  lookups — identify the tracker, then resolve its title and poster — and a
  login-gated tracker has to warm a session before it can even read the page,
  so both can take seconds. Until now the form showed nothing at all during
  that, so it looked inert and users retyped the URL or gave up. There is now
  an "Identifying tracker…" line under the field and a skeleton card that
  occupies exactly the box the resolved preview will, so nothing jumps when it
  arrives. Both wait for typing to settle, so neither flickers per keystroke.

### Changed

- **Docs and the marauder.cc site now say Kinozal needs a solver.** The
  Cloudflare change was recorded in `docs/trackers.md` but had not reached the
  site or the roadmap, so the Kinozal page — the one a search visitor lands on
  — still described a plain login-and-scrape setup that no longer works at all.
  The tracker table, the tracker page, the Cloudflare FAQ and `docs/ROADMAP.md`
  all now name the requirement.

- **`docs/ROADMAP.md` no longer calls validated plugins "alpha".** Kinozal,
  LostFilm, AniDub, NNM-Club, Anilibria and Rutor were all verified against
  live sites over the past months and the README and site said so, but the
  roadmap still carried their original "alpha, fixture-tested" lines. Tapochek
  is now the only tracker marked alpha there, which matches every other page.

### Fixed

- **Toloka had never worked at all.** `Check` looked for `Info hash:` followed
  by 40 hex characters. That English label does not exist on this Ukrainian
  site — and neither does an infohash or a magnet, on any release page (four
  live releases checked). Every Toloka topic therefore failed with
  "toloka: no infohash found", forever.

  As with AniDub, which had the identical problem, the change token is now
  derived from the release's torrent block: download id, `.torrent` filename,
  size, and the registration timestamp that moves when an uploader replaces
  the file. Seeder counts are deliberately excluded — they drift on their own
  and would make every check look like a new release. Both the size and date
  patterns step from the label cell straight into the value cell, because a
  lazy match wanders into `<span title="Розмір частини: 2&nbsp;MB">` and
  tracks the piece size instead of the release.

- **A wrong Toloka password was reported as a successful login.** A
  successful login answers `302` with an **empty body**, and the real failure
  page ("Такий псевдонім не існує, або не збігається пароль") contains
  neither "помилка" nor "error" — the two words `Login` searched for. So the
  check could never fire: a typo'd password was saved and shown as working,
  and `Verify` then declined to check it. Both signals failed at once. The
  session cookie replaces both.

- **The Toloka plugin dialled any host a stored URL named.** Only `CanParse`
  consulted the domain allowlist; `fetch` had no guard at all, unlike
  rutor/rutracker/nnmclub. Every request is now checked before it is dialled,
  and again on each redirect hop, and `canonicalURL` forces `https` so a
  stored `http://` topic cannot put the session cookie on the wire in
  plaintext.

- **The Toloka unit tests were built on an invented page.** The fixture used
  a `Серіал :: Toloka.to` title and an English `Info hash:` label, neither of
  which the site has ever served, so the tests proved only that the regexes
  matched a page nobody had written. They are replaced with markup captured
  verbatim from the live site, including the two traps that broke the first
  draft of this rewrite.

- **Kinozal was fully blocked by Cloudflare — search *and* monitoring.**
  Kinozal started answering a plain Go client with a managed challenge on
  `/browse.php`, `/details.php` and `/get_srv_details.php` (measured
  2026-09-03; the site root still returns 200). The plugin sent no Cloudflare
  clearance on any request, so search reported "search failed on this
  tracker", and login, checks and downloads failed the same way behind it.
  Every Kinozal request now replays the solver-minted `cf_clearance` cookie
  together with the User-Agent it was issued for — the cookie is bound to the
  User-Agent, so sending one without the other is the same as sending
  neither — and a stale clearance is dropped and re-minted exactly once.

  A Kinozal deployment without `MARAUDER_FLARESOLVERR_URL` set now says so
  (`solver_missing`) instead of blaming the tracker. The shared logic moved
  out of the RuTracker plugin into a new `cfclearance` package rather than
  being copied, so both trackers get the same three-way "who is at fault"
  split.

- **A LostFilm search that matched nothing was reported as a broken search.**
  LostFilm changes the SHAPE of its JSON with the result count: a search that
  matches returns `{"data":{"series":[…]}}`, one that matches nothing returns
  `{"data":[],"result":"ok"}` — PHP encodes an empty associative array as a
  JSON array. Decoding straight into the object form made every zero-result
  query fail with "cannot unmarshal array into Go struct field", so the user
  was told the search broke when in fact nothing had matched. Only those two
  shapes are now accepted; anything else is still a real error, so a changed
  endpoint cannot quietly become "no results".

- **A topic added by URL on a login-gated tracker got no name and no poster.**
  The Add-topic preview and the topic-create path both resolved metadata
  anonymously, and a fully gated tracker answers a guest with a stub — Toloka
  serves an empty `<title>` — so the topic was stored with a placeholder name
  and an empty image. The scheduler self-heals a placeholder name on the first
  check, but nothing backfills an image, so the poster never appeared. Both
  paths now resolve as the signed-in user, reusing the same warmed credential
  the tracker search already used. Anonymous stays the fallback: no stored
  account, or a login that fails, simply resolves less.

  Toloka also gains `WithMetadata`, reading the release title and the `og:image`
  poster the site publishes in its page head.

- **A poster URL scraped off a tracker page is now scheme-checked before it is
  stored.** The value is persisted once and then rendered into an `<img src>`
  for everyone who later views the topic, so a hostile or compromised page
  offering `javascript:` or `data:` would have been stored and replayed in
  every viewer's browser. Only `http`/`https` with a host survive, applied
  centrally so it covers every current and future tracker plus the preview
  endpoint. `/trackers/preview` also gains the same per-user single-flight
  gate `/trackers/search` has, so a burst of re-pastes cannot become a burst
  of tracker logins.

- **Topics auto-created by the Sonarr integration got no title and no poster
  on a login-gated tracker.** The fix above reached the Add-topic form and the
  `POST /topics` API but not the Sonarr poller, which still resolved metadata
  anonymously — and a gated tracker answers a guest with a stub rather than an
  error, so the resolve did not fail, it succeeded at reading nothing. The
  poller now resolves as the topic's **owner**, using the same warmed
  credential the search and preview paths use. Fail-open: a Sonarr grab still
  becomes a topic when no account is stored or the login fails, and the name is
  flagged a placeholder so the scheduler self-heals it on the first check.

## [1.19.7] - 2026-09-03

### Added

- **Rutor now delivers the real `.torrent` file, plus title and poster.**
  `Download` reads the release magnet from the topic page as before, then
  upgrades it to the actual torrent bytes from the mirror's download host
  (`https://d.rutor.info/download/<id>`) — a magnet has to find DHT/PEX peers
  before a client can resolve its metadata, and the file does not. The file is
  accepted **only** when its infohash matches the page magnet, because `Check`
  derives the topic hash from that magnet and a mismatched file would record a
  delivery that never matches the check; any failure falls open to the magnet,
  so a download-host outage degrades rather than breaks. It is returned
  *without* a magnet alongside it, since qBittorrent's `Add` prefers
  `MagnetURI` whenever it is set and would otherwise throw the file away.

  The plugin also implements `WithMetadata` now: the AddTopic preview and the
  stored topic get the real release name and poster instead of a
  "Rutor torrent 1104877" placeholder. Titles are stripped of the mirror's own
  branding — every mirror renders `<title>` as `rutor.info :: Real Name`, and
  that prefix was previously stored as part of the display name. Only a name
  that matches a mirror Marauder actually knows is stripped, so a release
  called `Halo.3::ODST` or `S.W.A.T :: Season 8` keeps its own title.

  Both the magnet and the poster are now read from the block that holds them
  (`<div id="download">` and `<table id="details">`) rather than from the first
  match on the page: a rutor topic page also lists "similar releases" with
  magnets of their own, and matching the first one would have monitored a
  different release. Nested tables are handled by the shared depth-balanced
  scanner, and both anchors fail open to the previous whole-page behaviour.

### Fixed

- **Rutor pointed at a dead mirror, so every check, search and download
  failed.** The compiled default domain was `rutor.org`, which is a **stale
  clone**: measured 2026-09-03 its newest front-page release was id 1087871
  while the live mirrors were already at 1104882 — roughly 17,000 releases
  behind — and it answers every current topic id with
  `404 Раздача не существует` from behind Cloudflare. Because `canonicalURL`
  rewrites each request onto the active domain, a topic added from a working
  mirror was still fetched from `rutor.org` and reported as a bare 404, which
  reads like the tracker being down rather than a wrong-host bug.

  `defaultDomain` and `knownDomains` move to `rutor.info` (canonical) and
  `new-rutor.org`. `rutor.org` survives in a new `parseDomains` list so topics
  added before this release still parse, but no request is ever built against
  it and domain rotation can no longer land there — rotation never migrates
  back, so a dead host in the ring is a one-way trip. The two live mirrors
  share one id space, so a topic URL from either resolves against the other;
  only `rutor.info` serves `.torrent` bytes, so `torrentURLs` tries the active
  domain's `d.` host and then falls back to the canonical one.

  The plugin's SSRF guard was extended to allow exactly one shape beyond the
  mirrors themselves — a single `d.` prefix on an allowed host — by stripping
  the prefix and re-checking the base, so `d.evil.com` is refused exactly like
  `evil.com` is. The same guard now also runs on **every redirect hop**, not
  just the first URL: previously a mirror operator (or whoever picks up a
  lapsed mirror domain — rutor.org is already a stale clone) could 302 a topic
  page at an internal address and have its `<title>` surfaced in the UI.

- **The rutor magnet lost its trackers.** The magnet regex stopped at the bare
  `&` of the page's HTML-escaped `&amp;`, so every `&tr=` announce URL and the
  `&dn=` name were cut off, leaving a hash-only magnet that can only be
  resolved through DHT. That is the payload the new `.torrent` path falls back
  to — i.e. it was weakest exactly when the download host was broken. The
  escaped form is now matched and unescaped, verified against live markup.

- **A rutor infohash could be silently truncated.** The btih pattern accepted
  any run of hex characters, so a base32 magnet (`urn:btih:ABCDEF2345MNOP…`)
  yielded a 10-character partial match that `Check` recorded as the topic hash
  and reported as success. The hash is now parsed by `infohash.FromMagnet`,
  which accepts 40-hex or 32-base32 and rejects anything else, so a malformed
  magnet fails loudly. Deriving it there instead of from a second regex also
  guarantees `Check` and `Download` agree on what the topic is.

- **A stored `http://` rutor topic was fetched in plaintext.** `canonicalURL`
  re-pointed the host but kept the stored scheme, and the magnet on that page
  is the value `Check` trusts and the `.torrent` is verified against. It now
  forces `https`.

- **One stalled rutor mirror could starve every other download host.** The
  scheduler hands `Download` a single `TrackerHTTPTimeout` (30s) for the page
  fetch *and* all four `.torrent` candidates together, and the loop passed that
  one context to each attempt. A host that stalls rather than refusing — a
  blackholed mirror, which is what a dying one does — consumed the entire
  budget, and the reachable canonical host then failed instantly on an expired
  context. The magnet fallback was still correct, but it was taken while a
  working `.torrent` was one request away. Each candidate now gets its own 8s
  slice of the caller's context (`context.WithTimeout` takes the earlier
  deadline, so this can never extend the parent), and the loop stops early on
  an already-dead parent rather than blaming the mirrors for our own expired
  budget in the exhaustion warning.

- **A rutor poster URL was passed through with any scheme.** `ResolveMetadata`
  returned the uploader-controlled `src` verbatim into `topics.image_url`,
  which the frontend renders as an `<img src>`. Only `http(s)` and relative
  forms are accepted now; a bare-relative `src` is resolved against the mirror
  rather than reaching the browser unresolved.

  Rutor is now **validated** rather than alpha: verified end-to-end against the
  live site with no account on 2026-09-03 (change detection, a real `.torrent`
  for topics on both mirrors, metadata, and search), and the check is
  re-runnable via the new build-tagged `rutor_live_test.go`
  (`go test -tags=live -run TestLive ./internal/plugins/trackers/rutor/...`),
  which is excluded from CI because it touches the real site.

- **The nightly client canary blamed torrent clients for a registry outage**
  (issues #166, #167, #168 — a repeat of #119-#121). On 2026-08-28 all three
  `latest` acceptance legs died on `toomanyrequests` before a single container
  started, and three issues were filed saying *"a new upstream release likely
  changed the client's API contract"* about qBittorrent, Transmission and
  Deluge — none of which had been contacted. `acceptance.sh` exited `1` for
  every failure, so the workflow had no way to tell the two apart.

  The refusals came from **lscr.io**, which serves the linuxserver client
  images; Docker Hub had already served `db` and `gateway` in the same jobs
  seconds earlier. The July guard (a green pinned baseline implies a real
  canary failure) did not hold either: registry quotas are time-based, and that
  night the limit was hit only by the later canary legs.

  - `acceptance.sh` now retries the stack bring-up up to three times with a
    30s/60s backoff, and exits `75` (`EX_TEMPFAIL`) when the images still
    cannot be fetched, instead of `1`.
  - The canary workflow reads that code: `75` becomes a run annotation and
    files nothing, and only a genuine failure — the images arrived, the stack
    came up, and the client rejected the plugin handshake — files or comments
    on an issue.
  - A registry failure no longer reddens the pinned baseline either, which
    also runs on release tags against immutable image tags.
  - New `deploy/acceptance/lib.sh` holds the registry-failure classifier,
    unit-tested by `lib_test.sh` against the real log lines from the run that
    filed the false issues, and run in CI as the `Acceptance helper tests` job.
    The patterns are deliberately narrow: a broad match would classify a real
    upstream regression as infrastructure and silence the canary.

## [1.19.6] - 2026-08-21

### Fixed

- **RuTracker could not work on any shipped deployment stack, and said so in a
  way nobody could act on** (issue #158). RuTracker has been behind a
  Cloudflare challenge since 2026-07-28 and needs a FlareSolverr container to
  mint a clearance. No stack ever connected the two: the prebuilt GHCR stack
  neither shipped a solver nor even passed `MARAUDER_FLARESOLVERR_URL` to the
  backend (so setting it in `.env` did nothing), the source-build stack passed
  the variable but shipped no solver, the dev overlay started a solver and
  waited for it to be healthy but never told the backend its address, and the
  Helm chart's `arr.flaresolverr` deployed a container the backend was never
  pointed at. Every install therefore reported *"Blocked by Cloudflare — this
  tracker needs a browser to get through"*, which reads as a browser Marauder
  is about to open. It never was: the browser is a container the operator has
  to run, and nothing in the product said so.

  - New `deploy/docker-compose.solver.yml` overlay starts FlareSolverr **and**
    wires `MARAUDER_FLARESOLVERR_URL` in a single step, for either production
    stack. The two switches are deliberately not separately flippable — a
    solver nothing points at is indistinguishable from no solver at all.
  - `docker-compose.ghcr.yml` now passes `MARAUDER_FLARESOLVERR_URL` /
    `MARAUDER_FLARESOLVERR_TIMEOUT` through to the backend at all.
  - The dev overlay points the backend at the FlareSolverr it already starts.
  - `arr.flaresolverr.enabled=true` now sets the URL on the backend too.
  - `config.MARAUDER_FLARESOLVERR_URL` is rejected while
    `arr.flaresolverr.enabled=true`, following the chart's existing
    reserved-key convention rather than silently picking a winner. An empty
    override would otherwise suppress the chart's value and leave the freshly
    deployed solver wired to nothing — issue #158 arriving through Helm.
  - New `registry.ErrClearanceNotConfigured` sentinel and `solver_missing`
    error code separate "no solver was ever configured" from "a configured
    solver failed" (`solver`) and "the solver answered and the tracker is
    genuinely gated" (`cloudflare`). Topics now say *"No Cloudflare solver is
    configured… Run a FlareSolverr container and point
    MARAUDER_FLARESOLVERR_URL at it"*, and the Accounts page says the same.
    Unlike a failed mint it is **not** treated as transient: a missing setting
    does not fix itself in 60s, so it takes the ordinary exponential backoff
    instead of retrying against the tracker forever.
  - The `cloudflare` message no longer promises a browser. It now names the
    real remaining cause — the solver's clearance was rejected, which is
    almost always a split egress, since Cloudflare binds the clearance to the
    requesting IP.
  - Docs: `docs/trackers.md` listed RuTracker as **Cloudflare: No** (stale
    since 2026-07-28) and now carries a setup section; `getting-started.md`
    never mentioned RuTracker or FlareSolverr; `deploy/.env.example` pointed at
    a `--profile arr` that does not exist; and marauder.cc claimed "the bundled
    compose stack can start one for you", which was not true of either
    production stack.

  - A configured solver that answers with an unusable clearance (a cookie
    without the User-Agent it was issued for, or vice versa — either alone is
    still refused by Cloudflare) is now reported as a solver failure. It
    previously fell through to the `cloudflare` message, which told the user
    their clearance had been *rejected* over an egress-IP mismatch when nothing
    had been minted to reject, sending them after a VPN problem that did not
    exist.
  - The solver overlay puts FlareSolverr on its own Docker network, joined only
    by the backend. FlareSolverr is an unauthenticated browser-proxy by design,
    and the default flat bridge would have exposed it to the LAN-facing gateway,
    the frontend, and any torrent client layered in from the test-clients
    matrix. The Helm chart already did the equivalent via its NetworkPolicy. The
    docs now state plainly that FlareSolverr has no authentication.
  - Tracker search no longer blames the user's account for a Cloudflare
    problem. RuTracker's search is login-gated, so a missing or unreachable
    solver arrived as a failed login and rendered "tracker login failed — check
    your account under Accounts", sending a user with perfectly good
    credentials to re-enter them. `GET /trackers/search` gains `solver_missing`
    and `solver` per-tracker error codes alongside `login_failed`.
  - `ErrClearanceUnavailable` is now matched by sentinel in the scheduler's
    `classifyCause`, not only by message. Its text is assembled from whatever
    the provider failed with, so its wording is not Marauder's to keep stable —
    and the embedded cause is typically a dial error against the solver's own
    port, which fell through to the network passes and rotated the tracker's
    domain over an outage of our own infrastructure.
  - The dev overlay's FlareSolverr declares `networks: [default]` explicitly so
    that layering the solver overlay on top unions the two network lists rather
    than replacing them. Without it Prowlarr — the reason that service exists in
    the dev stack — silently lost the solver, with no Compose error.

### Security

- **A solver URL containing credentials is no longer logged verbatim.**
  `MARAUDER_FLARESOLVERR_URL` is operator-supplied and may carry userinfo when
  it points at a self-hosted solver behind auth (`http://user:pass@host:8191`);
  it was written to the boot log at Info as given. The password is now masked.
## [1.19.5] - 2026-08-16

### Fixed

- **A misconfigured backoff ceiling can no longer make a topic due on every
  tick.** `MARAUDER_CHECK_MAX_BACKOFF` is read straight from the environment
  and nothing validates it, so setting it to `0` — a plausible reading of "no
  maximum" — or to a negative duration produced a zero-or-negative retry delay.
  That puts `next_check_at` at or before `now()`, and since checks are selected
  with `next_check_at <= now()` the topic came due on every tick: the same
  unbounded retry against the tracker and the torrent client that the 1.19.4
  overflow fix removed, reached through configuration instead of arithmetic.
  A non-positive ceiling now falls back to the documented 6h default, and the
  delay computation funnels through a single guard that substitutes a one-minute
  retry for any non-positive result. A deliberately short `check_interval_sec`
  is untouched — the guard corrects misconfiguration, it does not impose a
  minimum poll rate.

## [1.19.4] - 2026-08-16

### Fixed

- **A topic that keeps failing is no longer re-checked every tick forever.**
  Exponential backoff computed the delay as
  `time.Duration(float64(base) * math.Pow(2, attempt))`, which overflows an
  int64 once a topic has failed enough times — 27 consecutive errors at a
  60s check interval, 23 at 15 minutes. An out-of-range float-to-Duration
  conversion is undefined in Go and saturates to the minimum int64, so the
  delay came out *negative*: it passed the "cap at 6h" clamp untouched
  (a negative value is not greater than the cap) and set the next check
  roughly 292 years in the past. The topic was then due on every scheduler
  tick, so backoff silently inverted into hammering the tracker and the
  torrent client once a minute, indefinitely. Seen on a topic with 651
  consecutive errors holding `next_check_at = 1734-05-07`. The delay is now
  computed with integer math that cannot overflow, and the cap is the
  starting value rather than a clamp applied afterwards.

## [1.19.3] - 2026-08-15

### Fixed

- **A tracker whose mirror stops resolving is no longer reported as a
  credentials problem, and now recovers on its own.** The scheduler stamps
  `auth failed:` onto every error from the login path, and the classifier
  checked that prefix before it checked for network failures — so a DNS
  failure surfaced as "Login failed or the session expired — check this
  tracker's credentials". The misdiagnosis also disabled the cure: `auth`
  is not one of the codes that trigger domain rotation, so a tracker
  parked on a mirror that had stopped resolving could never step off it.
  Seen on LostFilm with a custom mirror that went dead — 13-22 consecutive
  errors with no path back. Network-class failures now outrank the
  wrapper, matching how Cloudflare and solver errors are already handled;
  a genuine credential rejection is unaffected.
- **A torrent client that is down no longer blames the tracker or rewrites
  its domain.** A failed submit arrives as `Post "http://host:port/...":
  context deadline exceeded`, which reads exactly like a tracker timeout —
  so the topic reported "Tracker didn't respond in time" and the tracker's
  active domain was rotated to a mirror on the strength of it. Seen with
  an unreachable Transmission: LostFilm rotated off `www.lostfilm.tv`
  eight milliseconds after the submit timed out, on a tracker that had
  just authenticated and found new episodes. A failure to save a topic's
  episode progress had the same shape with the database in place of the
  client. Both now carry a typed marker and distinct `client` and
  `internal` error codes, are named as such in the UI in English and
  Russian, and sit outside the set that domain rotation reacts to.

## [1.19.2] - 2026-08-05

### Fixed

- **A restart no longer parks Cloudflare-gated topics on a 30-minute
  backoff with the wrong explanation.** FlareSolverr spends about nine
  seconds launching its browser, while the scheduler begins checking a
  second after the backend boots — so every RuTracker topic due at startup
  failed to mint a clearance, fell through to a bare request, and recorded
  "Blocked by Cloudflare — this tracker needs a browser to get through"
  about a browser that was still starting. Three changes: a failed mint is
  now reported as a solver problem rather than a tracker wall (new
  `registry.ErrClearanceUnavailable`, classified `solver`, which also stops
  the solver's own "connection refused" from rotating the tracker's
  domain); such a failure counts as transient, so the topic retries in a
  minute instead of half an hour; and the dev/arr Compose stacks gained a
  FlareSolverr healthcheck that the backend waits on. Requests the tracker
  does not actually block still succeed while the solver is down, and a
  genuine challenge with a healthy solver is still reported as Cloudflare.
- **Solves that could never finish are refused instead of started.** The
  minimum solve budget was 5s while real RuTracker challenges measure
  10.9-13.4s, so 15s and 8s budgets passed the guard and then timed out —
  and because FlareSolverr serialises, each abandoned browser blocked the
  next topic's fetch. The floor is now 20s.

## [1.19.1] - 2026-08-02

### Removed

- **Three tracker plugins whose sites no longer exist: `hdclub`,
  `unionpeer` and `freetorrents`.** Every advertised tracker domain was
  probed against the live internet on 2026-08-03. HD-Club shut down in 2017
  and `hdclub.org` now redirects to an unrelated file-hosting affiliate
  site — `details.php`, `login.php` and `browse.php` all 404 there. All
  three Unionpeer domains are gone: `.org` and `.com` serve domain-parking
  pages, `.net` is NXDOMAIN. `free-torrents.org` has no DNS A record on any
  resolver. Marauder now bundles 13 trackers instead of 16. Topics stored
  against the removed trackers will report a missing plugin.

### Fixed

- **Kinozal's default domain no longer resolves.** `kinozal.tv` returns
  SERVFAIL from both `8.8.8.8` and `1.1.1.1` (broken authoritative
  nameservers), so a fresh install started on a host it could never reach.
  The compiled default is now `kinozal.me`, with `kinozal.guru` as a mirror;
  `kinozal.tv` stays in the allowlist so already-stored topic URLs keep
  parsing.

- **Kinozal topic names kept the mirror's branding.** Each mirror ends its
  page `<title>` with its own domain (`Кинозал.МЕ`, `Кинозал.GURU`) where
  the plugin trimmed only the literal `Кинозал.ТВ`, so any non-`.tv` mirror
  left the tail glued to every topic display name. The suffix is now matched
  by pattern, and a release title that legitimately contains `" :: "` is
  left intact.

- **A retired tracker domain could still be picked as a live one.** A
  plugin's `Domains()` list does three jobs at once: it decides which topic
  URLs parse, which hosts the admin can select, and which hosts automatic
  rotation may rotate onto. Kinozal keeps the SERVFAIL'd `kinozal.tv` for
  the first job, which silently made it eligible for the other two — so
  rotation could land back on it, and an install with it explicitly
  selected would keep it across the upgrade instead of falling back to the
  working default. URL recognition is now a separate list from the
  fetch/rotation candidates.

- **NNM-Club's documented setup was obsolete.** `docs/trackers.md` told
  users to start a `cfsolver` sidecar profile for it. That service was
  superseded by the FlareSolverr clearance minter, and NNM-Club serves
  Marauder the real page over an ordinary request anyway — verified
  end-to-end against a live release topic with no credentials and no
  solver. Its catalogue status moves from alpha to validated.

- **Two dead mirrors removed from the domain allowlists, so automatic
  rotation can no longer strand a working install on them.** `nnmclub.me`
  is a parked domain, and `lostfilm.win` answers `200 OK` with a zero-byte
  body while closing the connection on any real path — a host that answers
  without serving looks reachable to a rotation check but fails every
  fetch. NNM-Club keeps `nnmclub.to`; LostFilm keeps `lostfilm.tv` and
  `lostfilm.run`.

## [1.19.0] - 2026-08-02

### Fixed

- **"Test login" reported success for credentials the tracker had rejected.**
  On Anidub a wrong password came back as HTTP 200 with the login form
  re-rendered, and the plugin only looked for two error phrases — neither of
  which the site actually emits (it says "неверное", the plugin matched
  "не верный"). Its `Verify` was a stub returning "logged in" without making a
  request, so nothing caught the miss. Anidub now checks the response status,
  matches the wording the site really sends, and confirms the session by
  fetching an authenticated page.

- **Anidub topics could never be checked.** The plugin looked for a
  `data-hash` attribute that the site does not emit anywhere — not on film
  pages, not on series pages — so every check failed with "no infohash found".
  Anidub publishes no infohash on the page at all, so the change token is now
  derived from the torrent block (id, filename, size). Seeder and leecher
  counts are deliberately excluded: they move constantly and would make every
  check look like a new release.
- **Anidub topics showed "Anidub: 12412-opasnost-…" instead of a title.** The
  title sits inside `<h1><span id="news-title">`, and the plugin's pattern
  required text directly inside the `<h1>` — so it matched nothing, which also
  meant the scheduler's placeholder self-heal could never repair the name.

### Added

- **Anidub resolves a real title and poster** when adding a topic
  (`WithMetadata`), so the Add form preview is populated instead of blank. The
  poster lookup is scoped to the topic's own art — unrelated sidebar posters
  appear earlier in the page and would otherwise be picked.
- **A credential is validated against a fresh session.** Previously a sign-in
  reused whatever session the tracker already had, so re-testing a credential
  or rotating to a wrong password could be confirmed by a session the tested
  password never established.
- **An unrecognised tracker page is reported as unverified, not as a
  rejection.** Only the measured signal (the login form on an anonymous page)
  is treated as proof that a session is not signed in; anything unfamiliar
  reports "could not be verified" instead of refusing to save a credential
  that may well be correct.

### Changed

- **Tracker plugins that cannot verify a session now say so** instead of
  claiming success. Toloka and Unionpeer have no known logged-in marker; adding
  or testing an account for them now reports "saved, but the sign-in could not
  be verified" rather than a green tick. The credential still works — the
  difference is that Marauder no longer implies it checked something it did
  not.

## [1.18.0] - 2026-08-02

### Added

- **Check now** — retry a topic immediately instead of waiting out its backoff.
  A failing topic can back off for up to six hours, which is right while a
  tracker is down and wrong once you have fixed the cause; previously the only
  way to force a check was Reset, which removes the downloaded torrents from
  your client. Available per row and over a multi-select. Not offered for
  paused topics, since those are not checked at all.

## [1.17.0] - 2026-08-01

### Fixed

- **RuTracker was stuck in anonymous mode: tracker search reported "needs a
  tracker account" and downloads delivered a magnet with no announce URL.**
  Marauder now logs in again. FlareSolverr is used to solve the Cloudflare
  challenge once and Marauder replays the resulting clearance on its own
  requests, instead of proxying every fetch through the browser — which could
  not carry a `.torrent` and could not sign in, so login had been disabled
  outright. Searches return results again, and downloads deliver the real
  `.torrent` with its announce list, so torrents connect to peers instead of
  sitting on "Downloading metadata".
- RuTracker session checks no longer report a healthy login as expired when the
  site is challenging requests.

### Added

- RuTracker: solve-the-captcha login, used when the tracker asks for one.
  RuTracker imposes a captcha on a client it distrusts and drops it again after
  a successful sign-in, so this appears only when needed; a mistyped code can be
  retried with a fresh image instead of restarting.
- `marauder_flaresolverr_clearance_total` metric (minted/cached/error). A
  healthy install mints rarely — a sustained rate points at a changing egress
  IP, which the clearance is bound to.

## [1.16.0] - 2026-07-30

### Added

- Reset a topic to re-download from scratch, per topic or over a multi-select.
  Removes the already-delivered torrents from the client (optionally deleting
  their files), clears the topic's check state and per-episode progress, and
  queues an immediate re-check. Settings, event history and paused status are
  kept (the delivery records themselves are cleared, by design);
  torrents that could not be removed are reported as warnings rather than
  blocking the reset. Overlapping resets of the same topic are refused, and a
  multi-select reset is sent a few topics at a time rather than all at once.

## [1.15.1] - 2026-07-29

### Fixed

- **RuTracker topics broke again, with "no infohash found in topic page" and
  a "Redirecting..." display name.** Three compounding defects, all now
  fixed:
  - Every FlareSolverr request created a fresh browser and re-solved the
    Cloudflare challenge (10-20s measured). FlareSolverr serialises requests,
    so several topics checking at once queued past the scheduler's budget and
    all failed. A **session is now created once and reused**, and released on
    shutdown. This was the root cause.
  - Those timeouts were classified as network errors, which triggered
    **domain rotation** — reading our own transport's slowness as the tracker
    being unreachable. Solver failures now carry their own `solver` error
    code, excluded from the rotation gate. Rotation is one-directional, so a
    single overload permanently migrated the tracker to a worse domain.
  - `rutracker.nl` was in the rotation ring but serves only a 5 KB
    "Redirecting..." stub with no torrent content — it is **removed**. This
    is what rotation landed on, and what produced both symptoms.

  **An install already stuck this way now heals itself on upgrade:** the
  domain store re-validates the persisted active domain at boot and discards
  one the plugin no longer recognises, falling back to the canonical host. No
  manual SQL or settings change is needed.

- Hardening found while reviewing the above:
  - Session acquisition no longer holds a lock across the network call. A
    plain mutex is not cancellable, so a caller could block well past its own
    deadline (measured ~1.2s over a 200ms budget) — and because the scheduler
    has one worker pool shared by every tracker, a sick solver delayed checks
    for trackers that never touch it.
  - A failed `sessions.create` is negative-cached, so a solver that cannot
    make sessions is asked once per cooldown instead of once per request.
  - A replaced session is now destroyed rather than just forgotten
    (FlareSolverr holds one browser per session and does not expire them by
    default), and "session gone" detection requires wording that actually
    means absent — a capacity message no longer discards a healthy session.
  - A request whose remaining deadline is too short to finish is refused
    instead of being floored, so the solver is not left driving a browser for
    a request nobody is waiting on — which, since it serialises, blocked the
    next topic.
  - An unsolved challenge now reports as `cloudflare`, not `solver`: the
    solver answered fine and the tracker is genuinely gated, so the previous
    message ("the tracker itself is probably fine") was misleading.
  - Solver classification matches our own error prefix rather than the bare
    product name, so a tracker URL containing it cannot suppress rotation.
  - New `marauder_flaresolverr_sessions_total{result}` metric plus a log line
    when a fetch degrades to session-less. That degradation *is* the outage,
    and nothing measured it.

## [1.15.0] - 2026-07-28

### Fixed

- **RuTracker topics reported "invalid credentials" when the account was
  fine.** RuTracker now fronts requests with a Cloudflare challenge; the
  plugin tested for a logged-in marker, didn't find one on the interstitial,
  and blamed the password. Verified against the live site — the stored
  account is valid and the block is network-level. A new
  `registry.ErrCloudflareChallenge` sentinel and a `cloudflare` error code
  surface an accurate message instead. The code is matched ahead of the
  HTTP-status and keyword passes, which would otherwise reclassify its 403
  as an auth failure.
- **The Cloudflare solver reported success unconditionally.** `cfsolver` set
  `ok: true` after a fixed 8-second sleep without ever checking whether the
  challenge cleared, and advertised `HeadlessChrome` in its User-Agent —
  which Cloudflare fingerprints directly. It now polls until the challenge
  actually clears, returns a real error on timeout, and presents a stock
  Chrome UA. With those fixes it genuinely clears RuTracker's challenge.
  Adds the first unit tests for this module.
- Removed the dead `rutracker.cr` mirror (NXDOMAIN) from the rotation ring.
- The solve budget sent to FlareSolverr now tracks the caller's remaining
  deadline instead of the configured timeout. The scheduler grants a check
  only `MARAUDER_TRACKER_HTTP_TIMEOUT` (+5s), so the configured 60s was
  unreachable — the caller always cancelled first, leaving a browser working
  on a request nobody awaited and surfacing a context cancellation rather
  than a real "challenge not solved" answer.
- `cf_clearance` is now the sole proof that a challenge was passed. `__cf_bm`
  is bot-management telemetry that Cloudflare also sets on the interstitial,
  so accepting it could end the poll while still on the challenge page —
  reintroducing the false-success behaviour this release removes.

### Known limitation

- The solver's clearance cookie **cannot** be reused by Marauder's HTTP
  client: Cloudflare binds it to the TLS fingerprint of the client that
  earned it, so replaying it from Go still returns 403 even with the same IP,
  User-Agent and full browser headers. RuTracker stays unreachable until
  requests are issued through the browser itself. Evidence and the proposed
  browser-as-fetcher design are in
  `docs/superpowers/specs/2026-07-28-rutracker-cloudflare-design.md`.

## [1.14.0] - 2026-07-27

### Fixed

- **Repeated "New release detected" events and notifications while a
  download keeps failing.** A failed download deliberately persists the
  topic's *old* hash so the change is re-detected and retried, which meant
  every retry tick re-emitted `release.found` — a persisted **and**
  notifiable event. One unreachable torrent client turned a single release
  into dozens of history rows and dozens of push notifications. It is now
  deduped on the pre-check `ConsecutiveErrors` snapshot, the same guard
  `check.failed` already used, so it fires once per error episode.

### Added

- **`topic_events` history retention.** The table was append-only with
  nothing ever deleting from it, so a topic's timeline grew for the life of
  the install. A background pruner now trims rows older than
  `MARAUDER_EVENTS_RETENTION_DAYS` (default 90) every
  `MARAUDER_EVENTS_PRUNE_INTERVAL` (default 24h); set the retention to `0`
  to keep history forever.

### Changed

- The per-topic history timeline collapses runs of consecutive same-type
  events into a single row with a `×N` count and the time range they span,
  so a burst of repeats no longer buries the events that differ.

## [1.13.0] - 2026-07-23

### Added

- **In-app tracker search** (#129): the AddTopic card gains a **Search
  trackers** tab — type a title, get live results from every searchable
  tracker (Rutor, Kinozal, LostFilm, and Anilibria anonymously; RuTracker
  with a stored account), click one to prefill the topic URL into the
  normal add flow. New optional
  `registry.WithSearch` plugin capability, `GET /api/v1/trackers/search`
  (concurrent per-tracker fan-out, fail-open, per-user single-flight
  guard), `supports_search` in `/system/info`, and a
  `marauder_tracker_search_total{tracker,result}` metric. Cyrillic
  RuTracker queries are cp1251-encoded (`forumcommon.EncodeWindows1251Query`)
  so they actually match.

## [1.12.0] - 2026-07-22

### Added

- feat(trackers): per-tracker domain configuration with known mirrors and
  validated custom domains (Settings → Tracker domains, admin-only),
  automatic mirror rotation on network failures, and mirror-stable topic
  dedup (#126).

## [1.11.2] - 2026-07-18

### Fixed

- fix(anilibria): Sonarr variant matching falls back to locating the
  torrent's variant key anywhere in the grabbed release title, so indexers
  that don't place the AniLiberty label at the end of the title keep the
  codec/quality pin working after infohash changes.

### Changed

- The AniLiberty tracker is now marked **validated** on marauder.cc and in
  `docs/trackers.md`, after read-only verification of the live v1 API
  contract (hex infohashes, matching magnet `btih`, populated `updated_at`).

## [1.11.1] - 2026-07-18

### Fixed

- fix(anilibria): recognize current `aniliberty.top/anime/releases/release/*`
  URLs and monitor them through the official AniLiberty v1 API. Sonarr-created
  topics preserve the grabbed torrent's codec/quality variant as its infohash
  changes, while legacy `anilibria.tv/release/*.html` topics keep working.

## [1.11.0] - 2026-07-04

### Added

- feat(notify): update notifications now include the release author's latest
  tracker comment (issue #110). When a new release is detected, Marauder
  walks the topic thread backward from its newest page (bounded) and extracts
  the newest comment made by the topic author — on many trackers the uploader
  posts a short note
  explaining what changed (added episodes, fixed quality, repack details).
  The excerpt (length-capped, tags stripped) renders as an `Author update:`
  block in Telegram (italic), email and Pushover, and as an `author_comment`
  JSON field on webhooks (omitted when absent). Implemented for RuTracker and
  NNM-Club via a new `WithAuthorComment` tracker capability; trackers without
  it behave exactly as before, and any fetch/parse failure falls back to the
  plain notification — it can never fail or slow down a check.

### Changed

- feat(notify): Telegram notifications are easier to scan — blank lines
  separate the title, body, author comment and links; Source/Marauder render
  as short link anchors instead of long raw URLs (falling back to plain text
  for hosts Telegram can't anchor, e.g. `localhost`); and the sent-to-client
  notification no longer repeats the full topic title in its body.

## [1.10.0] - 2026-07-04

### Added

- feat(notify): notifications now include the topic's original tracker URL
  (issue #109). Release-detected, sent-to-client, download-completed,
  check-failed and topic-added notifications carry a `Source:` link to the
  original tracker page alongside the existing Marauder UI link, across all
  notifiers: Telegram and email render a labeled `Source:` line, webhooks gain
  a `source_url` JSON field, and Pushover appends the source to the message
  text (its single supplementary-url slot stays on the Marauder link). Topics
  without a source URL render unchanged — no empty `Source:` line.

### Fixed

- fix(notify): Telegram messages are now sent with HTML parse mode and proper
  escaping instead of legacy Markdown. Previously a title or URL containing an
  unbalanced `_`, `*`, `` ` `` or `[` made the Telegram Bot API reject the
  whole message with 400 "can't parse entities", silently dropping the
  notification.

## [1.9.0] - 2026-06-28

### Added

- feat(topics): replace the previous version on update instead of stacking
  duplicate torrents (issue #101). A per-topic "Replace previous version on
  update" toggle (with an optional "delete old files from disk" sub-option, on
  by default) makes the scheduler remove the previously delivered torrent from
  its download client when a single-release topic is updated. Implemented for
  qBittorrent, Transmission, Deluge and µTorrent via a new `WithRemoval` client
  capability. Default is unchanged (keep all versions); per-episode trackers are
  never affected.

## [1.8.1] - 2026-06-28

### Fixed

- fix(security): close tracker SSRF, fix CI security-scan blind spots

## [1.8.0] - 2026-06-28

### Added

- feat(sonarr): support multiple Sonarr instances

## [1.7.0] - 2026-06-27

### Added

- feat(topics): suggest qBittorrent categories when adding a topic

## [1.6.0] - 2026-06-26

### Added

- **Friendly topic check-errors** — when a tracker check fails, the scheduler
  now classifies the failure into a stable code (`timeout`, `unreachable`,
  `auth`, `parse`, `plugin_missing`) stored in `topics.last_error_code`
  alongside the raw error. The Topics UI renders a localised, human-readable
  message (English + Russian) instead of raw Go errors like
  `context deadline exceeded`, while keeping the raw detail in a hover tooltip
  for debugging.

## [1.5.0] - 2026-06-26

### Added

- Typed event taxonomy with per-event notifier subscriptions (new releases, sent-to-client, errors) and a read-only per-topic event timeline. Download-finished event emission is deferred to a later phase (#93).
- "Download finished" notifications: a background watcher detects when a delivered torrent finishes downloading and emits a `download.completed` event to subscribed notifiers (#93).
- Live updates over Server-Sent Events: the backend now streams events (checks, releases, download progress/finished) to the UI via `GET /api/v1/events` with one-time ticket auth and reconnect replay (#93).
- The web UI now consumes the live event stream: download progress, "checking…"/next-check status, and new-release/finished updates arrive over SSE in real time (the status poll is now only a fallback) (#93).

### Changed

- Existing notifiers subscribed to the legacy `updated` event now also fire on `download.completed` ("download finished"): the legacy alias maps to the full new-release / sent-to-client / finished set (#93).

## [1.4.1] - 2026-06-25

### Fixed

- fix(topics): stop resolved titles being overwritten on scheduler check

## [1.4.0] - 2026-06-24

### Added

- **Sonarr integration** — Marauder can now automatically take over monitoring
  of updateable forum-tracker topics that Sonarr grabs. A background poller
  reads Sonarr's grab history and, for each grab from a supported tracker
  (RuTracker, Kinozal, …), auto-creates a Marauder topic owned by the admin
  using a configured default client/category/download dir, so future torrent
  updates flow back to the same download client Sonarr imports from. Configured
  at the admin-only **Integrations** page: Sonarr URL + API key (with
  a connection test), poll interval, allowed trackers, and defaults. The poll
  is conservative — go-forward only on first enable (no historical flood),
  idempotent (deduped by topic URL), and fail-open if Sonarr is unreachable.
  (#86)

## [1.3.0] - 2026-06-24

### Added

- **Default notifiers** — mark one notifier per type (Telegram, email, …) as
  default with a `default` badge, and edit existing notifiers (display name,
  events, config, default flag) via the Notifiers page. (#85)

### Changed

- **Topic notifications without an explicit notifier now route to your default
  notifiers only** (previously: all configured notifiers). If no default is
  set, such topics send no notification — mark a default on the Notifiers page.
  Per-topic notifier overrides are unaffected. (#85)

### Fixed

- **Topic errors now fire an `error` notification.** Previously only a
  credential session-expiry triggered the notifier `error` event; a failed
  tracker check, a failed download/client submit, or a missing plugin were
  recorded on the topic but never notified. They now notify the topic's
  notifier (override or defaults), once per error episode (deduped so a topic
  retrying on backoff doesn't spam). (#85)

## [1.2.0] - 2026-06-23

### Added

- feat(nnmclub): anonymous-only support + credentials disclaimer

## [1.1.3] - 2026-06-22

### Fixed

- **arm64 images now contain arm64 binaries** — the `backend` and `cfsolver`
  Dockerfiles hardcoded `GOARCH=amd64`, so the published `linux/arm64` images
  shipped an amd64 binary that failed with `exec format error` on real
  `aarch64` hosts. They now cross-compile to BuildKit's `TARGETARCH`. The
  release workflow now verifies each published platform's binary architecture
  (and execs it under QEMU as a liveness check), failing the build if a binary
  is the wrong architecture. (#74)

## [1.1.2] - 2026-06-22

### Fixed

- **Duplicate qBittorrent deliveries are now idempotent** — when a torrent's
  infohash is already present, qBittorrent rejects a re-submit (with `409
  Conflict`, or `200 "Fails."` on older versions like 5.1.4), which previously
  drove the topic into the `error` state even though the torrent was correctly
  present and downloading. Marauder now verifies the payload's infohash is
  actually present and treats such a rejection as a successful delivery;
  genuine failures (infohash absent) still surface as errors. (#76)

## [1.1.1] - 2026-06-22

### Fixed

- **qBittorrent category is now set on the torrent** — a topic's category was
  folded into the save path but never sent as qBittorrent's native `category`
  field, so completed torrents had an empty category and tools like Sonarr
  (which discover downloads by category) could not import them. The category is
  now sent on `/api/v2/torrents/add`. (#75)

## [1.1.0] - 2026-06-22

### Added

- **Per-topic notifier override** — a topic can route its new-release
  notifications to one specific notifier instead of the global notifier set,
  via an optional `Notifier` selector on the Add/Edit Topic form. No override
  keeps the existing behaviour (all subscribed notifiers fire). (#51)

## [1.0.7] - 2026-06-21

### Changed

- **qBittorrent is now validated end-to-end** and promoted from `alpha` to
  `validated` on marauder.cc. Verified against a real qBittorrent container:
  login, magnet/.torrent submit, and live download status by infohash.

## [1.0.6] - 2026-06-21

### Fixed

- fix(rutracker): prefer authenticated .torrent over hash-only magnet

## [1.0.5] - 2026-06-21

### Fixed

- fix(ci): stop suppressing release.yml on the release-cut commit

## [1.0.4] - 2026-06-21

### Fixed

- The "Marauder vs monitorrent" comparison page (`/vs/monitorrent`) advertised
  a stale "Latest release v1.0.0"; it now renders the current version from the
  shared site config so it stays in sync with releases (#55).

## [1.0.3] - 2026-06-21

### Added

- **Kinozal metadata resolution** (`WithMetadata`): the AddTopic form now
  resolves a real title + poster from a Kinozal topic URL (cp1251-decoded
  `<title>` + `og:image`), matching the RuTracker/LostFilm experience.

### Changed

- **Kinozal is now validated end-to-end** and promoted from `alpha` to
  `validated` on marauder.cc. Verified against a live account: login,
  infohash resolution, metadata, and download → torrent-client delivery.

### Fixed

- **RuTracker delivered a hash-only magnet that left qBittorrent stuck on
  "Downloading metadata" forever** (#52). RuTracker page magnets carry no
  announce URLs, so on a private tracker the client could never find peers.
  `Download` now prefers the authenticated `.torrent` from `dl.php` (which
  carries the announce list and full info dict), validates it is a real
  bencoded torrent before submitting, and falls back to the page magnet only
  when credentials are absent or the `.torrent` is unavailable. The fallback
  is now logged so a dead session no longer silently re-triggers the stuck
  state, and the bencode parser gained a nesting-depth bound (the dl.php
  response is the first remote, untrusted input it validates).
- **Kinozal checks reported `no infohash found in topic page`** (#48): the
  plugin scraped the details page, which doesn't carry the hash. It now reads
  the infohash from the authenticated `get_srv_details.php?id=<id>&action=2`
  endpoint and tolerates both `Инфо хеш` / `Инфо хэш` spellings.
- **AddTopic display name** kept the previous tracker's title when the URL was
  changed; an auto-filled name now refreshes on URL change while a user-typed
  name is preserved.

## [1.0.2] - 2026-06-18

### Added

- `deploy/docker-compose.test-clients.yml`: a client-only integration test
  matrix that spins up every supported download client across versions —
  qBittorrent `5.2.1` and `5.1.4`, Transmission `4.1.2` and `4.0.6`, Deluge
  `2.2.0`, and a profile-gated µTorrent `v2.1.0` — each with a healthcheck and
  a pinned image tag, host ports bound to `127.0.0.1` in the 34xxx range. It
  composes standalone (poke clients on their host ports) or layered onto the
  base stack so the backend reaches each client by Docker service DNS. All
  five client plugins were verified end-to-end against their real containers
  via the Marauder API (create-client → plugin `Test()` login/connect).
- Client acceptance CI (`.github/workflows/client-acceptance.yml` +
  `deploy/acceptance/acceptance.sh`): nightly matrix that creates every
  supported client through the Marauder API against a real container, on a
  pinned baseline (blocking, also runs on tags to gate releases) and on each
  client's latest image (non-blocking canary that auto-files a deduped issue
  when an upstream release breaks a client — the early warning that issue #38
  lacked).

### Fixed

- qBittorrent client setup failing against qBittorrent 5.2.x with
  `client test failed: login failed: status=204 body=""` (#38). qBittorrent
  5.2.0 changed the WebUI `/api/v2/auth/login` success response from
  `200 "Ok."` to `204 No Content`; the plugin previously accepted only the
  legacy form and rejected valid logins. Login success is now decided by a
  `loginSucceeded` helper that accepts both contracts while still rejecting
  failures — including a `204` carrying an unexpected body. Verified
  empirically against linuxserver/qbittorrent `5.1.4` (200 `Ok.`) and `5.2.1`
  (204, empty).

## [1.0.1] - 2026-06-01

### Added

- Prebuilt container images published to GitHub Container Registry
  (`ghcr.io/artyomsv/marauder-{backend,frontend,cfsolver}`) and a no-clone
  `deploy/docker-compose.ghcr.yml` pull stack that ships the gateway nginx
  config inline via Compose `configs:`. This is the first release to publish
  images — v1.0.0 was tagged before the release pipeline existed.
- `docs/getting-started.md`: a full guide covering both the prebuilt-image
  and build-from-source install paths, version pinning, and troubleshooting.

### Fixed

- `release.yml` now stamps the build version, commit, and date into the
  published images via build args; previously the released binary reported
  `0.0.0-dev` from `/api/v1/system/info`.

### Changed (Phase 7 — host port migration to 34xxx range)

Marauder previously exposed the gateway on host port `6688`, the dev
overlay used `8679` / `8680` / `55432` / `6611` / `9191`, and the SSO
overlay used `8643`. All of these violate
`~/.claude/rules/local-port-ranges.md`, which requires host-exposed
ports to live in the `30000-49999` range to avoid colliding with
gcloud emulators, IDE debuggers, framework defaults, and other dev
tools that compete for low-numbered ports.

This phase migrates every host-exposed port to the `34xxx` namespace
(Marauder = project number 4 in the `3Xxxx` mnemonic). **Container-
internal ports stay unchanged** per the rule's scope clarification —
only the host side of the `ports:` mapping moves.

### New host port allocation

| Service | Old | New | Container-internal |
|---|---|---|---|
| Gateway (prod) | `6688` | **`34080`** | 6688 |
| Vite dev server | `5174` | **`34000`** | n/a |
| Backend (dev overlay) | `8679` | **`34081`** | 8679 |
| Frontend container (dev overlay) | `8680` | **`34001`** | 8081 |
| Postgres (dev overlay) | `55432` | **`34432`** | 5432 |
| qBittorrent (dev overlay) | `6611` | **`34611`** | 6611 |
| Transmission (dev overlay) | `9191` | **`34091`** | 9091 |
| Keycloak (sso overlay) | `8643` | **`34643`** | 8643 |

`55432` was actually the worst offender — completely out of the
allowed range (above 49999). The old `6611` for qBittorrent and
`9191` for Transmission were in forbidden 6xxx/9xxx zones.

### Files changed

- **`deploy/docker-compose.yml`** — gateway port mapping now
  `${MARAUDER_HOST_PORT:-34080}:6688`. Defaults for
  `MARAUDER_PUBLIC_BASE_URL` and `MARAUDER_CORS_ORIGINS` updated to
  `http://localhost:34080`.
- **`deploy/docker-compose.dev.yml`** — every published port wrapped
  in env vars with `34xxx` defaults: `MARAUDER_DEV_DB_PORT`,
  `MARAUDER_DEV_BACKEND_PORT`, `MARAUDER_DEV_FRONTEND_PORT`,
  `MARAUDER_DEV_QBIT_PORT`, `MARAUDER_DEV_TRANSMISSION_PORT`.
- **`deploy/docker-compose.sso.yml`** — Keycloak host port → `34643`
  (still listens on 8643 internally so the docker-network DNS link
  `http://keycloak:8643/realms/marauder` from the backend
  `MARAUDER_OIDC_ISSUER` still works). `MARAUDER_OIDC_REDIRECT_URL`
  default is the browser-facing host port `http://localhost:34080/...`.
- **`deploy/.env.example`** — every `localhost:6688` reference and
  `MARAUDER_HOST_PORT=34080` documented at the top of the Server
  section.
- **`deploy/keycloak/realm-marauder.json`** — `redirectUris`,
  `webOrigins`, and `post.logout.redirect.uris` all updated to
  `localhost:34080`.
- **`backend/internal/config/config.go`** — `CORSOrigins` and
  `PublicBaseURL` envDefault tags now point at `34000` (Vite dev) and
  `34080` (gateway).
- **`frontend/vite.config.ts`** — dev server `port: 34000` (was
  5174). The `/api` proxy default target is now
  `http://localhost:34081` (the dev compose backend host port).
- **`.github/workflows/e2e.yml`** — every `curl` to `localhost:6688`
  → `localhost:34080`, and `localhost:6611` → `localhost:34611`.
- **`README.md`, `CONTRIBUTING.md`, `docs/PRD.md`, `docs/oidc.md`,
  `docs/test-e2e-magnet.md`** — all quick-start instructions, sample
  curl commands, and infrastructure tables updated.
- **`site/src/pages/{features,index,install}.astro`** — marketing
  copy and code blocks updated.
- **`CLAUDE.md`** — Ports section rewritten with the full new
  allocation table including the env var override knobs.

### Why this matters

The previous `6688` port worked fine in isolation but was a ticking
time bomb on a developer machine running multiple services
simultaneously. The user's `docker ps` showed:
- `projectr-x` already owns the entire `31xxx` band
- `test-me-ai` uses `45xxx`
- `gotenberg` and `clamav` squat on `3100` and `3310`
- `keycloak-shared-dev` sits on `9080`

Marauder's `6688` happened not to collide but `8679` / `8680` /
`6611` / `9191` from the dev overlay all could have. Pushing every
host port into the `34xxx` band gives Marauder its own isolated
namespace and aligns with the global rule.

### Fixed (Phase 6 — credential test false-positive hotfix)

A user reported entering an intentionally wrong username, clicking the
"Test login" button on the Credentials page, and seeing the UI report
success. Root cause analysis found **three layered bugs** across the
handler and all 8 forum-tracker plugins:

- **`credentials.go` handler discarded `Verify`'s bool return.** The
  `Test` handler did `if _, err := wc.Verify(...); err != nil` —
  `Verify` returns `(bool, error)` where the bool is "is the session
  still alive". When the user wasn't really logged in, Verify returned
  `(false, nil)` and the handler treated the missing error as success.
  The `Create` and `Update` handlers didn't call `Verify` at all,
  relying on `Login` returning nil as the success signal.
- **`rutracker.go` Login ALWAYS succeeded** due to an
  `|| resp.StatusCode == 200` escape hatch in its success check. The
  login page always returns 200 (with a "wrong password" form on
  failure), so Login never failed regardless of credentials.
- **`tapochek.go` Login had no check at all** — it just did the POST,
  closed the body, and set `sess.LoggedIn = true`. `Verify` returned
  `(true, nil)` unconditionally. Tapochek was effectively a "trust
  whatever the user typed" credential sink.
- **`lostfilm_session.go` Login was fragile** — only checked for the
  substring `"error"` in the response body, with no HTTP status check
  and no positive success indicator. `Verify` checked for the literal
  word `"logout"` which could false-positive on any page that happened
  to mention it (meta descriptions, cookie banners, etc).
- **Every other forum tracker** (`kinozal`, `nnmclub`, `anidub`,
  `toloka`, `unionpeer`, `hdclub`, `freetorrents`) did only
  negative-indicator detection: "does the response body contain the
  phrase for 'wrong password' in the target language?". Fragile,
  dependent on upstream wording staying stable.
- **11 `body, _ := io.ReadAll(...)` discards** across these 8 plugins
  violated `~/.claude/rules/go-conventions.md` (never assign to `_`
  without justification). I caught and fixed this pattern in
  `scheduler.go` during the Phase 5 refactor but missed the tracker
  plugins.

### What changed

- **`loginAndVerify` helper** in `credentials.go`: runs Login + Verify
  and fails if EITHER step fails, explicitly treating
  `Verify(...) == (false, nil)` as failure with a clear error
  message. Used uniformly by `Create`, `Update` (password-rotation
  branch), and `Test`. This is the primary fix — even if a plugin's
  Login has a false-positive, Verify's positive-indicator check
  (authenticated page contains a logged-in marker) catches it.
- **`rutracker.go`**: removed the `|| resp.StatusCode == 200` escape
  hatch. Login now requires the positive `id="logged-in-username"`
  marker in the response body.
- **`tapochek.go`**: `Verify` now hits `/index.php` and looks for a
  `logout.php?sid=` nav link (phpBB authenticated-only pattern). A
  permissive "always true" was the worst possible default.
- **`lostfilm_session.go`**:
  - `Login` now requires HTTP 200 and a non-empty body in addition to
    the negative-indicator check. Real LostFilm success returns a
    JSON user object; empty or non-200 is explicitly rejected.
  - `Verify` now requires BOTH a specific `href="/logout"` anchor AND
    the absence of the login form (`type="password"` / `name="mail"`).
    Belt-and-suspenders — a site redesign would have to flip both
    signals at once to silently break the check.
- **`credentials_test.go`** (new): table-driven regression test for
  `loginAndVerify`. The `verify returns (false, nil) — the
  regression the user reported` case is pinned closed forever.
- **All 8 forum plugin bodies** now propagate `io.ReadAll` errors
  with `%w` wrapping instead of discarding them with `_`.
- **`tapochek_e2e_test.go`** fake server updated to serve an
  `/index.php` page with the `logout.php?sid=` marker that the new
  Verify expects.

### Known limitations

The 7 forum plugins with only-negative-indicator Login checks
(`kinozal`, `nnmclub`, `anidub`, `toloka`, `unionpeer`, `hdclub`,
`freetorrents`) are still somewhat fragile in isolation — a wording
change to the login page would break them. But `loginAndVerify` in
the handler makes this defense-in-depth: the handler always calls
Verify after Login, and Verify uses positive indicators. A regression
would require BOTH the negative-indicator AND the Verify marker to
drift at the same time. If any plugin's Verify also turns out to be
too loose, the same helper makes it easy to audit — it's one call
site for all 8 plugins.

### Phase 5 — code-review remediation (parallel-agent refactor)

A four-agent code review (security-officer + code-reviewer + rules-
compliance + qa) of the Phase 4 commits surfaced ~25 findings ranging
from a real correctness bug (mid-loop submit failure marking
`updated=false`) to an SSRF in the LostFilm redirector chain to a
brittle stringly-typed cross-package error contract. This phase fixes
all of them. Work was split into 8 tracks across 7 parallel agents
plus an orchestrator, with file ownership designed to avoid edit
conflicts.

### Added (Phase 5a — typed sentinel + shared extra package)
- **`backend/internal/plugins/registry/errors.go`** (new) — exports
  `var ErrNoPendingEpisodes = errors.New("no pending episodes")`. Per-
  episode trackers (currently only LostFilm) wrap this via `%w` from
  `Download` when the pending list is empty; the scheduler matches it
  via `errors.Is`. Replaces the previous `strings.Contains` substring
  match that was the brittle inter-package contract flagged by every
  reviewer.
- **`backend/internal/extra/`** (new package) — exports
  `extra.Int(m, key)`, `extra.StringSlice(m, key)`,
  `extra.String(m, key, fallback)`. Reads values out of the untyped
  `map[string]any` blobs that `domain.Topic.Extra` and
  `domain.Check.Extra` carry, handling JSON-roundtrip shape drift
  (`[]string`→`[]any`, `int`→`float64`). Both `lostfilm.go` and
  `scheduler.go` had near-identical local copies of these helpers
  before; both now import the shared package and the local copies
  are deleted.

### Changed (Phase 5b — scheduler refactor + 10 new unit tests)
- **`runCheck` split** into a thin orchestrator + `loadCredentials` +
  `downloadAllPending` + `recordResult`. `runCheck` is now ~30 lines
  (was 125) and each piece is independently testable.
- **C-1 fix — mid-loop submit failure now records progress.** Previously
  a submit failure on iteration `i > 0` called `RecordCheckResult` with
  hardcoded `updated=false`, forgetting the timestamp of the last
  topic-updated event. Now passes `updated || anySubmitted`.
- **H-5 fix — per-iteration context.** The download loop previously
  shared a single `TrackerHTTPTimeout + 5s` deadline across up to 25
  Download+Check round-trips; a 12-episode series could trip the
  deadline mid-loop and lose `RecordCheckResult` for the successful
  hash. Each iteration now gets its own
  `context.WithTimeout(ctx, TrackerHTTPTimeout)`; persistence calls
  use the parent ctx so they survive iteration deadline expiry.
- **H-6 fix — dropped redundant `tr.Check`.** The loop previously
  refetched the entire LostFilm series page after every single episode
  download (12 episodes = 13 series-page fetches per tick). Remaining
  episodes are now derived locally from
  `check.Extra["pending_episodes"][1:]`.
- **H-7 fix — atomic persistence.** `markEpisodeDownloaded` no longer
  silently swallows persistence failures. Uses the new atomic
  `Topics.MarkEpisodeDownloaded(ctx, id, packed)` repo method (Phase
  5d) when the topics repo implements the optional interface; bubbles
  errors out so the next tick retries.
- **H-8 fix — `maxPerTick` is now configurable** via
  `cfg.SchedulerMaxEpisodesPerTick` (env
  `MARAUDER_SCHEDULER_MAX_EPISODES_PER_TICK`, default 25). Cap-hit logs
  a Warn and increments the new
  `marauder_scheduler_episodes_per_tick_capped_total{tracker_name}`
  counter so operators can see when a runaway tracker is losing
  progress every tick.
- **R-1 fix — discarded errors.** All seven `_ = s.topics.RecordCheckResult(...)`
  call sites in `runCheck` go through a new `recordResult` wrapper
  that logs persistence failures at Warn level. No more silent swallows
  in the hot path.
- **Testability seams**: introduced 5 small consumer-side interfaces
  (`topicsRepo`, `markEpisodeDownloader`, `clientsRepo`,
  `credentialsRepo`, `decryptor`) plus 2 lookup-fn fields
  (`trackerLookupFn`, `clientLookupFn`) on `*Scheduler`. The exported
  `New(...)` constructor signature is unchanged so `cmd/server/main.go`
  still compiles.
- **`backend/internal/scheduler/scheduler_test.go`** (new) — 10 test
  functions covering: hash unchanged, single-payload happy path,
  3-pending-episodes loop, first-iteration error, mid-loop error
  preserves progress, persistence failure mid-loop, max-per-tick cap
  enforcement, fmt-wrapped sentinel matching, table-driven backoff
  curve (7 cases across 0–20 consecutive errors with cap at 6h), and
  the typed sentinel matcher itself. The scheduler package previously
  reported `[no test files]`; this closes
  `techdebt/2-3-scheduler-no-unit-tests.md` (file removed in this
  phase).

### Changed (Phase 5c — LostFilm hardening + 4-file split)
- **HIGH-1 fix — SSRF allowlist.** `fetchTorrentByPacked` previously
  followed any `Location`/meta-refresh URL through external hosts with
  the user's authenticated session cookies attached, with no host
  allowlist. A compromised redirector could have pointed at internal
  addresses or exfiltrated cookies. New `validateRedirectURL`:
  - parses the URL and rejects non-`http(s)` schemes,
  - rejects any host not in `allowedRedirectHosts` (lostfilm.tv +
    its known redirector chain hosts),
  - resolves the host via `net.LookupIP` and rejects loopback,
    private (RFC 1918), link-local, and unspecified addresses.
  Applied to BOTH the v_search next-hop AND the final `.torrent` URL.
  A test seam (`plugin.redirectValidator` field) lets unit tests
  install a permissive validator since httptest uses 127.0.0.1.
- **H-9 fix — `userAgent` reverted to project convention.** Was
  `"Mozilla/5.0 (Marauder; +https://marauder.cc) AppleWebKit/537.36"`
  — the worst of both worlds (still trivially a bot, inconsistent
  with every other plugin). Now `"Marauder/1.1 (+https://marauder.cc)"`
  with an explanatory comment.
- **LOW-4 fix — body preview leakage gone.** The `v_search returned
  no redirect` error previously embedded up to 200 bytes of upstream
  HTML in its message, which the scheduler persisted into
  `topics.last_error` and the UI displayed. If the upstream login
  page contained a CSRF token, it ended up in the DB. Replaced with
  a stable string: `"likely not authenticated, please re-add credentials"`.
- **`Download` returns the typed sentinel** when `pending_episodes`
  is empty, via `fmt.Errorf("lostfilm Download: %w (...)", registry.ErrNoPendingEpisodes)`.
- **Adopted shared extra package** — local `extraInt`,
  `extraStringSlice`, `stringFromAny` deleted; all call sites use
  `extra.Int` / `extra.StringSlice` / `extra.String`.
- **4-file split** — `lostfilm.go` was ~685 lines (over the ~300
  ceiling). Now split across:
  - `lostfilm.go` (~245 lines) — package doc, plugin struct, registry
    registration, `CanParse`, `Parse`, `Check`, `Download`
  - `lostfilm_session.go` — constants, `urlPattern`, `Login`,
    `Verify`, `session`, `fetch`, `fetchURL`
  - `lostfilm_parse.go` — episode regexes, `episodeRef`,
    `parseEpisodes` (now using `sort.Slice`)
  - `lostfilm_redirector.go` — `allowedRedirectHosts`,
    `validateRedirectURL`, `fetchTorrentByPacked` orchestrator,
    `resolveVSearchRedirect`, `pickQualityLink`, `qualityMatches`,
    `sanitiseQuality`
- **Read errors no longer silently dropped** — `Login`, `Verify`,
  `fetch`, and `fetchURL` previously did `body, _ := io.ReadAll(...)`.
  IO errors now propagate with `%w` wrapping.
- **`qualityMatches` unknown-quality fallback removed** — previously
  fell through to `strings.Contains` for unknown tiers, which would
  re-introduce the 1080p/1080p_mp4 trap for any future quality. Now
  returns `false` for unknown qualities, forcing callers to add new
  tiers explicitly.
- **`parseEpisodes`** now uses `sort.Slice` (clearer for typical
  100+-episode series) and the `_ = strconv.Atoi(...)` discards have
  comments noting the regex guarantees digit-only matches.
- **New tests**: `TestValidateRedirectURL` (table-driven, 7 cases
  including allowlist + scheme + loopback + private IP rejection),
  `TestDownloadEmptyPendingReturnsTypedSentinel` (3 subtests asserting
  `errors.Is(err, registry.ErrNoPendingEpisodes)` for nil-Extra,
  empty-slice, and missing-key cases), 2 new `TestQualityMatcher`
  cases for unknown qualities. Existing `TestE2E` and
  `TestRedirectorFlow` updated to install a permissive validator.

### Added (Phase 5d — atomic topics repo + first repo-package tests)
- **`Topics.MarkEpisodeDownloaded(ctx, id, packed) error`** — new
  atomic method that appends a packed episode ID to
  `extra["downloaded_episodes"]` via a single SQL `jsonb_set` +
  `||` expression. Unlike `UpdateExtra` (which read-modify-writes
  the entire blob) this:
  - cannot wipe other extras keys,
  - is safe under concurrent updates,
  - returns `repo.ErrNotFound` if the topic was deleted between
    Check and the loop iteration.
- **`UpdateExtra` no longer silently no-ops** when the topic is gone
  — captures `RowsAffected()` and returns `ErrNotFound`. Marked
  `// Deprecated:` in the doc comment in favor of the new atomic
  method.
- **`scanTopic` no longer swallows malformed JSON** in the `extra`
  blob. Previously `_ = json.Unmarshal(extraRaw, &t.Extra)` returned
  an empty map silently; now returns a wrapped error so the row is
  rejected and the caller can log it.
- **Testability refactor**: `Topics.pool` field changed from
  `*pgxpool.Pool` to a small unexported `topicsPool` interface
  (`Exec` / `Query` / `QueryRow`) so `pgxmock` can slot in. The
  `NewTopics` constructor still takes `*pgxpool.Pool` so callers
  don't change.
- **`backend/internal/db/repo/topics_test.go`** (new) — first tests
  in the `db/repo` package. 10 test functions covering happy
  path / not-found / DB error / nil-map serialization for both
  `UpdateExtra` and `MarkEpisodeDownloaded`, plus a regression
  test that drives `GetByID` through a row with a malformed
  `extra` blob and asserts the new error path. Uses `pgxmock/v3` —
  no Docker Postgres needed.

### Added (Phase 5e — frontend hooks + centralized query keys)
- **`frontend/src/lib/queryKeys.ts`** (new) — `QK` constant exporting
  every React Query key used in the codebase as `as const` tuples:
  `QK.clients`, `QK.client(id)`, `QK.topics`, `QK.credentials`,
  `QK.notifiers`, `QK.systemInfo`, `QK.trackerMatch(url)`,
  `QK.audit`, `QK.systemStatus`. Replaces 20+ inline string-literal
  keys across the page files. A typo in any `invalidateQueries` call
  is now a TypeScript error instead of a silent no-op.
- **`frontend/src/lib/hooks/useSystemInfo.ts`** (new) — wraps the
  `/system/info` query (5-min stale time, no auth) so the AppShell
  version chip and the Settings About card and the Clients,
  Credentials, Notifiers pages all share one cache entry instead of
  five duplicate `useQuery` blocks.
- **`frontend/src/lib/hooks/useLogout.ts`** (new) — extracts the
  refresh-token revoke + auth-store clear + navigate-to-login
  sequence that was duplicated between AppShell and Settings.
  Standardizes both surfaces on SPA navigation (`useNavigate`) —
  Settings previously did a hard `window.location.href = "/login"`
  reload.
- **`frontend/src/lib/hooks/useDebouncedValue.ts`** (new) — generic
  `useDebouncedValue<T>(value, delayMs): T` for feeding text-input
  state into React Query's `enabled` flag without firing a request
  on every keystroke. Used by Topics' `/trackers/match` lookup.
- **`AppShell.tsx` and `Settings.tsx`** refactored to use the new
  hooks, dropping the duplicated query/logout code.

### Added (Phase 5f — shared ResourceCard component)
- **`frontend/src/components/shared/ResourceCard.tsx`** (new) — slot-
  based card chrome for list pages. Props: `title`, `icon?`,
  `badges?`, `actions?`, `children?`, `glow?` (`primary` or
  `accent`), `onClick?`. Preserves the same `framer-motion`
  animation, `group-hover:opacity-100` actions reveal, and Tailwind
  blur/glow background that the three pages used inline.
- **`Clients.tsx`, `Credentials.tsx`, `Notifiers.tsx`** all migrated
  to render their list cards via `<ResourceCard>`. Adopted `QK.*`
  query keys and the `useSystemInfo()` hook from Phase 5e. Per-page
  Test connection / Edit / DeleteConfirm action rows preserved
  unchanged.

### Changed (Phase 5g — Topics page refactor + useArmedConfirm)
- **`frontend/src/lib/hooks/useArmedConfirm.ts`** (new) — extracts
  the idle⇄armed state machine that `DeleteConfirm` and the Topics
  `BulkActionBar` had implemented separately. Returns
  `{ armed, arm, disarm, confirmAndDisarm }` with an auto-disarm
  timer (default 4000 ms).
- **`DeleteConfirm.tsx`** internal `useState`+`useEffect`+`useRef`
  machinery replaced with `useArmedConfirm({ timeoutMs })`. External
  API unchanged. Hardcoded `aria-label="Delete?"` now derives from
  the `label` prop (`Delete topic?`, `Delete client?`, etc) for
  future i18n.
- **`Topics.tsx` `BulkActionBar`** rewritten to use `useArmedConfirm`
  instead of its inline `useState(false)` + `setTimeout` clone.
- **`Topics.tsx` AddTopicCard `/trackers/match` lookup** — the
  hand-rolled `useEffect` + `setTimeout` debounce (with an
  `eslint-disable-next-line react-hooks/exhaustive-deps` smell)
  replaced with `useDebouncedValue(url, 350)` + `useQuery({
  queryKey: QK.trackerMatch(debounced), enabled: debounced.length >= 8 })`.
  React Query owns the cache; the local `useState<TrackerMatch | null>`
  and `useState<string | null>(matchError)` are gone.
- All `["topics"]` literal query keys in Topics.tsx replaced with
  `QK.topics`.

### Added (Phase 5h — Vitest + RTL + first frontend test)
- **`frontend/vitest.config.ts`** (new) — Vitest config with
  `environment: 'jsdom'`, the `@vitejs/plugin-react` plugin, and
  the `@/*` path alias.
- **`frontend/src/test/setup.ts`** (new) — wires
  `@testing-library/jest-dom/vitest` matchers and runs RTL `cleanup()`
  after each test.
- **`frontend/src/components/shared/DeleteConfirm.test.tsx`** (new)
  — 7 tests against the `DeleteConfirm` public API: idle render,
  arming, confirm fires `onConfirm`, cancel returns to idle, default
  4 s auto-disarm via `vi.useFakeTimers({ shouldAdvanceTime: true })`,
  custom `timeoutSeconds`, `isPending` disables the button. Uses
  `userEvent` (not `fireEvent`) for higher-fidelity interactions.
- **`frontend/package.json`** — added `vitest@^2.1.8`,
  `@testing-library/react@^16.1.0`,
  `@testing-library/user-event@^14.5.2`,
  `@testing-library/jest-dom@^6.6.3`, `jsdom@^25.0.1` to
  devDependencies; added `test` and `test:watch` scripts. The
  frontend previously had no test runner at all.

### Fixed (Phase 5i — doc drift + transitional cleanup)
- **`deploy/docker-compose.yml`** dev marker bumped from
  `0.4.0-alpha` (which was both stale post-v1.0.0 AND inconsistent
  with the previous commit's CHANGELOG/ROADMAP that already claimed
  `1.1.0-dev`) to `1.1.0-dev` for backend / frontend / cfsolver.
  Added the new `MARAUDER_SCHEDULER_MAX_EPISODES_PER_TICK` env var
  to the backend service block.
- **Scheduler `isNoPendingError` cleaned up** — the transitional
  `strings.Contains` fallback that Phase 5b left in place during the
  cross-track parallel refactor is now deleted, since LostFilm
  (Phase 5c) wraps the typed sentinel everywhere it returns the
  empty-pending error. The `strings` import is gone from
  `scheduler.go`. Test case renamed from `legacy_substring` to
  `untyped substring no longer matches` (asserting the inverse).
- **`techdebt/2-3-scheduler-no-unit-tests.md`** removed — the new
  `scheduler_test.go` (Phase 5b) closes this debt. The
  `TestRunCheck_NonAtomicFallback` test still exists to cover the
  graceful-degradation path on the `markEpisodeDownloader` optional
  interface, in case a future repo implementation lacks the atomic
  method.
- **`CLAUDE.md`** (new, project-level) — structural snapshot of the
  repo for future Claude sessions per
  `~/.claude/rules/documentation-maintenance.md`. Catalogs the
  backend package layout, the new `extra` package, the new shared
  frontend hooks and queryKeys, the scheduler design (post-Phase 5b),
  the per-episode tracker contract, and the conventional dev
  commands.

### Added (Phase 4f — LostFilm real packed-int v_search flow + per-episode state)
The previous draft of Phase 4f–h posted `c/s/e` form fields to
`/v_search.php` and "picked the latest episode per Check", which was
a plausible-but-wrong reverse-engineering of LostFilm. This entry
replaces that draft with the **actual** flow extracted from
`main.min.js`:

- **`lostfilm.go` rewritten end-to-end** around the real
  `PlayEpisode(a) { window.open("/v_search.php?a=" + a) }` JS shape:
  - **Series page parsing** now reads two redundant attributes per
    episode: `data-code="<show>-<season>-<episode>"` (canonical,
    hyphens not colons) and `data-episode="<show><sss><eee>"` (the
    packed integer used by `PlayEpisode`). Both forms are decoded;
    `data-episode` is the fallback when `data-code` is missing.
  - **`Check` is now stateful**: it parses every episode, applies
    the `start_season`/`start_episode` floor, subtracts the
    `topic.Extra["downloaded_episodes"]` set, and returns the
    pending list in `check.Extra["pending_episodes"]` (packed IDs)
    plus a deterministic hash of the form `eps:N/done:M/pending:K`.
    The hash flips both when new episodes appear AND when the user
    catches up, so the scheduler always re-evaluates.
  - **`Download` is now per-episode**: it pulls the **oldest**
    pending packed ID from `check.Extra`, GETs
    `/v_search.php?a=<packed>` (it is a GET, not a POST), captures
    the 302 `Location` (or meta-refresh body fallback), follows the
    redirect through external hosts (`retre.org` / `tracktor.in` /
    `lf-tracker.io`), parses the destination's per-quality `.torrent`
    buttons, picks the one matching `topic.Extra["quality"]`, and
    GETs the bencode bytes. Failure when the redirect lands on
    `/login` is surfaced explicitly as "session expired".
- **`qualityMatches` helper** locks down a sharp footgun: the naive
  `Contains(label, want)` test would have false-matched `1080p_mp4`
  for a user asking for plain `1080p`. The helper hard-codes the
  three known LostFilm tiers (`SD`, `1080p`, `1080p_mp4`/`mp4`) so
  each maps to a distinct, non-overlapping label substring. New
  `TestQualityMatcher` table-test pins all 11 cases.
- **Per-episode state tracking** lives in
  `topic.Extra["downloaded_episodes"]` (slice of packed IDs). The
  scheduler appends to this list after every successful submit and
  the next `Check` subtracts it from the pending set. JSON-roundtrip
  through the JSONB column produces `[]any` instead of `[]string`,
  so a new `extraStringSlice` helper handles both shapes.
- **`TestRedirectorFlow`** rewritten to drive the new flow end-to-end
  against an `httptest.Server`: 3 episodes parsed, all 3 pending →
  Download fetches the **oldest** first → asserts `?a=791001005`
  hits the server with method=GET → asserts the resulting torrent
  path contains `1080p` but not `1080p_mp4` → marks the first
  episode downloaded → reruns Check → asserts pending shrinks to
  2 → applies start_season=3 filter → asserts pending is empty.
- **`backend/internal/db/repo/topics.go`** gains
  `Topics.UpdateExtra(ctx, id, extra)` so the scheduler can persist
  the growing `downloaded_episodes` list without touching the rest
  of the topic row.

### Added (Phase 4g — scheduler multi-download loop with no-pending sentinel)
- **`scheduler.runCheck` per-episode loop.** The scheduler now drains
  every pending episode in one tick instead of one-per-tick. The
  inner loop calls `tr.Download(ctx, t, check, creds)` repeatedly
  until either:
  - Download returns the `"no pending episodes"` sentinel error
    (matched via `isNoPendingError`) — graceful exit, all submitted
    work counted as success.
  - A real download/submit error occurs mid-loop — record the
    progress made so far AND record the error+backoff so the next
    tick retries.
  - The `maxPerTick = 25` safety guard fires — stops a misbehaving
    plugin from burning unbounded download bandwidth per tick.
- **`Scheduler.markEpisodeDownloaded`** pops the first pending packed
  ID off `check.Extra["pending_episodes"]`, appends it to
  `topic.Extra["downloaded_episodes"]`, and persists via
  `Topics.UpdateExtra`. After persisting, the scheduler re-runs
  `tr.Check` so the next loop iteration sees the shrunken pending
  list (and a fresh hash).
- **Backwards-compatible**: every existing tracker plugin returns
  one payload from `Download` and then errors on the second call
  ("nothing to download"). The loop's `i > 0 + isNoPendingError`
  branch breaks cleanly after one iteration, so single-payload
  plugins keep their old semantics for free.
- **Tech debt logged**: `techdebt/2-3-scheduler-no-unit-tests.md`
  notes that the scheduler still has zero unit-test coverage and
  that the "no pending" contract is currently a stringly-typed
  `errors.Is`-incompatible sentinel.

### Added (Phase 4h — shared DeleteConfirm safety component)
- **`frontend/src/components/shared/DeleteConfirm.tsx`** (new) — a
  one-click trash icon that swaps in place to a `Delete? ✓ ✗` row
  on the first click and only fires `onConfirm` after the second.
  Auto-cancels after 4s of inactivity. No modal, no portal, no
  layout shift — the confirm row replaces the trash icon at the
  same position. Click events are stopped from bubbling so it can
  live inside row-level click handlers. Spinner state via
  `isPending`.
- **Wired into 4 pages** (`Topics.tsx`, `Clients.tsx`,
  `Credentials.tsx`, `Notifiers.tsx`), replacing the previous
  `<Button onClick={() => del.mutate(id)}>` patterns. Removes the
  accidental-deletion footgun without adding a modal dialog —
  consistent with the "no JS confirm() / no blocking modals" rule.

### Fixed (Phase 4i — real version from /system/info on AppShell + Settings)
- **`AppShell.tsx` and `Settings.tsx`** now render the live build
  version from `GET /api/v1/system/info` instead of hardcoded
  `v0.1` / `v0.4.0-alpha` strings. Settings additionally renders
  the build commit and date when present (suppressed if either is
  literally `"unknown"`). 5-minute React Query stale time.
- **`deploy/docker-compose.yml`** dev marker bumped from
  `0.1.0-dev` → `1.1.0-dev` for backend / frontend / cfsolver, so
  local images built off `main` post-1.0.0 no longer wear the
  pre-v0.1 label.

### Maintenance
- **`.gitignore`** now excludes `.claude/` (per-machine Claude Code
  settings). Stops `settings.local.json` from leaking into commits.

### Added (Phase 4e — tracker credentials surface end-to-end)
The `tracker_credentials` table existed in the schema since v0.1
but had no REST handler and no frontend UI — it was unreachable.
This phase wires the entire surface end-to-end so users can finally
add LostFilm / RuTracker / Kinozal accounts.

- **`backend/internal/db/repo/tracker_credentials.go`** (new) —
  Create / GetByID / GetForTracker / ListForUser / Update / Delete
  methods. Mirrors the existing Clients repo pattern with a unique
  `(user_id, tracker_name)` constraint enforced at the DB layer.
- **`backend/internal/api/handlers/credentials.go`** (new) — REST
  handler exposing five endpoints under `/api/v1/credentials`:
  `GET /` (list, no secrets), `POST /` (validates by calling the
  plugin's `Login` before saving), `PUT /{id}` (rotate username and
  optionally password), `DELETE /{id}`, `POST /{id}/test` (decrypts
  the secret and re-runs `Login` + `Verify`).
- **`Credentials` handler struct** wired into `router.go` Deps and
  constructed in `cmd/server/main.go` with the existing master key
  + audit logger. Every create / update / delete is audit-logged.
- **Scheduler now passes credentials into `Check`/`Download`.** The
  scheduler at `backend/internal/scheduler/scheduler.go` gains a
  `creds *repo.TrackerCredentials` field. Before each topic check,
  if the tracker implements `WithCredentials` and the user has a
  stored credential, the scheduler decrypts the secret, calls
  `Login`, and passes the in-memory credential into both `Check`
  and `Download`. Login failures are recorded as `auth_error` in
  the metric and as a backoff-retry on the topic.
- **`frontend/src/pages/Credentials.tsx`** (new) — `/accounts` page.
  Lists existing accounts grouped by tracker (display name, username,
  test/edit/delete buttons). Add form filters out trackers that
  already have a credential to honour the unique constraint.
  Validates by attempting Login on submit; if Login fails the
  credential is not stored.
- **New nav entry** "Accounts" in `AppShell.tsx` and corresponding
  i18n keys in `en.ts` / `ru.ts`.
- **Plugin contract clarified**: `WithCredentials.Login` receives
  a `*TrackerCredential` whose `SecretEnc` field carries the
  **plaintext** password in-memory after decryption. The persisted
  blob is the AES-256-GCM ciphertext.

### Added (Phase 4a–d — tracker capability discovery + quality / episode in AddTopic)
- **`WithEpisodeFilter` capability interface** in
  `backend/internal/plugins/registry/registry.go`. Tracker plugins
  that implement `SupportsEpisodeFilter() bool` promise to honour
  `topic.Extra["start_season"]` / `topic.Extra["start_episode"]`
  in their `Check`/`Download` methods.
- **`GET /api/v1/trackers/match?url=<encoded>`** — new endpoint in
  `backend/internal/api/handlers/trackers.go`. Looks up the tracker
  plugin that claims a URL via `registry.FindTrackerForURL`, then
  type-asserts every optional capability and returns the snapshot:
  `tracker_name`, `display_name`, `qualities`, `default_quality`,
  `supports_episode_filter`, `requires_credentials`,
  `uses_cloudflare`. 404 if no plugin matches. Used by the
  AddTopic form.
- **`POST /api/v1/topics`** now accepts three optional fields:
  `quality`, `start_season`, `start_episode`. They are validated
  against the plugin's `WithQuality.Qualities()` list (where
  applicable) and overlaid onto the Extra map the plugin's
  `Parse()` returned, then persisted in the existing `topics.extra`
  JSONB column. No DB schema change.
- **AddTopic form is now capability-driven**
  (`frontend/src/pages/Topics.tsx`). After the user pastes a URL the
  form debounces 350 ms then calls `/trackers/match`. If the
  response includes `qualities`, a quality `<select>` appears
  (defaulting to `default_quality`). If `supports_episode_filter`
  is true, two number inputs ("Start season", "Start episode") are
  rendered. If `requires_credentials` is true, a yellow notice
  invites the user to add a tracker account. The detected tracker
  display name is shown inline as a green confirmation.

### Added (Phase 3 — edit torrent clients + per-plugin URL guidance)
- **`GET /api/v1/clients/{id}`** in
  `backend/internal/api/handlers/clients.go` — returns the client row
  with the **decrypted** config blob, scoped to the calling user.
  Audit-logged on every read. Used by the frontend Edit Client form
  so the user can see (and rotate) what they previously saved.
- **`PUT /api/v1/clients/{id}`** — overwrites the mutable fields
  (`display_name`, `is_default`, `config`) on an existing client.
  Calls `plugin.Test()` before persistence, so a bad config never
  overwrites a good one. Plugin name (`client_name`) cannot be
  swapped via PUT — delete and re-add to switch from Transmission to
  qBittorrent. Audit-logged.
- **`Clients.Update(ctx, id, userID, displayName, isDefault, configEnc, configNonce)`**
  in `backend/internal/db/repo/clients.go`.
- **Frontend Edit button** on every client card in
  `frontend/src/pages/Clients.tsx`. Opens a new `EditClientCard`
  component that fetches the decrypted config via the new GET, hydrates
  every field (URL, username, password), and PUTs the result on save.
- **Inline help text** under every URL field — `Field` type gains an
  optional `helpText`. Transmission's URL field now reads
  *"Use the full RPC URL ending in /transmission/rpc. Default
  Transmission Web UI port is 9091; some packages (e.g.
  transmission-daemon) use 8083 or 9091. Example:
  http://192.168.1.10:8083/transmission/rpc"*. Same treatment for
  qBittorrent, Deluge, µTorrent, and the download-folder plugin.
- **`docs/clients.md`** — new per-client setup guide. One section per
  supported client showing the exact URL format, default port,
  required fields, and the most common gotchas. The Add Client form
  now links to this doc inline.
- **`api.put<T>(path, body)`** added to `frontend/src/lib/api.ts` —
  the wrapper previously only had `get / post / patch / del`.

### Added (Phase 2 — real Settings page + change-password endpoint)
- **`frontend/src/pages/Settings.tsx`** replaces the v0.4 placeholder
  with a real Settings page. Three sections, single column:
  - **Appearance** — segmented controls for theme (light/dark),
    language (English/Русский), and table density
    (comfortable/compact). All three are persisted in
    `marauder-prefs` localStorage via the existing `usePrefs` Zustand
    store. Server-side persistence is deferred.
  - **Account** — username + email read-only, plus a three-field
    change-password form (current / new / confirm) wired to the new
    backend endpoint. Sign-out button revokes the refresh token and
    clears the auth store.
  - **About** — version (`v0.4.0-alpha`), license, links to
    marauder.cc, GitHub, CHANGELOG, ROADMAP.
- **`POST /api/v1/auth/me/password`** in
  `backend/internal/api/handlers/auth.go` — change-password handler
  for local accounts. Verifies the current password with Argon2id,
  enforces an 8-char minimum on the new password, hashes with
  Argon2id, persists via the new
  `Users.UpdatePasswordHash(ctx, id, hash)` repo method, audit-logs
  every attempt (success and failure). OIDC-only accounts are
  rejected with 400 because they have no local password to change.
- The route registration in `frontend/src/App.tsx` now points
  `/settings` at `<SettingsPage>` instead of the generic placeholder.
- New i18n keys under `settings.*` in both `en.ts` and `ru.ts`.

### Changed (Phase 1 — visual & interaction polish across app + site)
- **Brand palette switched from violet/cyan to blue/amber/slate.** Only
  CSS tokens were touched; every component reads
  `hsl(var(--primary))` so no JSX changes were needed.
  - `frontend/src/index.css`: `--primary` 265→217 (Tailwind blue),
    `--accent` 192→38 (Tailwind amber), `--ring` mirrors primary,
    body radial gradients + glass-card shadow rebalanced.
  - `site/src/styles/global.css`: same tokens swapped to keep the
    marketing site brand-consistent with the app.
- **Dark/light mode toggle now actually works.** Previously
  `frontend/index.html` hardcoded `class="dark"` on `<html>` and the
  header showed a static Moon icon labelled "dark" with no handler.
  - Added `theme: "light" | "dark"` + `setTheme` to the existing
    `usePrefs` Zustand store at `frontend/src/lib/prefs.ts`. The
    setter toggles `.dark` on `document.documentElement` and
    `onRehydrateStorage` re-applies the persisted theme on store
    rehydrate.
  - Removed the hardcoded `class="dark"` from `frontend/index.html`
    and added an inline boot script that reads
    `localStorage["marauder-prefs"]` synchronously and applies the
    `.dark` class before React mounts — no FOUC flash.
  - `AppShell.tsx` header now renders a real Sun/Moon toggle button
    next to the locale switcher.
- **Language switcher dropdown rewritten** at
  `frontend/src/components/layout/LocaleSwitcher.tsx`. The bare native
  `<select>` (whose `<option>` styling is browser-controlled and
  ignores Tailwind) is replaced with a small custom popover: trigger
  button + click-outside handler + Escape-to-close + glass-card panel
  + Check icon on the active locale. ~85 LOC, no new dependency.
- **Sitewide alpha disclaimer banner on marauder.cc.** Inserted a
  warning-tinted banner immediately after `<Header />` in
  `site/src/layouts/Page.astro` so every page shows it. New
  `.alpha-banner` rule in `site/src/styles/global.css`. Banner text:
  *"Alpha release. Marauder is in early alpha. Most plugins are
  structurally complete but have not been validated against live
  services yet — expect rough edges. See plugin status →"*
- **Version label dropped from `1.0.0` to `0.4.0-alpha`** in
  `site/src/data/seo.ts` (the home hero pill picks this up
  automatically). Hero pill recoloured from green-pulse to
  warning-pulse to match the alpha framing. README badges updated
  from `violet.svg` to `blue.svg`. PRD §9.1 design language paragraph
  rewritten to describe the new palette.

### Changed (marauder.cc visual & content polish)
- **Replaced emoji icons with inline lucide SVG icons** via a new
  `site/src/components/Icon.astro` component. Six feature-card icons
  on the home page (radio-tower, globe, send, shield-check, activity,
  blocks), the install warning callout (triangle-alert), and inline
  arrow-right / github icons all render as zero-JS inline `<svg>` —
  no `astro-icon` or `@iconify-json/lucide` dependency added.
- **Dialled back the violet color usage** across the site. The
  brand violet remains on the primary CTA buttons and the Marauder
  logo gradient, but is no longer used for section header labels,
  hover borders, link underlines, step number circles, or
  background radial glows. Section labels now use
  `text-muted-foreground`, hover borders use `foreground/30`, and
  link underlines use `foreground/40`. The body background is a
  single subtle violet ellipse instead of two stacked violet/cyan
  glows.
- **Removed all `monitorrent` mentions from the marketing site and
  internal documentation** except for one credits line in the
  README. Deleted `site/src/pages/vs/monitorrent.astro` and
  `docs/migrating-from-monitorrent.md`. Reworded copy in
  `docs/VISION.md`, `docs/COMPETITORS.md`, `docs/PRD.md`,
  `docs/ROADMAP.md`, and `CONTRIBUTING.md` to describe the
  forum-tracker monitoring niche on its own terms. Cleaned up the
  same comments in `backend/internal/plugins/trackers/lostfilm/lostfilm.go`
  and `backend/internal/plugins/registry/registry.go`. The single
  remaining mention is in `README.md` under "License & credits".

### Added (marauder.cc marketing site)
- **New `site/` directory** containing the Astro 5 + Tailwind 4 +
  Shiki marketing site for `https://marauder.cc`. Designed for
  **100% Lighthouse SEO** with zero React/JS hydration:
  - 8 routes: home (`/`), `/install`, `/features`, `/trackers`,
    `/integrations`, `/docs`, `/vs/sonarr`, `/legal`, plus a friendly 404
  - Per-page **unique title, meta description, canonical URL**
  - **Open Graph + Twitter Card** on every page (8 OG tags + 4
    Twitter Card tags) generated centrally by `BaseHead.astro`
  - **JSON-LD structured data** on every page via `JsonLd.astro` with
    XSS-safe `</script>` escape:
    - sitewide: `Organization` + `WebSite`
    - home: `SoftwareApplication` (with version/license/category) +
      `FAQPage` (8 Q&A pairs)
    - `/install`: `HowTo` with 5 numbered steps (triggers Google's
      "How to" rich result)
    - inner pages: `BreadcrumbList`
  - **Sitemap** auto-generated at `/sitemap-index.xml` via
    `@astrojs/sitemap`, excluding the 404 page
  - **`robots.txt`** allowing all crawlers and pointing to the sitemap
  - **`CNAME` file** with `marauder.cc` for GitHub Pages custom domain
  - **Favicon SVG** + Apple touch icon SVG matching the app's
    violet/cyan brand
  - **OG image** at `/og/default.svg` (1200×630) with brand text
  - One long-form **comparison page** for SEO long-tail:
    `/vs/sonarr` (Sonarr-Radarr-Prowlarr feature matrix +
    explanation of why the *arr stack can't see forum trackers)
  - **Performance budget:** 0 JS frameworks shipped (Astro outputs
    pure HTML by default), only 2.25 KB of Astro's prefetch helper.
    Total HTML max 40 KB per page, single CSS bundle 35 KB
  - **Visual identity** matching the app: dark-first slate base,
    deep-violet primary, electric-cyan accent, glass cards, Inter
    + JetBrains Mono fonts, generous spacing
- **`.github/workflows/site.yml`** — Pages deploy workflow:
  - Triggers on push to main when `site/**` or the workflow itself
    changes, plus `workflow_dispatch`
  - Runs `npm ci && npm run build` in `site/` with the Node 22 cache
  - Asserts `dist/index.html`, `dist/sitemap-index.xml`,
    `dist/robots.txt`, `dist/CNAME`, the `<title>` tag, and the
    JSON-LD block are all present before deploying
  - Uploads the `dist/` directory as a Pages artifact and deploys
    via `actions/deploy-pages@v4`
  - `concurrency: pages` ensures only one deploy in flight at a time
  - Validated with `actionlint` (clean)
- **`docs/site-deploy.md`** — full guide for the one-time setup
  (Pages source toggle + DNS records at the registrar, with the
  exact 4 A records and CNAME GitHub Pages requires) plus the
  ongoing edit workflow, troubleshooting matrix, and Lighthouse
  validation steps.

### Added (CI / GitHub Actions)
- **Five GitHub Actions workflows** under `.github/workflows/`:
  - **`ci.yml`** — fast-feedback PR pipeline (under 3 min budget):
    `go vet`, race-detector tests, `golangci-lint`, `govulncheck`,
    cfsolver build/vet, frontend `tsc --noEmit` and `npm run build`,
    bundle-size summary. Cancels in-flight runs on the same ref.
  - **`docker.yml`** — builds backend, frontend, and cfsolver images
    on every push to main and on every tag. Trivy scan with HIGH/
    CRITICAL fail-on, SARIF uploaded to the GitHub Code Scanning view.
    Does NOT push images.
  - **`e2e.yml`** — heavyweight nightly + on-tag end-to-end test that
    brings up the full compose stack (db + backend + frontend +
    gateway + qBittorrent), then runs the magnet → qBittorrent
    walkthrough from `docs/test-e2e-magnet.md` end-to-end. Includes
    backend log capture on failure and a clean teardown step.
  - **`release.yml`** — tag-pushed release pipeline. Multi-arch
    (amd64 + arm64) build via QEMU + buildx, push to `ghcr.io/
    artyomsv/marauder-{backend,frontend,cfsolver}` with semver tags,
    cosign keyless signing via OIDC, CycloneDX SBOM per image, GitHub
    Release with the auto-extracted CHANGELOG section. Pre-release
    detection from `-rc`/`-alpha`/`-beta` tag suffixes.
  - **`codeql.yml`** — GitHub CodeQL SAST for Go and TypeScript with
    the `security-extended` query pack. Runs on PR + push + weekly.
- **`.github/dependabot.yml`** — automated dependency updates across
  Go modules (backend + cfsolver), npm (frontend), GitHub Actions,
  and Docker base images. Weekly Monday cadence, minor/patch updates
  grouped per ecosystem to reduce PR noise. React 19 / Vite 8 /
  Tailwind 4 majors are pinned per the v1.0 tech-stack lock.
- **PR + Issue templates**:
  - `.github/PULL_REQUEST_TEMPLATE.md` — checklist mirroring CONTRIBUTING.md
  - `.github/ISSUE_TEMPLATE/bug.yml` — structured bug report
  - `.github/ISSUE_TEMPLATE/feature.yml` — structured feature request
  - `.github/ISSUE_TEMPLATE/tracker_breakage.yml` — special-case
    template for forum-tracker plugin breakage with HTML excerpt
    upload, scrubbing checkboxes, and a tracker dropdown
- **`backend/.golangci.yml`** — golangci-lint v2 config covering 12
  linters (errcheck, govet, ineffassign, staticcheck, unused,
  bodyclose, rowserrcheck, sqlclosecheck, errorlint, gosec, misspell,
  unconvert) plus gofmt + goimports formatters. Includes principled
  exclusions for test files, init-based plugin registration,
  `defer .Body.Close()` and `defer tx.Rollback()` patterns, and
  SHA-1 used as a content hash (G401/G505) which is the same hash
  BitTorrent uses internally.
- **`docs/ci.md`** — full CI/CD documentation: per-workflow
  description, when each runs, what to do when it fails, how to
  cut a release, how to validate locally with the same Docker
  commands the workflows use.

### Fixed (lint pass over the existing codebase)
- `internal/crypto/crypto_test.go`: replace tautological
  `HashToken("x") != HashToken("x")` comparison with two assigned
  variables so staticcheck SA4000 stops (correctly) flagging it.
- `internal/plugins/trackers/kinozal/kinozal_test.go`: replace
  `if HasPrefix { TrimPrefix }` with the unconditional
  `TrimPrefix` (S1017).
- `internal/plugins/clients/transmission/transmission_test.go`:
  remove the unused `mu sync.Mutex` field on `fakeServer`.
- `internal/crypto/crypto.go`: bound-check `len(want)` before the
  uint32 conversion in `VerifyPassword`, with a `#nosec G115`
  annotation explaining the bound is enforced.
- `internal/plugins/clients/downloadfolder/downloadfolder.go`: file
  permissions tightened from `0o640` to `0o600` per gosec G306, with
  a comment explaining the trade-off for shared-group setups.
- `internal/plugins/e2etest/qbitfake.go`: bound the test server's
  form-parsing body size with `http.MaxBytesReader` to satisfy gosec
  G120 even on a fake server.
- `gofmt -w` applied across the backend.

### Verified
- `golangci-lint run --timeout=5m`: **0 issues**.
- `go build ./...` and `go vet ./...`: clean.
- `go test ./...`: 29 packages, 0 failures.
- `actionlint` over all 5 workflow files: clean.

### Added (Torznab + Newznab support)
- **Torznab and Newznab indexer plugins** — opens Marauder up to
  several hundred indexers without writing scrapers. Sonarr, Radarr,
  Prowlarr, Jackett, and NZBHydra2 collectively cover 500+ indexers
  via these two protocols, and Marauder now speaks both.
  - `torznab` — for any Torznab indexer (Jackett, Prowlarr,
    NZBHydra2 in torrent mode, or a direct Torznab feed). Uses the
    explicit `torznab+https://...` URL prefix so CanParse never
    collides with forum-tracker plugins. The hash is the newest
    item's `infohash` (or `guid` fallback). New releases at the top
    of the feed trigger a Marauder "update" the same way a forum-
    thread re-upload does. Enclosure magnet URIs route directly to
    the user's torrent client.
  - `newznab` — for any Usenet indexer (NZBGeek, NZBPlanet,
    DOGnzb, NZBHydra2). Uses `newznab+https://...` prefix. Marauder
    downloads the `.nzb` and hands the bytes to a `downloadfolder`
    client pointed at a SABnzbd / NZBGet watch directory — the
    Usenet handoff is unchanged from the *arr stack workflow.
  - Shared `torznabcommon` parser package handles the common
    RSS+attr XML shape (both protocols share it). 4 parser unit
    tests cover the Torznab feed, the Newznab feed, empty input,
    and malformed XML.
- **Per-plugin tests** for both new plugins:
  - `torznab`: 7 tests (CanParse, Parse, Check happy path with
    infohash, Check fallback to GUID when no infohash, Check on
    empty feed, Check on HTTP 500, safeFilename helper) plus an
    E2E test that runs the full pipeline against a fake indexer
    and submits to a fake qBittorrent.
  - `newznab`: 4 tests (CanParse, Parse, Parse rejects bad scheme)
    plus an E2E test that runs the full pipeline through a fake
    NZB indexer that serves both the RSS feed and the .nzb bytes.
- **Bundled tracker count: 16** (was 14).
- **`docs/torznab-newznab.md`** — full integration guide explaining
  the model fit, the URL prefix scheme, step-by-step Prowlarr and
  NZBGeek walkthroughs, category numbers, and the validation
  procedure.

### Added (previous push — full tracker E2E coverage)
- **Two new tracker plugins** completing the original monitorrent
  catalog:
  - `freetorrents` — phpBB-derived Free-Torrents.org. Login form,
    `viewtopic.php` scrape, magnet + dl.php fallback. Alpha (needs
    live-account validation).
  - `hdclub` — HD-Club.org TBDev/Gazelle-style private tracker.
    `details.php` scrape, `download.php` torrent fetch. Alpha.
  - **Bundled tracker count: 14** (was 12 in v1.0.0).
- **`internal/plugins/e2etest` package** — shared E2E test harness:
  - `QBitFake` — httptest-backed stand-in for the qBittorrent WebUI v2
    API that captures every torrent submission for assertions
  - `RunFullPipeline(t, Case)` — generic runner that drives a tracker
    plugin through CanParse → Parse → Login → Verify → Check →
    Download → submit-to-fake-qbit → assertions
  - `HostRewriteTransport` — `http.RoundTripper` that rewrites a
    production hostname to a local httptest.Server host. Lets the
    plugin's regex URL patterns and CanParse keep matching against
    canonical hostnames while HTTP traffic transparently routes to
    the test server. **Production code is unmodified between unit
    tests and E2E.**
- **End-to-end tests for all 14 trackers** (one `<name>_e2e_test.go`
  per package, in-package so it can construct the plugin with private
  fields). Every test exercises the complete pipeline including the
  fake-qBit submission step:
  - `genericmagnet`, `generictorrentfile`
  - `rutracker`, `kinozal`, `nnmclub`
  - `lostfilm`, `anilibria`, `anidub`
  - `rutor`, `toloka`, `unionpeer`, `tapochek`
  - `freetorrents`, `hdclub`
- **`lostfilm` Download** is now wired to extract a magnet URI from
  the series page if one is present, instead of returning a stub
  error. The redirector flow for paid users is still pending live
  validation, but the magnet path is real and exercised in E2E.

### Changed
- `freetorrents` and `hdclub` are wired into `cmd/server/main.go`
  via blank imports.

### Verified
- `go build ./...` and `go vet ./...` clean.
- `go test ./...`: **26 test packages, all green**, including
  14 fresh tracker E2E tests.

## [1.0.0] — 2026-04-07

The initial production release. The full feature set landed across the
v0.1 → v0.4 development branches and is collected here.

### Architecture

- **Backend:** Go 1.23, `chi` HTTP router, `pgx` v5 connection pool,
  `goose`-managed embedded migrations, `zerolog` structured JSON logging,
  RFC 7807 problem-details error responses, security-headers middleware,
  request-id middleware, recovery middleware that turns panics into
  500s with trace IDs.
- **Frontend:** React 19.2 + Vite 8 + Tailwind CSS 4.2 + shadcn/ui 4.1.2,
  TanStack Query for server state, zustand for local UI state,
  framer-motion for entry animations, lucide-react for icons. Dark-first
  design language with deep-violet primary, electric-cyan accent, glass
  cards, and radial gradients.
- **Database:** PostgreSQL 18 (currently 18.3 alpine; rolls forward
  automatically when 18.4 publishes).
- **Deployment:** Docker + docker-compose, four-service production stack
  (postgres + backend + frontend + nginx gateway), `cfsolver` profile
  for the optional Cloudflare-bypass sidecar, `sso` profile for the
  optional Keycloak realm, `dev` overlay for end-to-end testing with
  real qBittorrent and Transmission containers.

### Auth

- **Local accounts:** Argon2id password hashing
  (`time=3, memory=64 MiB, parallelism=4`), ES256-signed JWT access
  tokens, opaque refresh tokens stored as SHA-256 hashes server-side,
  refresh-token rotation with reuse detection that revokes the entire
  token family on misuse.
- **OIDC:** auth-code flow via `coreos/go-oidc/v3`. Provisions new
  users on first sign-in. Pre-built `docker-compose.sso.yml` overlay
  brings up Keycloak 26.0 with a `marauder` realm and an
  `alice/marauder` test user. Documented in `docs/oidc.md`.
- **Master key:** AES-256-GCM at-rest encryption for tracker
  credentials, client configs, notifier configs, and JWT signing
  keys, all keyed by `MARAUDER_MASTER_KEY` (32-byte base64).
- **Audit log:** async logger (256-buffered channel + background
  drainer) that records login success/failure/logout to a
  Postgres-backed audit_log table. Admin-only `GET /api/v1/system/audit`
  + frontend page exposes recent entries.

### Plugin architecture

A plugin is one Go file plus its tests. `init()` self-registers with
the global `registry` package on process start. Three kinds of plugin:

| Kind | Interface | Optional capabilities |
|---|---|---|
| Tracker | `Tracker` | `WithCredentials`, `WithQuality`, `WithCloudflare` |
| Client  | `Client`  | — |
| Notifier | `Notifier` | — |

See [`docs/plugin-development.md`](docs/plugin-development.md) for the
full guide.

**Total bundled in v1.0:** 11 trackers, 5 clients, 4 notifiers.

#### Trackers (11)

| Plugin | Site | Status |
|---|---|---|
| `genericmagnet` | any magnet URI | ✅ E2E validated |
| `generictorrentfile` | any HTTP(S) `.torrent` URL | ✅ unit-tested |
| `rutracker` | RuTracker.org | 🟡 alpha (fixture-tested, needs live validation) |
| `kinozal` | Kinozal.tv | 🟡 alpha |
| `nnmclub` | NNM-Club.to (with `WithCloudflare`) | 🟡 alpha |
| `lostfilm` | LostFilm.tv (with `WithQuality`) | 🟡 alpha |
| `anilibria` | Anilibria.tv (uses public v3 API) | 🟡 alpha |
| `anidub` | tr.anidub.com (with `WithQuality`) | 🟡 alpha |
| `rutor` | Rutor.org | 🟡 alpha |
| `toloka` | Toloka.to | 🟡 alpha |
| `unionpeer` | Unionpeer.org | 🟡 alpha |
| `tapochek` | Tapochek.net | 🟡 alpha |

> **Alpha** means the plugin is structurally complete with fixture-based
> unit tests and follows the same patterns as the validated plugins, but
> has not been validated against a live site by the maintainer because
> doing so requires a real account on each site. The next release moves
> any plugin that a community member validates to "stable".

#### Clients (5)

| Plugin | Status |
|---|---|
| `downloadfolder` | ✅ unit-tested |
| `qbittorrent` (WebUI v2) | ✅ E2E validated against real qBittorrent docker container |
| `transmission` (RPC) | ✅ unit-tested with mocked-server |
| `deluge` (Web JSON-RPC) | ✅ unit-tested with mocked-server |
| `utorrent` (token-based WebUI) | 🟡 unit-tested with mocked-server, no live µTorrent docker image to validate against |

#### Notifiers (4)

| Plugin | Status |
|---|---|
| `telegram` (Bot API) | ✅ unit-tested via custom RoundTripper |
| `email` (SMTP, PLAIN auth) | ✅ unit-tested with injected sender |
| `webhook` (POST JSON) | ✅ unit-tested with httptest |
| `pushover` (form POST) | ✅ unit-tested with httptest |

### Cloudflare bypass

A separate `cfsolver/` Go service uses `chromedp` + Debian-slim
chromium to drive a target URL through any Cloudflare interstitial
and return the resulting cookies + user-agent. Runs as its own Docker
image and is gated behind the `cfsolver` compose profile so it doesn't
start unless the user opts in. Tracker plugins that opt into the
`WithCloudflare` capability automatically route through it via the
`internal/cfsolver` client package.

### Scheduler

- Single dispatch goroutine on a configurable tick (default 60s)
- Bounded worker pool (default 8) draining a buffered job channel
- Per-topic check pipeline: load → call tracker `Check` → compare hash
  → if changed, call `Download` → decrypt client config with master
  key → call client `Add`
- Exponential backoff on errors, capped at 6 hours
- Falls back to the user's default client if a topic has no explicit
  `client_id`
- In-memory ring buffer of the last 50 run summaries, exposed via
  `GET /api/v1/system/status` for the live System page
- Records detailed Prometheus metrics for every check, update, and
  client submit

### Observability

- **`/health`** — always 200 if the process is up
- **`/ready`** — 200 only when the database is reachable
- **`/metrics`** — Prometheus exposition, gated by a static bearer
  token (`MARAUDER_METRICS_TOKEN`). Includes:
  - `marauder_http_requests_total{method,route,status}`
  - `marauder_http_request_duration_seconds{method,route}`
  - `marauder_scheduler_runs_total{result}`
  - `marauder_scheduler_topic_checks_total{tracker,result}`
  - `marauder_scheduler_topic_check_duration_seconds{tracker}`
  - `marauder_tracker_updates_total{tracker}`
  - `marauder_client_submit_total{client,result}`
  - default `go_*` and `process_*` collectors
- **System status page** in the frontend showing the scheduler state,
  last-run summary, run history, and a Go runtime snapshot, all
  auto-refreshing every 5 seconds

### Frontend pages

- **Login** — animated card with local form + "Sign in with Keycloak"
  button (if OIDC is configured)
- **Dashboard** — four live status tiles + recent activity feed
- **Topics** — full CRUD with checkboxes, bulk pause/resume/delete,
  comfortable/compact density toggle, inline add card with auto-detect
  preview
- **Clients** — full CRUD with per-plugin field hints, Test-connection
  button per row, default-client toggle
- **Notifiers** — full CRUD with per-plugin field hints, Send-test
  button per row
- **System** (any user) — live scheduler + runtime status, run history
- **Audit log** (admin only) — append-only event table with action,
  actor, target, IP, user-agent, result
- **OIDC callback** — picks up tokens from the URL fragment and lands
  the user on the dashboard

### i18n

Tiny zustand-backed module with English and Russian dictionaries plus
a `useT()` hook. Locale is persisted in `localStorage` and switchable
from a header dropdown.

### Testing

- **18 unit-test packages** covering crypto, auth, plugin registry,
  every bundled tracker (where fixtures are available), every bundled
  client, and every bundled notifier
- **End-to-end magnet → qBittorrent walkthrough** documented and
  validated in [`docs/test-e2e-magnet.md`](docs/test-e2e-magnet.md)
- `go build ./... && go vet ./...` clean
- `npm run build` produces ~470 KB / ~146 KB gzipped frontend bundle

### Deployment

- Multi-stage Dockerfiles for backend and frontend, both running as
  non-root users with healthchecks
- `deploy/docker-compose.yml` — production stack
- `deploy/docker-compose.dev.yml` — overlay that exposes ports and
  starts real qBittorrent + Transmission containers
- `deploy/docker-compose.sso.yml` — overlay that adds Keycloak with a
  pre-imported realm
- All host ports are non-standard to avoid colliding with other
  services on the developer machine: gateway 6688, backend 8679,
  frontend dev 8680, Vite HMR 5174, Postgres dev 55432, Keycloak 8643

### Documentation

- `README.md` — top-level project overview
- `docs/VISION.md` — what we're building and why
- `docs/COMPETITORS.md` — how Marauder relates to Sonarr/Radarr/Prowlarr/
  Jackett/FlexGet/monitorrent
- `docs/PRD.md` — full product requirements document
- `docs/ROADMAP.md` — phased plan with v1.0 status
- `docs/plugin-development.md` — guide to writing tracker / client /
  notifier plugins
- `docs/oidc.md` — Keycloak OIDC walkthrough
- `docs/test-e2e-magnet.md` — reproducible end-to-end smoke test
- `docs/migrating-from-monitorrent.md` — migration guide
- `CONTRIBUTING.md` — local dev, test running, PR checklist
- `CHANGELOG.md` — this file

[Unreleased]: https://github.com/artyomsv/marauder/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/artyomsv/marauder/releases/tag/v1.0.0
