# Sonarr integration

Marauder can **automatically take over monitoring** of updateable forum-tracker
topics that Sonarr grabs. This closes the one gap in the *arr workflow for
forum trackers like RuTracker, Kinozal, and NNM-Club: a "release" there is an
**updateable forum topic** whose `.torrent`/infohash changes over time as new
episodes are added, and Sonarr — built around the Torznab "one release =
one immutable file" model — can grab the initial release but can't keep
watching that topic for future updates.

With the integration enabled, the ownership model is clean:

- **Seerr / Sonarr** stay the entry point and do the initial grab.
- **Marauder** automatically takes over monitoring of the grabbed forum topic
  and pushes future torrent updates to the **same** download client and
  category Sonarr imports from — so Sonarr keeps importing completed files with
  no category/path drift.

It is configured at **Integrations → Sonarr** in the Marauder UI (admin only).

## How it works

1. A background poller reads Sonarr's grab history
   (`GET /api/v3/history/since?eventType=grabbed`) every poll interval.
2. For each grab, it reads the tracker **topic URL** from `data.nzbInfoUrl`
   (the info/details page — *not* `guid`, which for some trackers is a download
   link).
3. If the URL matches an installed Marauder tracker plugin (and is in the
   allowed-trackers list, if you set one), Marauder auto-creates a monitored
   **topic** owned by the admin, using the configured default client / category
   / download directory. The grabbed release title and torrent infohash are
   retained as tracker metadata so plugins with multiple torrent variants can
   keep monitoring the same quality/codec Sonarr selected. A later grab for the
   same Sonarr-created topic refreshes this variant metadata even when
   **Update existing topics** is disabled; that setting controls only
   client/category/path realignment. Manually-created topics are never pinned
   to a Sonarr grab as a side effect.
4. From then on Marauder's scheduler monitors that topic for hash changes and
   delivers updated torrents — exactly like a manually-added topic. Auto-created
   topics carry a **Sonarr** badge in the Topics list.

### The linked series

Marauder also stores **which Sonarr series** each of these topics is for. The
badge then reads `Sonarr: <series>`.

- The link comes from Sonarr's own grab record, never from the tracker title.
  A changed title or a new torrent does not change it.
- If Sonarr later grabs the same topic for **another** series, Marauder keeps
  the first link and logs a warning. A topic grabbed for two series at once gets
  no link.
- Topics created before this feature are linked when Sonarr's history still has
  their grab and it names exactly one series on one instance.
- Once a day Marauder looks the series up by its TVDB id. A series that you
  deleted and added again is found under its new id.
- Deleting the Sonarr instance in Marauder removes its links. The topics stay.

**Choose the series yourself.** The edit card of a topic, and the form for a new
one, let you pick a series from your Sonarr instances. Use it for a topic you
added by hand, or to correct a wrong link.

- You see only the instances you own: the ones you created, and for the first
  admin also those without an owner.
- **Remove the link** is final for Marauder: no later grab links the topic
  again. You can still choose a series yourself.
- A linked topic does not get Sonarr's category by itself. Sonarr imports only
  from the category it watches, so set the same one on the topic.

The metric `marauder_sonarr_links_total{outcome}` counts these decisions.

### Names Sonarr can read

Sonarr knows the first torrent of a topic from its own grab. Every tracker
update is a new torrent, and Sonarr must recognise that one by its **name in
the download client**. A localized name fails with "Series title mismatch;
automatic import is not possible".

It is off by default:

- **New topics:** turn on **New topics: give torrents names Sonarr can read** in
  the Sonarr instance. It applies to topics this instance creates from then on
  and never changes a topic that already exists.
- **An existing topic:** turn it on in the topic's edit card. The topic needs a
  linked series. The card shows a **preview**: the topic title, the name
  Sonarr would see, the series, the episodes, the numbering mode and what is not
  clear. It is built from the topic's title and the files of the last download.
  A download also uses the tracker's current title and the torrent's own name, so
  the real name can differ.

Marauder then names each torrent when it adds it, for example:

| | |
|---|---|
| Tracker title | `Шоу / Show / Сезон: 4 / Серии: 1-3 из 6 [2024, WEB-DL 1080p] MVO (Studio)` |
| Name in the client | `Show S04E01-E03 Russian WEB-DL 1080p MVO Studio` |

