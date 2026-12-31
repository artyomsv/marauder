const en: Record<string, string> = {
  // App-wide
  "app.name": "marauder",
  "app.tagline": "self-hosted torrent automation",

  // Auth
  "login.welcome": "Welcome back",
  "login.subtitle": "Sign in to your instance to manage your torrent topics.",
  "login.username": "Username",
  "login.password": "Password",
  "login.signIn": "Sign in",
  "login.or": "or",
  "login.signInOIDC": "Sign in with Keycloak",
  "login.legal":
    "By signing in you agree that you are solely responsible for the content you monitor. Marauder does not host any content.",
  "login.signOut": "Sign out",

  // Nav
  "nav.dashboard": "Dashboard",
  "nav.topics": "Topics",
  "nav.clients": "Clients",
  "nav.accounts": "Accounts",
  "nav.notifiers": "Notifiers",
  "nav.system": "System",
  "nav.audit": "Audit log",
  "nav.integrations": "Integrations",
  "nav.settings": "Settings",
  "nav.menu": "Menu",
  "nav.openMenu": "Open menu",
  "nav.closeMenu": "Close menu",

  // Dashboard
  "dashboard.section": "overview",
  "dashboard.title": "Good to see you again.",
  "dashboard.subtitle":
    "Here's what Marauder has been watching while you were away.",
  "dashboard.tile.active": "Active topics",
  "dashboard.tile.updates24h": "Updates in 24h",
  "dashboard.tile.errored": "Errored",
  "dashboard.tile.totalTracked": "Total tracked",
  "dashboard.recentActivity": "Recent activity",
  "dashboard.recentActivity.subtitle": "Last 10 topics updated",
  "dashboard.empty.title": "No topics yet",
  "dashboard.empty.body":
    "Head over to the Topics page and paste a tracker URL or magnet link to start watching.",

  // Topics
  "topics.section": "watchlist",
  "topics.title": "Topics",
  "topics.subtitle": "Every URL Marauder is actively monitoring for you.",
  "topics.add": "Add topic",
  "topics.empty.title": "No topics yet",
  "topics.empty.body": "Paste a tracker URL, magnet link, or .torrent URL to start watching.",
  "topics.empty.cta": "Add your first topic",
  "topics.add.title": "Add a new topic",
  "topics.add.url": "URL or magnet link",
  "topics.search.tab": "Search trackers",
  "topics.search.byUrl": "By URL",
  "topics.search.placeholder": "Search releases across your trackers…",
  "topics.search.button": "Search",
  "topics.search.failed": "Search failed. Try again.",
  "topics.search.noResults": "No results",
  "topics.search.needsAccount": "needs a tracker account — add one under Accounts",
  "topics.search.loginFailed": "tracker login failed — check your account under Accounts",
  "topics.search.solverMissing":
    "no Cloudflare solver is configured — this tracker needs one; your account is fine",
  "topics.search.solverDown":
    "the Cloudflare solver isn't responding — the tracker and your account are fine",
  "topics.search.trackerFailed": "search failed on this tracker",
  "topics.search.coverage": "Searches:",
  "topics.add.urlPlaceholder":
    "magnet:?xt=urn:btih:... or https://tracker.example.com/.../file.torrent",
  "topics.add.displayName": "Display name (optional)",
  "topics.add.displayNamePlaceholder": "Leave blank to auto-detect",
  "topics.add.cancel": "Cancel",
  "topics.add.submit": "Add topic",
  "topics.col.checked": "checked",
  "topics.col.updated": "updated",
  // Friendly check-error messages keyed by backend last_error_code.
  "topics.error.timeout":
    "Tracker didn't respond in time — it may be temporarily down. Retrying automatically.",
  "topics.error.unreachable":
    "Couldn't reach the tracker — it may be offline or blocking requests. Retrying automatically.",
  "topics.error.auth":
    "Login failed or the session expired — check this tracker's credentials.",
  // `cloudflare` now means the solver answered and the tracker blocked us
  // anyway, so it names the usual cause (split egress) rather than telling the
  // user a browser is needed — that phrasing was read as a promise Marauder
  // would open one (issue #158) and is now `solverMissing`'s job to explain.
  "topics.error.cloudflare":
    "Blocked by Cloudflare before reaching the tracker — your credentials are fine. The solver's clearance was rejected; it must reach the internet from the same public IP as Marauder.",
  "topics.error.solverMissing":
    "No Cloudflare solver is configured, and this tracker can't be reached without one. Run a FlareSolverr container and point MARAUDER_FLARESOLVERR_URL at it.",
  "topics.error.solver":
    "The Cloudflare solver isn't available or didn't answer in time — the tracker itself is probably reachable. Checks will keep retrying.",
  "topics.error.parse":
    "Couldn't read the tracker's page — its layout may have changed.",
  "topics.error.pluginMissing":
    "This tracker isn't supported by the current Marauder version.",
  "topics.error.client":
    "Couldn't reach your torrent client — check it's running and reachable from Marauder. The tracker is fine.",
  "topics.error.internal":
    "Marauder couldn't save or load this topic's data — the tracker is fine. Retrying automatically.",

  // Clients
  "clients.section": "delivery",
  "clients.title": "Clients",
  "clients.subtitle":
    "Where Marauder hands torrents off when a topic updates.",
  "clients.add": "Add client",
  "clients.empty.title": "No clients yet",
  "clients.empty.body":
    "Add a torrent client (qBittorrent, Transmission, Deluge, or a download folder) so Marauder has somewhere to send updates.",
  "clients.empty.cta": "Add your first client",
  "clients.testConnection": "Test connection",
  "clients.add.title": "Add a torrent client",
  "clients.add.plugin": "Plugin",
  "clients.add.displayName": "Display name",
  "clients.add.displayNamePlaceholder": "e.g. Living room qBit",
  "clients.add.useDefault": "Use as default client for new topics",
  "clients.add.cancel": "Cancel",
  "clients.add.submit": "Test & save",
  "clients.badge.default": "default",

  // Credentials — interactive captcha login
  "credentials.captchaTitle": "Enter the code from the image",
  "credentials.captchaPlaceholder": "Code from the image",
  "credentials.captchaImageAlt": "Captcha challenge image",
  "credentials.captchaRefresh": "Refresh code",
  "credentials.captchaIncorrect": "Incorrect code, please try again",
  "credentials.captchaSubmit": "Verify & save",
  "credentials.captchaCancel": "Cancel",
  "credentials.sessionExpired": "Session expired",
  "credentials.reauthenticate": "Re-authenticate",
  "credentials.unverified":
    "Saved, but the sign-in could not be verified — this tracker plugin cannot confirm the session.",
  "credentials.unverifiedShort": "Unverified sign-in",
  "credentials.testPending": "Testing sign-in",
  "credentials.testVerified": "Sign-in verified",
  "credentials.testFailed": "Sign-in failed",

  // Settings
  "integrations.kicker": "connections",
  "integrations.title": "Integrations",
  "integrations.blurb": "Connect Marauder to external services like Sonarr.",
  "settings.kicker": "preferences",
  "settings.title": "Settings",
  "settings.blurb": "Personalise Marauder's appearance, manage your account, and read about this build.",
  "settings.appearance.title": "Appearance",
  "settings.appearance.blurb": "Theme, language, and table density are stored locally in this browser.",
  "settings.appearance.theme": "Theme",
  "settings.appearance.themeLight": "Light",
  "settings.appearance.themeDark": "Dark",
  "settings.appearance.language": "Language",
  "settings.appearance.density": "Table density",
  "settings.appearance.densityComfortable": "Comfortable",
  "settings.appearance.densityCompact": "Compact",
  "settings.account.title": "Account",
  "settings.account.blurb": "Local Marauder account credentials. OIDC users sign in via the identity provider.",
  "settings.account.username": "Username",
  "settings.account.email": "Email",
  "settings.account.changePassword": "Change password",
  "settings.account.currentPassword": "Current password",
  "settings.account.newPassword": "New password",
  "settings.account.confirmPassword": "Confirm new password",
  "settings.account.savePassword": "Update password",
  "settings.account.saving": "Saving...",
  "settings.account.passwordChanged": "Password updated.",
  "settings.account.passwordMismatch": "New password and confirmation do not match.",
  "settings.account.passwordTooShort": "New password must be at least 8 characters.",
  "settings.account.signOut": "Sign out",
  "settings.about.title": "About",
  "settings.about.blurb": "Build metadata and project links.",
  "settings.about.version": "Version",
  "settings.about.license": "License",
  "settings.about.links": "Links",
  "settings.sonarr.title": "Sonarr integration",
  "settings.sonarr.blurb":
    "Let Marauder automatically take over monitoring of updateable forum-tracker topics that Sonarr grabs (RuTracker, Kinozal, …). Add one instance per Sonarr — e.g. one for TV, one for anime. Admin only.",
  "settings.sonarr.name": "Name",
  "settings.sonarr.namePlaceholder": "e.g. TV, Anime",
  "settings.sonarr.enabled": "Enable integration",
  "settings.sonarr.url": "Sonarr URL",
  "settings.sonarr.apiKey": "API key",
  "settings.sonarr.apiKeySet": "A key is stored — leave blank to keep it.",
  "settings.sonarr.pollInterval": "Poll interval (seconds)",
  "settings.sonarr.allowedTrackers": "Allowed trackers",
  "settings.sonarr.allowedTrackersHint":
    "Leave all unchecked to allow every supported tracker.",
  "settings.sonarr.defaultClient": "Default download client",
  "settings.sonarr.defaultClientNone": "None (use account default)",
  "settings.sonarr.defaultCategory": "Default category",
  "settings.sonarr.categoryHintSuggestions":
    "Pick an existing client category, or choose Custom to enter your own.",
  "settings.sonarr.categoryHintFree": "Nested under the client's base download folder.",
  "settings.sonarr.defaultDownloadDir": "Default download directory",
  "settings.sonarr.updateExisting": "Realign existing topics to these defaults",
  "settings.sonarr.normalizeTitle": "New topics: give torrents names Sonarr can read",
  "settings.sonarr.normalizeTitleHint":
    "Applies to topics this Sonarr creates from now on. Only the torrent's name in the client changes; files keep their names. For an existing topic, turn it on in its edit card.",
  "settings.sonarr.importHelp": "Help with blocked imports",
  "settings.sonarr.importHelpHint":
    "When this Sonarr blocks a download of a linked topic, Marauder tells it which episode each file is and asks it to import them. Only for files with clear episodes, and only when Sonarr has no objection.",
  "settings.sonarr.cleanup": "Clean up topics when their series leaves Sonarr",
  "settings.sonarr.cleanupHint":
    "Applies to every topic linked to a series of this instance. Marauder waits for the grace period, then deletes or pauses the topic. Torrents and files stay.",
  "settings.sonarr.cleanupDays": "Grace period (days)",
  "settings.sonarr.cleanupAction": "After the grace period",
  "settings.sonarr.cleanupActionDelete": "Delete the topic",
  "settings.sonarr.cleanupActionPause": "Pause the topic",
  "settings.sonarr.lastSeen": "Last poll",
  "settings.sonarr.test": "Test connection",
  "settings.sonarr.testing": "Testing…",
  "settings.sonarr.testOk": "Connected to Sonarr",
  "settings.sonarr.testFailed": "Connection failed",
  "settings.sonarr.toggleFailed": "Could not change the instance state",
  "settings.sonarr.deleteFailed": "Could not delete the instance",
  "settings.sonarr.save": "Save",
  "settings.sonarr.saving": "Saving…",
  "settings.sonarr.saved": "Settings saved.",
  "settings.sonarr.cancel": "Cancel",
  "settings.sonarr.instances.add": "Add instance",
  "settings.sonarr.instances.addTitle": "New Sonarr instance",
  "settings.sonarr.instances.empty": "No Sonarr instances yet. Add one to start auto-monitoring its grabs.",
  "settings.sonarr.status.active": "Active",
  "settings.sonarr.status.paused": "Paused",
  "settings.sonarr.status.draft": "Draft",
  "settings.sonarr.actions.edit": "Edit instance",
  "settings.sonarr.actions.delete": "Delete instance",
  "settings.sonarr.actions.enable": "Enable",
  "settings.sonarr.actions.disable": "Disable",
  // Topic defaults (instance-wide, admin only): what a new topic starts with
  // when its creator sends no explicit choice.
  "common.on": "On",
  "common.off": "Off",
  "settings.sonarr.defaultReplaceOnUpdate": "Replace previous version by default",
  "settings.sonarr.defaultReplaceDeleteData": "Delete the old files by default",
  "settings.sonarr.useGlobalDefault": "Use global default",
  "settings.sonarr.useGlobalDefaultCurrent": "Use global default (currently: {value})",
  "settings.topicDefaults.replaceHelp": "New topics replace the previous torrent when an update arrives. Each topic can override this.",
  "settings.topicDefaults.deleteDataHelp": "For Sonarr season packs that reuse the same folder, turn this off to keep the files for the new torrent.",
  "settings.topicDefaults.intervalHelp": "How often new topics are checked. Each topic can override this.",
  "settings.topicDefaults.title": "Topic defaults",
  "settings.topicDefaults.blurb":
    "What new topics are created with. Existing topics keep their own setting.",
  "settings.topicDefaults.help":
    "New topics follow the tracker's title by default. Each topic's own toggle can still override this.",
  "settings.topicDefaults.saveFailed": "Save failed",
  "settings.topicDefaults.loadFailed":
    "The saved default could not be read, so it cannot be shown or changed here yet.",
  "settings.topicDefaults.retry": "Try again",
  "settings.domains.title": "Tracker domains",
  "settings.domains.blurb":
    "Override which domain each tracker plugin uses, and register extra mirrors it can fall back to.",
  "settings.domains.instanceWideNote": "Applies instance-wide and is admin only.",
  "settings.domains.defaultSuffix": "(default)",
  "settings.domains.addLabel": "Add mirror",
  "settings.domains.addPlaceholder": "mirror.example.com",
  "settings.domains.addButton": "Add",
  "settings.domains.invalidHostname": "Invalid hostname",
  "settings.domains.duplicateHostname": "That domain is already in the list",
  "settings.domains.test": "Test",
  "settings.domains.testOk": "Reachable",
  "settings.domains.testFail": "Unreachable",
  "settings.domains.saveFailed": "Save failed",
  "settings.domains.remove": "Remove {domain}",
  "settings.domains.summary": "{overridden} of {total} overridden",
  "settings.domains.activeLabel": "Active domain",
  "settings.domains.mirrorsLabel": "Mirrors",
  "settings.domains.usingDefault": "Default domain",
  "settings.domains.overridden": "Overridden",
  "settings.domains.singleDomainHint": "Only one known domain — add a mirror to switch.",

  // Topic live check status (fed by SSE check.* events)
  "topics.check.checking": "Checking…",
  "topics.check.error": "Check error",
  "topics.check.next": "Next check {time}",

  // Topic delivery status
  "topics.delivery.delivered": "Delivered",
  "topics.delivery.downloading": "Downloading",
  "topics.delivery.finished": "Finished",
  "topics.delivery.count": "{n} delivered",
  "topics.delivery.season": "Season {n}",
  "topics.delivery.episode": "E{n}",
  "topics.delivery.episodeRange": "{first}–{last}",
  "topics.delivery.episodeList": "{list}, {next}",
  "topics.delivery.reissued": "{n} versions · tracker re-issued this torrent · newest {date}",
  "topics.delivery.deliveredOn": "delivered {date}",
  "topics.delivery.copy": "Copy label",
  "topics.delivery.copied": "Copied",

  // Bulk action bar (shown once one or more topics are selected)
  "topics.bulk.selected": "{count} selected",
  "topics.bulk.pause": "Pause",
  "topics.bulk.resume": "Resume",
  "topics.bulk.reset": "Reset",
  "topics.bulk.recheck": "Check now",
  "topics.bulk.delete": "Delete",
  "topics.bulk.confirmDelete": "Delete {count}?",
  "topics.bulk.yes": "Yes",
  "topics.bulk.no": "No",
  "topics.bulk.clear": "Clear",

  // Row action: force an immediate check outside the topic's own schedule
  "topics.recheck": "Check now",
  "topics.actions.menu": "Topic actions",
  "topics.actions.edit": "Edit",
  "topics.actions.reset": "Reset",
  "topics.actions.delete": "Delete",
  "topics.actions.confirmDelete": "Confirm delete",
  "topics.actions.diagnostics": "Report page HTML",

  // Export the tracker page a check reads, for bug reports (issue #186).
  "topics.diagnostics.title": "Report page HTML",
  "topics.diagnostics.explain":
    "Fetches this tracker page again, right now, the way a check reads it, and keeps only the parts Marauder's parser reads. Trackers can serve different markup to different accounts, so your copy may be the only way to reproduce a parsing bug.",
  "topics.diagnostics.fetch": "Fetch page",
  "topics.diagnostics.fetching": "Fetching…",
  "topics.diagnostics.anonymous": "fetched without an account",
  "topics.diagnostics.includes": "The file contains only these parts of the page:",
  "topics.diagnostics.notFound": "not on this page",
  "topics.diagnostics.warning":
    "The rest of the page was left out. Inside these parts, session ids, keys and your tracker username were replaced with this marker. Please skim the file before you post it — we cannot know every secret a tracker puts on a page:",
  "topics.diagnostics.download": "Download .html",
  "topics.diagnostics.copy": "Copy",
  "topics.diagnostics.copied": "Copied",
  "topics.diagnostics.close": "Close",

  // Reset topic (discard deliveries/progress/error state, re-check from scratch)
  "topics.reset.title": "Reset {name}",
  "topics.reset.titleBulk": "Reset {count} topics",
  "topics.reset.body":
    "Discards delivery records, downloaded-episode progress and error state, then checks again immediately so the current release counts as new. Topics that download will fetch it again. Notify-only topics re-detect it silently unless you enabled announcing the release that is already there. Settings and event history are kept. A paused topic stays paused.",
  "topics.reset.deleteData": "Also delete the downloaded files from the client",
  "topics.reset.confirm": "Reset",
  "topics.reset.cancel": "Cancel",
  "topics.reset.pending": "Resetting…",
  "topics.reset.done": "Removed {count} torrent(s). Queued for a fresh check.",
  "topics.reset.warnings": "Some torrents could not be removed:",
  "topics.reset.close": "Close",

  // Notify-only watch mode (issue #184) — monitored and announced, never
  // delivered to a torrent client.
  "topics.notifyOnly.badge": "Notify only",
  "topics.notifyOnly.label": "Notify only — do not download",
  "topics.notifyOnly.help":
    "Keep checking this topic and send a notification when a new release appears, without sending anything to a torrent client. No download client is required.",
  "topics.notifyOnly.announceCurrent":
    "Also tell me about the release that is there now",
  "topics.notifyOnly.silentWarning":
    "This topic has no notifier that is subscribed to new releases, so it will be checked silently and you will never hear about it. Pick a notifier below that receives new releases, or mark one as default on the Notifiers page.",
  "topics.notifyOnly.toggleBackNotice":
    "Releases seen while this topic was notify-only will not be downloaded — only the next change will. Use Reset on the topic if you want the current release fetched now.",

  // Follow the tracker's title: the scheduler keeps the topic's display name
  // in sync with the title the tracker reports on each check.
  "topics.followTitle.label": "Follow the tracker's title",
  "topics.followTitle.help":
    "When the tracker renames the topic, update this name too. Turned off automatically if you type a name yourself. Quality depends on the tracker — some report a page title instead of the release name.",
  "topics.followTitle.lockedHint":
    "Turned off while the name is edited: save the new name first, then enable it again.",

  // Per-topic check interval (issue #204)
  "topics.interval.label": "Check interval",
  "topics.interval.help":
    "How often Marauder looks for a new release. A series that updates once a week does not need a check every few minutes.",
  "topics.interval.badgeTitle": "Checked every {interval}",
  "topics.interval.seconds": "{n} s",
  "topics.interval.minutes": "{n} min",
  "topics.interval.hours": "{n} h",
  "topics.interval.days": "{n} days",

  // Replace-on-update policy (issue #101)
  "topics.replaceOnUpdate.label": "Replace previous version on update",
  "topics.replaceOnUpdate.help":
    "When a new release is detected, remove the previously downloaded torrent from the client instead of keeping every version. Best for single releases (movies, repacked seasons) — not per-episode shows.",
  "topics.replaceOnUpdate.deleteData": "Also delete the old files from disk",
  "topics.updatePolicy.addPaused": "Add updates paused",
  "topics.updatePolicy.addPausedHelp":
    "When the torrent is updated, add the new version to the client paused so you can pick the files yourself. The first download starts as normal.",
  "topics.updatePolicy.onlyNewFiles": "Download only new files",
  "topics.updatePolicy.onlyNewFilesHelp":
    "When the torrent is updated, skip the files the previous version already had (same name and size) and download only the added ones. If Marauder cannot tell which files are new, it adds the torrent paused.",
  "topics.updatePolicy.deleteDataLocked":
    "Deleting old files is off: with “Download only new files” the old files would be lost.",
  "topics.updatePolicy.unsupported":
    "{client} cannot pause or select files. These settings need qBittorrent, Transmission or Deluge.",
  "topics.updatePolicy.deleteDataLockedFolder":
    "Deleting old files is off: with a folder name both versions share the folder, so the new files would be deleted too.",

  // Folder name in the client (issue #225)
  "topics.sonarr.linked": "Linked to the Sonarr series {series}",
  "topics.sonarr.cleanupPendingDelete":
    "{series} is no longer in Sonarr. This topic will be deleted after {date}.",
  "topics.sonarr.cleanupPendingPause":
    "{series} is no longer in Sonarr. This topic will be paused after {date}.",
  "topics.sonarr.cleanupPaused":
    "Marauder paused this topic because {series} is no longer in Sonarr. Resume it to keep it running.",
  "topics.sonarr.cleanupKeep":
    "To prevent this, add the series to Sonarr again, link another series or remove the link.",
  "topics.sonarrTitle.label": "Give torrents a name Sonarr can read ({series})",
  "topics.sonarrTitle.help": "Saved at once. It applies to the next download.",
  "topics.sonarrTitle.unsupported": "{client} cannot name torrents. Use qBittorrent or Deluge.",
  "topics.sonarrTitle.failed": "Could not save this setting.",
  "topics.import.pending": "Waiting for Sonarr to import it",
  "topics.import.imported": "Sonarr imported {detail}",
  "topics.import.blocked": "Sonarr did not import {label}: {detail}",
  "topics.sonarrSeries.label": "Sonarr series",
  "topics.sonarrSeries.none": "Not linked",
  "topics.sonarrSeries.loadFailed": "Could not read your Sonarr series.",
  "topics.sonarrSeries.retry": "Try again",
  "topics.sonarrSeries.filter": "Find a series",
  "topics.sonarrSeries.choose": "Choose a series",
  "topics.sonarrSeries.change": "Change",
  "topics.sonarrSeries.remove": "Remove the link",
  "topics.sonarrSeries.save": "Save the series",
  "topics.sonarrSeries.cancel": "Keep as it was",
  "topics.sonarrSeries.failed": "Could not save the Sonarr series.",
  "topics.sonarrSeries.unreachable": "{instance} did not answer, so its series are missing here.",
  "topics.sonarrSeries.categoryHint": "Sonarr imports only from the category it watches, so set the same category for this topic.",
  "topics.sonarrRecheck.button": "Ask Sonarr about the last download",
  "topics.sonarrRecheck.started": "Marauder asks Sonarr in the next minute. The answer is shown under the topic.",
  "topics.sonarrRecheck.nothing": "There is no finished download to ask about, or Sonarr has it already.",
  "topics.sonarrRecheck.failed": "Could not ask Sonarr. Try again.",
  "topics.sonarrPreview.heading": "Name preview",
  "topics.sonarrPreview.loading": "Asking Sonarr about the name…",
  "topics.sonarrPreview.failed": "No preview: Sonarr did not answer, or it does not have this series.",
  "topics.sonarrPreview.basis": "Made from the topic's title and the files of the last download. A download also uses the tracker's current title and the torrent's own name, so the real name can differ.",
  "topics.sonarrPreview.topic": "Topic title",
  "topics.sonarrPreview.title": "Name for Sonarr",
  "topics.sonarrPreview.unchanged": "The torrent keeps its own name",
  "topics.sonarrPreview.series": "Series",
  "topics.sonarrPreview.episodes": "Episodes",
  "topics.sonarrPreview.unclear": "Not clear",
  "topics.sonarrPreview.formats": "Custom formats",
  "topics.sonarrPreview.noFormats": "None",
  "topics.sonarrPreview.lostFormats": "Sonarr matches these custom formats to the topic title, but not to the new name:",
  "topics.sonarrPreview.mode": "Numbering",
  "topics.sonarrPreview.mode.standard": "Standard",
  "topics.sonarrPreview.mode.daily": "Daily",
  "topics.sonarrPreview.mode.anime": "Anime",
  "topics.sonarrPreview.gaps": "Some episodes in this range are not in the torrent. Sonarr may keep a warning after the import.",
  "topics.sonarrPreview.noFiles": "The files are not known yet, so this comes from the title only. The real name is made from the files at the next download.",
  "topics.sonarrPreview.result.unsupported_numbering": "Daily and anime numbering are not supported yet.",
  "topics.sonarrPreview.result.no_episodes": "The seasons and episodes are not clear.",
  "topics.sonarrPreview.result.mixed_quality": "The release names more than one quality.",
  "topics.sonarrPreview.result.mismatch": "Sonarr does not match the new name to this series.",
  "topics.sonarrPreview.result.error": "Sonarr could not check the name.",
  "topics.folderName.label": "Folder name in the client",
  "topics.folderName.mode.default": "Tracker's name",
  "topics.folderName.mode.keep": "Keep the name from my client",
  "topics.folderName.mode.custom": "Custom name",
  "topics.folderName.help.default": "The torrent's folder gets the name the tracker gives it.",
  "topics.folderName.help.keep":
    "Each update gets the folder name the previous version has in your client, so a folder you renamed there stays renamed.",
  "topics.folderName.help.custom": "The torrent's folder gets this name on every download and update.",
  "topics.folderName.customLabel": "Custom folder name",
  "topics.folderName.limits":
    "Updates go into the same folder and reuse the files already there. Magnet links and single-file torrents keep the tracker's name.",
  "topics.folderName.unsupported":
    "{client} cannot rename folders. This setting needs qBittorrent, Transmission or Deluge.",

  // Notifier event subscriptions (which events a notifier fires on)
  "notifiers.events.prefix": "Notifies on",
  "notifiers.notify_on": "Notify on",

  // Canonical event labels (notifier picker + topic timeline)
  "events.topic_added": "topic added",
  "events.check_started": "check started",
  "events.check_completed": "check completed",
  "events.release_found": "new release",
  "events.download_submitted": "sent to client",
  "events.download_progress": "download progress",
  "events.download_completed": "download finished",
  "events.import_completed": "imported by Sonarr",
  "events.import_blocked": "not imported by Sonarr",
  "events.check_failed": "error",
  "events.session_expired": "session expired",
  "events.sonarr_cleanup": "series removed from Sonarr",
  "events.series_missing": "series no longer in Sonarr",
  "events.series_returned": "series is back in Sonarr",
  "events.topic_paused": "paused: series left Sonarr",
  "events.cleanup_held": "Sonarr cleanup on hold",
  "events.topic_reset": "topic reset",

  // Topic history timeline
  "topics.history.empty": "No history yet",
  "topics.history.show": "History",
  "topics.history.hide": "Hide history",
  "topics.history.repeated": "repeated {count} times",

  // Generic
  "common.loading": "Loading...",
  "common.justNow": "just now",
  "common.never": "never",

  // Changelog page and the "What's new" dialog
  "changelog.title": "Changelog",
  "changelog.blurb": "What changed in each release, newest first.",
  "changelog.whatsNew": "What's new",
  "changelog.releases.one": "{count} release",
  "changelog.releases.other": "{count} releases",
  "changelog.group.added": "Added",
  "changelog.group.changed": "Changed",
  "changelog.group.security": "Security",
  "changelog.group.fixed": "Fixed",
  "changelog.more": "and {count} more",
  "changelog.allChanges": "All changes",
  "changelog.gotIt": "Got it",
  "changelog.close": "Close",
  "changelog.noChanges": "No user-facing changes",
  "changelog.empty": "No releases recorded yet",
  "changelog.loadError": "The changelog could not be loaded.",
  "changelog.older": "Older releases on GitHub",
};

export default en;