- The series title comes from Sonarr. The season's release year is left out.
- The episodes come from the torrent's **file names** (`S04E01`, `4x01`, or
  `E01` in a season folder), so the range grows by itself. A magnet link has no
  file list and gets the season only.
- **The rest of the tracker title keeps its words**, in their order. Voice
  studios, release groups and warnings such as `1080p-LQ` stay, also when
  Marauder does not know them, so your custom formats in Sonarr can find them.
- Only this is taken out or respelled: the series' names, people, countries,
  genres, years and episode counts; spellings that Sonarr reads wrongly
  (`WEB-DLRip` becomes `WEBRip`, `8-bit` becomes `8bit`).
- Subtitle languages are left out (`Sub (Rus)` and `Rus Sub` become `Subs`),
  because Sonarr would take them for audio. A voice-over marker (`MVO`, `Dub`
  and so on) without a language counts as Russian. A studio alone does not.
- What the tracker title does not say comes from the torrent's own name and the
  file names.
- With **Download only new files**, the name covers the new episodes.
- Only the displayed name changes. File names, folders, the infohash and
  seeding stay as they are.

Before it uses a name, Marauder asks Sonarr how it reads it. The torrent keeps
its own name, and the notification says why, when:

- Sonarr matches the name to another series or to none, or does not answer;
- the seasons and episodes are not clear, for example files named `01.mkv`;
- the release names more than one quality;
- the series uses daily or anime numbering (not supported yet);
- the client cannot name a torrent. qBittorrent and Deluge can. Transmission,
  µTorrent and the download folder cannot.

Marauder also asks Sonarr which of your **custom formats** match the tracker's
title and which match the new name. The preview shows them. When one got lost,
the preview and the notification name it.

Good to know:

- When a download has **several video files**, Sonarr scores the imported files
  by their own file names, not by the download's name (measured on 4.0.20). Audio
  language and quality still come from the name, but a studio counts for an
  imported file only if its file name has it. With one video file, the name counts.
- Sonarr reads a name **once**. A torrent that is already blocked stays blocked.
  Import that one by hand, or see [Help with blocked
  imports](#help-with-blocked-imports).
- When the torrent skips an episode (E01 and E03), the name still says
  `E01-E03`, because Sonarr cannot read a gap. Sonarr imports the files that
  exist and may keep a warning. The notification tells you.
- A torrent with several seasons (`S01-S03`) is imported, but Sonarr may keep
  its queue entry with a warning, because it expects every episode.
- A good name is not an import. Sonarr still applies its own quality, language
  and upgrade rules.

The metric `marauder_scheduler_sonarr_title_total{client,result}` counts the
outcomes.

### Did Sonarr import it?

A good name is not an import. For a topic with a linked series, Marauder asks
Sonarr about each finished download and shows the answer under the topic:

| Shown | Meaning |
|---|---|
| Waiting for Sonarr to import it | The download is complete, Sonarr has not decided yet. |
| Sonarr imported S05E01, S05E02 to Show | Sonarr has the files in its library. It may still keep a warning, which is shown too. |
| Sonarr did not import it: reason | Sonarr stopped, with Sonarr's own reason. |

- Two new notifications, **imported by Sonarr** and **not imported by Sonarr**.
  A notifier with a chosen list of events does not get them by itself: turn them
  on in the notifier. Each result is sent once, also after a restart.
- An import that you fix by hand in Sonarr is then reported as imported.
- "Sonarr does not see this download" after an hour usually means that the topic
  has another category than the one Sonarr watches.
- Marauder asks every minute in the first hour after the download, then every ten
  minutes, for seven days. Without the help below it only reads. When Sonarr does not answer, nothing is
  reported and Marauder asks again.
- Only downloads that finish after the update are watched, and only with
  `MARAUDER_PROGRESS_WATCHER_ENABLED` on (the default) and a client that reports
  its progress.
- Links in Sonarr's messages are removed, because they can hold a passkey.

The metric `marauder_sonarr_imports_total{result}` counts the results.

### Help with blocked imports

Sonarr reads the name of a download once. A torrent that it could not match then
stays blocked, whatever its name is later. Turn on **Help with blocked imports**
in the Sonarr instance, and Marauder does what you would do in Sonarr's manual
import: it says which episode each file is and asks Sonarr to import them. It is
off by default and works for every linked topic of that instance.

It stays careful:

- The episodes must be clear from the file names, with the same rules as for a
  readable name. Files like `04. Серия.mkv` stay blocked. Nothing is guessed, and
  two files for one episode stop the help. Sample files do not count.
- Marauder first asks Sonarr about the assigned files. A file that Sonarr still
  rejects, for example because it is not an upgrade or was imported already, is
  not imported.
- A file whose episode is in the library with the same size is left out.
- The quality and language come from the release title, as Sonarr reads them. A
  release that names no quality stays blocked.
- Sonarr's copy and hardlink settings apply, the torrent keeps seeding, and
  Marauder deletes nothing.
- At most three attempts. If the import still fails, the notification says what
  Sonarr reported and why the help did not work.

**A download that was blocked earlier:** open the topic's edit card and press
**Ask Sonarr about the last download**. This starts a new watch, with the help
when it is on.

The metric `marauder_sonarr_import_help_total{result}` counts the attempts.

### When a series leaves Sonarr

When you remove a series from Sonarr, its topic in Marauder keeps running. Turn
on **Clean up topics when their series leaves Sonarr** on the instance
(`cleanup_missing`, off by default) and Marauder cleans up after you:

1. About once an hour it compares the series in Sonarr with the series your
   topics are linked to. A missing one starts the **grace period**
   (`cleanup_grace_days`, 1 to 90 days, 7 by default). You get a message, and the
   Sonarr badge of the topic shows the date.
2. After the grace period it asks Sonarr for that series once more. If the
   series is still gone, it **deletes** the topic, or **pauses** it
   (`cleanup_action`), and tells you. The message of a deleted topic has its
   tracker link, so you can add it again.

This applies to **every topic linked to a series of the instance**, also to
those you linked by hand. Topics without a link are never touched.

**To keep a topic**, do one of these before the date: add the series to Sonarr
again, link the topic to another series, or remove the link. A paused topic that
you resume keeps running. It is not paused again for the same absence. If the
series comes back later, resume the paused topic yourself.

**Torrents and files stay.** Only the topic and its history in Marauder go. A
download that is still running finishes in the client.

Marauder changes nothing when it is not sure:

- Sonarr does not answer, or answers with an error.
- Sonarr answers with an **empty library**.
- **5 or more** linked series are missing at once, and that is more than half of
  them.

The last two look like a new or another Sonarr behind the same address. You get
one message. If you removed these series yourself, delete their topics or remove
their links by hand.

The grace period starts again when you turn the cleanup or the instance off and
on, or change its URL or API key. A new number of days or another action applies
at once, also to topics that already wait.

The messages go to notifiers with the box **series removed from Sonarr**.
Notifiers that already reported errors get it with the update. The metrics are
`marauder_sonarr_cleanup_sweeps_total{result}` and
`marauder_sonarr_cleanup_links_total{outcome}`.

### Safety of the poll

The poll is deliberately conservative:

- **Go-forward on first enable** — enabling the integration stamps the cursor
  to "now" and imports **nothing** historical, so you don't get a topic per
  past grab. New grabs flow from that point on.
- **Idempotent** — deduped by topic URL (a season-pack grab that fans out into
  N episode-history rows still creates exactly one topic), with a
  unique-constraint backstop.
- **Fail-open** — if Sonarr is unreachable the poll logs a warning and retries
  next tick; the cursor never advances past unprocessed grabs.

## Multiple instances

Marauder supports **any number of Sonarr instances** — e.g. one Sonarr for
regular TV and a separate one for anime, each with its own download client,
category, save path, allowed-tracker set, and **independent history cursor**.
Each instance polls on its own interval and is enabled/disabled independently.

In the Marauder UI, open **Integrations → Sonarr** (admin only). You'll see a
card per configured instance with its status (**Active**, **Paused**, or
**Draft**), and an **Add instance** button. Each card lets you enable/disable,
test, edit, or delete that instance.

A new instance defaults to **disabled** ("Draft") so you can fill it in and
**Test connection** before it starts polling — flip **Enable** when ready.

## Configuration

Each instance has these fields:

| Field | What it does |
|---|---|
| **Name** | A label to tell instances apart (e.g. `TV`, `Anime`). |
| **Enable integration** | Turns this instance's poller on. |
| **Sonarr URL** | This Sonarr's base URL, reachable from the Marauder backend (e.g. `http://sonarr:8989` on the same Docker network). |
| **API key** | Sonarr → Settings → General → API Key. Stored encrypted at rest; never returned by the API (the UI shows only whether one is set). Leave blank when editing other fields to keep the stored key. |
| **Test connection** | Verifies the URL + key against Sonarr's `system/status`. |
| **Poll interval** | How often to check this Sonarr's grab history (minimum 60s). |
| **Allowed trackers** | Optional allow-list of tracker plugins to auto-import. Leave all unchecked to allow every supported tracker. |
| **Default client / category / download dir** | Applied to every topic this instance auto-creates. Point these at the **same** qBittorrent + category this Sonarr imports from (e.g. `tv-sonarr`) so Sonarr keeps importing Marauder's future downloads. |
| **Replace previous version by default** | `default_replace_on_update`: **Use global default** (`null`), **On**, or **Off** for newly created topics. |
| **Delete the old files by default** | `default_replace_delete_data`: independently inherits the global default (`null`) or overrides it with **On** / **Off**. Disabled in the form when the effective replace setting is known to be off; stays selectable if the global default cannot be read. Both values are shown on the instance card. |
| **Clean up topics when their series leaves Sonarr** | `cleanup_missing`: see [When a series leaves Sonarr](#when-a-series-leaves-sonarr). Off by default. |
| **Grace period (days)** | `cleanup_grace_days`: how long a series must be gone, 1 to 90. Default 7. |
| **After the grace period** | `cleanup_action`: `delete` (default) or `pause` the topic. |

The two replace defaults apply only at topic creation: each instance override
wins over **Settings → Topic defaults**, with built-in replace **off** / delete
data **on** if settings cannot be read. Existing topics retain their policy,
even with **Realign existing topics to these defaults** enabled; that option
only realigns the client, category, and directory. Enabling or disabling an
instance preserves its overrides.

For growing season packs that reuse the same folder, set replace **On** and
delete files **Off**, so the new torrent can reuse the downloaded episodes.
See [Replace previous version on update](replace-on-update.md#defaults-for-new-topics).

Each instance lives as its own row in the database (encrypted API key) and is
editable at runtime — no restart, no env vars. Changes take effect on the next
poll tick. **Go-forward on first enable** applies per instance: enabling an
instance stamps *its* cursor to "now" and imports nothing historical.

## Trying it out

The dev overlay bundles a ready-to-use *arr stack
(`deploy/docker-compose.dev.yml` starts Prowlarr + Sonarr + FlareSolverr), and
`deploy/docker-compose.arr.yml` attaches the same stack to an **already-running**
Marauder so you can add it without rebuilding. See
[deploy/docker-compose.arr.yml](../deploy/docker-compose.arr.yml) for the
attach-to-existing flow.

## Notes

- **Sonarr must actually grab.** The integration reacts to Sonarr's *grabbed*
  history — it doesn't search or grab on its own. In the normal Seerr → Sonarr
  flow, "search on add" produces the grab automatically.
- **Russian-only / anime releases sometimes fail Sonarr's auto-grab** with
  "Unable to parse release" (the title doesn't map to Sonarr's episode model).
  Those releases still exist on the tracker — use Sonarr's **Interactive
  Search** and grab one manually (Sonarr will ask to override the rejection).
  Marauder picks up the resulting grab the same way.
- **Credentials.** Auto-created topics for trackers that need a login (e.g.
  Kinozal, RuTracker) won't be able to download until you add that tracker
  account under **Accounts**; the topic is still created and the scheduler
  surfaces the missing-credential state. RuTracker can fall back to the
  public topic magnet without an account, but that magnet carries no announce
  URL, so add the account to get the real `.torrent`.
- **Owner.** Auto-created topics are owned by the admin who saved the instance
  (falling back to the first admin), since the poller runs headless.
