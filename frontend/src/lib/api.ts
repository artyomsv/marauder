/**
 * Thin fetch wrapper for the Marauder API.
 *
 * - Attaches the access token from the auth store.
 * - Translates RFC 7807 problem responses into Error throws with a
 *   machine-readable `.problem` property.
 * - Base URL defaults to `/api/v1` so the Vite dev proxy can forward
 *   traffic to the backend, and nginx can do the same in production.
 */

import { useAuthStore } from "@/lib/auth-store";

export const API_BASE = "/api/v1";

export type Problem = {
  type?: string;
  title: string;
  status: number;
  detail?: string;
  instance?: string;
  trace_id?: string;
};

export class ApiError extends Error {
  readonly problem: Problem;
  constructor(problem: Problem) {
    super(problem.title + (problem.detail ? `: ${problem.detail}` : ""));
    this.problem = problem;
  }
}

// Singleton in-flight refresh promise. When a 401 races with itself
// across multiple parallel requests (e.g. dashboard opens 5 queries
// simultaneously, all 5 see expired access tokens), only ONE refresh
// call should hit the server — the others wait on this promise.
// It belongs to one session: a request of the next user must not wait on it.
let refreshInFlight: { session: number; promise: Promise<boolean> } | null = null;

// A request that started in one session must not refresh, retry or sign out
// the user of the next one.
const currentSession = () => useAuthStore.getState().session;

// Path prefixes that must NEVER trigger the 401 → refresh → retry
// dance. /auth/refresh would loop on itself, /auth/login should bubble
// the credentials error up, /auth/logout always 200s anyway.
const NO_REFRESH_PATHS = ["/auth/refresh", "/auth/login", "/auth/logout"];

async function tryRefresh(): Promise<boolean> {
  if (refreshInFlight?.session === currentSession()) return refreshInFlight.promise;

  const refreshToken = useAuthStore.getState().refreshToken;
  if (!refreshToken) return false;

  const startedIn = currentSession();
  const promise = (async () => {
    try {
      const resp = await fetch(API_BASE + "/auth/refresh", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refresh_token: refreshToken }),
      });
      if (!resp.ok) return false;
      const tokens = (await resp.json()) as TokenPair;
      if (currentSession() !== startedIn) return false;
      useAuthStore.getState().refreshTokens(tokens);
      return true;
    } catch {
      return false;
    } finally {
      if (refreshInFlight?.session === startedIn) refreshInFlight = null;
    }
  })();
  refreshInFlight = { session: startedIn, promise };

  return promise;
}

async function request<T>(
  method: string,
  path: string,
  body?: unknown,
  opts: { auth?: boolean; _retried?: boolean } = { auth: true },
): Promise<T> {
  const startedIn = currentSession();
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
  };
  if (opts.auth !== false) {
    const token = useAuthStore.getState().accessToken;
    if (token) headers.Authorization = `Bearer ${token}`;
  }
  const resp = await fetch(API_BASE + path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });

  // 401 on an authed call → try to refresh the access token once,
  // then replay the original request. If refresh fails (or we're
  // already in a retry loop), clear the auth store so the route
  // guard navigates to /login on the next render.
  const isAuthed = opts.auth !== false;
  const shouldHandle401 =
    resp.status === 401 &&
    isAuthed &&
    !opts._retried &&
    currentSession() === startedIn &&
    !NO_REFRESH_PATHS.some((p) => path.startsWith(p));

  if (shouldHandle401) {
    const refreshed = await tryRefresh();
    if (refreshed && currentSession() === startedIn) {
      return request<T>(method, path, body, { ...opts, _retried: true });
    }
    if (currentSession() === startedIn) useAuthStore.getState().logout();
    // Fall through and surface the original 401 to the caller — the
    // route guard reacts to the cleared store and navigates away.
  }

  if (resp.status === 204) return undefined as T;

  const text = await resp.text();
  const data = text ? JSON.parse(text) : null;

  if (!resp.ok) {
    const problem: Problem = data ?? {
      title: resp.statusText,
      status: resp.status,
    };
    throw new ApiError(problem);
  }
  return data as T;
}

export const api = {
  get: <T>(path: string, opts?: { auth?: boolean }) =>
    request<T>("GET", path, undefined, opts),
  post: <T>(path: string, body?: unknown, opts?: { auth?: boolean }) =>
    request<T>("POST", path, body, opts),
  put: <T>(path: string, body?: unknown, opts?: { auth?: boolean }) =>
    request<T>("PUT", path, body, opts),
  patch: <T>(path: string, body?: unknown, opts?: { auth?: boolean }) =>
    request<T>("PATCH", path, body, opts),
  del: <T>(path: string, opts?: { auth?: boolean }) =>
    request<T>("DELETE", path, undefined, opts),

  // --- Interactive (captcha) login for trackers that advertise
  // `supports_interactive_login` via /trackers/match. The captcha image
  // is returned as a data URL, so the browser never talks to the tracker
  // directly — Marauder's backend proxies the whole challenge.
  interactiveBegin: (body: { tracker_name: string; username: string; password: string }) =>
    request<InteractiveBeginResult>("POST", "/credentials/interactive/begin", body),
  interactiveComplete: (body: { tracker_name: string; challenge_id: string; answer: string }) =>
    request<{ credential: CredentialView }>("POST", "/credentials/interactive/complete", body),
  interactiveRefresh: (body: { tracker_name: string; challenge_id: string }) =>
    request<InteractiveRefreshResult>("POST", "/credentials/interactive/refresh", body),

  // --- Re-authentication for an existing credential whose session cookie
  // expired. Mirrors the interactive begin/complete pair but uses the
  // stored password server-side, so the body is empty — the user only
  // ever solves a captcha. Image refreshes reuse `interactiveRefresh`.
  reauthBegin: (id: string) =>
    request<InteractiveBeginResult>("POST", `/credentials/${id}/reauth/begin`, {}),
  reauthComplete: (id: string, body: { challenge_id: string; answer: string }) =>
    request<{ credential: CredentialView }>("POST", `/credentials/${id}/reauth/complete`, body),

  // Update an existing topic. URL/tracker are immutable; the backend merges
  // the capability fields into the topic's Extra blob, preserving
  // downloaded_episodes. 404 unknown/foreign, 422 bad quality.
  updateTopic: (id: string, body: UpdateTopicBody) =>
    request<Topic>("PUT", `/topics/${id}`, body),

  // Link the topic to a series, or without one change only the title setting
  // of the current link (404 without a link). 422 when the instance does not
  // have the series, 502 when Sonarr does not answer.
  updateTopicSonarr: (id: string, body: UpdateTopicSonarrBody) =>
    request<void>("PUT", `/topics/${id}/sonarr`, body),
  // Remove the link; Marauder does not link the topic by itself again.
  removeTopicSonarr: (id: string) => request<void>("DELETE", `/topics/${id}/sonarr`),
  // Ask Sonarr again about the newest finished download. 404 without one.
  recheckTopicSonarr: (id: string) => request<void>("POST", `/topics/${id}/sonarr/recheck`),

  // Instance-wide defaults new topics are created with (GET/PUT
  // /system/settings). Readable by any signed-in user — the add-topic form
  // seeds its toggle from it; the write is admin-only.
  getSettings: () => request<InstanceSettings>("GET", "/system/settings"),
  updateSettings: (body: UpdateSettingsBody) =>
    request<InstanceSettings>("PUT", "/system/settings", body),

  // Resolve a real title + poster image from a tracker URL for the AddTopic
  // form preview. Returns empty fields (never an error) when the tracker
  // can't resolve metadata, so callers can render unconditionally.
  previewTracker: (url: string) =>
    request<TrackerPreview>("GET", `/trackers/preview?url=${encodeURIComponent(url)}`),

  // List what a topic has delivered to its client, with live download
  // status when the client supports it (qBittorrent, Transmission). Safe to
  // poll: it degrades to "delivered" labels for clients without status.
  topicStatus: (id: string) =>
    request<TopicStatus>("GET", `/topics/${id}/status`),

  // POST /topics/{id}/reset — discard the topic's check/download state so the
  // next check re-delivers the current release from scratch. `deleteData` also
  // deletes the old torrents' files. Removal failures come back as warnings in
  // a 200, not as errors.
  resetTopic: (id: string, deleteData: boolean) =>
    request<TopicResetResult>("POST", `/topics/${id}/reset`, {
      delete_data: deleteData,
    }),

  // /topics/{id}/diagnostics/page — re-fetch the tracker page this topic
  // checks, redacted, so the user can attach it to a bug report. Issue #186
  // was a CSS class that only the reporter's account ever saw.
  topicDiagnosticsPage: (id: string) =>
    request<TopicDiagnosticsPage>("POST", `/topics/${id}/diagnostics/page`),

  // /topics/{id}/events — read-only per-topic history timeline.
  topicEvents: (id: string) =>
    request<{ events: TopicEvent[] }>("GET", `/topics/${id}/events`),

  // List the categories a configured client already knows about (qBittorrent),
  // so the AddTopic form can suggest them. `supported` is false for clients
  // without a category concept; on any fetch failure the list is empty and the
  // field stays free-text.
  getClientCategories: (id: string) =>
    request<{ supported: boolean; categories: string[] }>(
      "GET",
      `/clients/${id}/categories`,
    ),

  // GET /notifiers/{id} — includes decrypted config for the edit form.
  getNotifier: (id: string) =>
    request<NotifierDetail>("GET", `/notifiers/${id}`),

  // PUT /notifiers/{id} — update display name, events, default flag, and config.
  updateNotifier: (id: string, body: UpdateNotifierBody) =>
    request<{ id: string }>("PUT", `/notifiers/${id}`, body),

  // --- Sonarr integration (admin only). Multiple instances, each with its
  // own enable flag and history cursor. The API key is never returned; the
  // view exposes only `api_key_set`. An empty api_key on save keeps the
  // stored key.
  listSonarrInstances: () =>
    request<SonarrInstance[]>("GET", "/system/sonarr/instances"),
  createSonarrInstance: (body: SonarrInstanceBody) =>
    request<SonarrInstance>("POST", "/system/sonarr/instances", body),
  updateSonarrInstance: (id: string, body: SonarrInstanceBody) =>
    request<SonarrInstance>("PUT", `/system/sonarr/instances/${id}`, body),
  deleteSonarrInstance: (id: string) =>
    request<void>("DELETE", `/system/sonarr/instances/${id}`),
  // Connectivity check against an existing instance's stored url + key.
  testSonarrInstance: (id: string) =>
    request<SonarrTestResult>("POST", `/system/sonarr/instances/${id}/test`, {}),
  // Ad-hoc connectivity check for the add form (before the instance exists).
  testSonarr: (body: { sonarr_url: string; api_key: string }) =>
    request<SonarrTestResult>("POST", "/system/sonarr/test", body),

  // --- Tracker domain configuration (admin only, issue #126). Lets an
  // admin override which domain a tracker plugin uses (e.g. when its
  // default is blocked) and register extra custom mirrors, instance-wide.
  listTrackerDomains: () =>
    request<TrackerDomains[]>("GET", "/system/trackers/domains"),
  updateTrackerDomains: (name: string, body: TrackerDomainsBody) =>
    request<TrackerDomains>("PUT", `/system/trackers/${name}/domains`, body),
  testTrackerDomain: (name: string, domain: string) =>
    request<TrackerDomainTestResult>("POST", `/system/trackers/${name}/domains/test`, { domain }),

  // --- Server-Sent Events. POST /events/ticket exchanges the access token
  // for a single-use ticket; GET /events?ticket=… streams event-stream.
  eventsTicket: () => request<{ ticket: string }>("POST", "/events/ticket"),
};

// One configured Sonarr instance. The API key is intentionally absent
// (api_key_set only).
export interface SonarrInstance {
  id: string;
  name: string;
  enabled: boolean;
  sonarr_url: string;
  api_key_set: boolean;
  poll_interval_sec: number;
  allowed_trackers: string[];
  default_client_id: string | null;
  default_category: string;
  default_download_dir: string;
  default_replace_on_update: boolean | null;
  default_replace_delete_data: boolean | null;
  update_existing: boolean;
  // The name-for-Sonarr setting of topics this instance creates.
  default_normalize_title: boolean;
  // Ask this Sonarr to import blocked downloads of linked topics.
  import_help: boolean;
  // What happens to a linked topic whose series left this Sonarr.
  cleanup_missing: boolean;
  cleanup_grace_days: number;
  cleanup_action: SonarrCleanupAction;
  last_seen_at: string | null;
  created_at: string;
  updated_at: string;
}

export type SonarrCleanupAction = "delete" | "pause";

// Body of POST/PUT /system/sonarr/instances. An empty api_key keeps the stored
// one on update (and means "no key" on create).
export interface SonarrInstanceBody {
  name: string;
  enabled: boolean;
  sonarr_url: string;
  api_key: string;
  poll_interval_sec: number;
  allowed_trackers: string[];
  default_client_id: string | null;
  default_category: string;
  default_download_dir: string;
  default_replace_on_update: boolean | null;
  default_replace_delete_data: boolean | null;
  update_existing: boolean;
  // The name-for-Sonarr setting of topics this instance creates.
  default_normalize_title: boolean;
  // Ask this Sonarr to import blocked downloads of linked topics.
  import_help: boolean;
  // What happens to a linked topic whose series left this Sonarr.
  cleanup_missing: boolean;
  cleanup_grace_days: number;
  cleanup_action: SonarrCleanupAction;
}

export interface SonarrTestResult {
  ok: boolean;
  version: string;
  app_name: string;
}

// One tracker's domain configuration (GET /system/trackers/domains). Admin
// only. `active_domain` "" means the plugin's built-in default; otherwise
// it's a member of `known_domains` (which includes the default) or
// `custom_domains`.
export interface TrackerDomains {
  name: string;
  display_name: string;
  default_domain: string;
  known_domains: string[];
  custom_domains: string[];
  active_domain: string;
}

// Body of PUT /system/trackers/{name}/domains.
export interface TrackerDomainsBody {
  active_domain: string;
  custom_domains: string[];
}

// Response of POST /system/trackers/{name}/domains/test.
export interface TrackerDomainTestResult {
  ok: boolean;
  detail: string;
}

// One delivered torrent in GET /topics/{id}/status. state is the normalised
// client lifecycle word ("downloading", "seeding", …) or "delivered" when
// no live status is available. percent_done is null unless the client
// reported a live figure (0..1).
export interface DeliveryStatus {
  label: string;
  infohash: string;
  delivered_at: string;
  state: string;
  percent_done: number | null;
  // The download was seen to finish; still true when the client is unreachable
  // or has dropped the torrent. Never set for a client without live status.
  completed?: boolean;
  // Every episode of a season pack, ascending; absent when the label names
  // the only one.
  episodes?: number[];
  // What Sonarr did with it; empty when nobody asks. The detail is the
  // imported episodes or Sonarr's reason.
  import_state?: "" | "pending" | "imported" | "blocked";
  import_detail?: string;
}

// Response of GET /topics/{id}/status.
export interface TopicStatus {
  client_supports_status: boolean;
  deliveries: DeliveryStatus[];
}

// Result of POST /topics/{id}/reset. `removed` counts torrents confirmed
// removed from a client, which is not the same as the number of delivery rows
// deleted: rows are deleted regardless so the topic can re-record its
// deliveries, while a removal can fail (client down, torrent already gone).
// Every such failure arrives in `warnings` rather than as an error.
export interface TopicResetResult {
  removed: number;
  warnings: string[];
}

// The tracker page a check reads, fetched live and redacted, for attaching to
// a bug report (POST /topics/{id}/diagnostics/page).
export interface TopicDiagnosticsPage {
  tracker: string;
  url: string;
  // False when no usable tracker credential was available, so the page is
  // whatever a guest sees. Worth saying out loud in a report.
  authenticated: boolean;
  bytes: number;
  fetched_at: string;
  redacted: boolean;
  // The marker left behind wherever a secret was removed, so the UI can tell
  // the user what to look for instead of describing it in prose.
  redaction_mark: string;
  // The parts of the page the parser reads, in page order. Only these are in
  // the file; a region the page did not have is listed with found=false, which
  // is itself evidence (a missing torrent table usually means a lost session).
  regions: TopicExportRegion[];
  html: string;
}

export interface TopicExportRegion {
  name: string;
  found: boolean;
  bytes: number;
}

// One event in the per-topic history timeline (GET /topics/{id}/events).
export interface TopicEvent {
  id: number;
  event_type: string;
  severity: "info" | "warn" | "error";
  message: string;
  data?: Record<string, unknown>;
  created_at: string;
}

// Response of GET /trackers/preview. Either field may be empty.
export interface TrackerPreview {
  title: string;
  image_url: string;
}

// Body of PUT /topics/{id}. Mirrors the backend updateTopicReq.
export interface UpdateTopicBody {
  // Omitted when unchanged: a stale name is not a rename, and the store reads
  // a differing one as one (which disables follow-the-tracker-title).
  display_name?: string;
  client_id?: string | null;
  notifier_id?: string | null;
  download_dir?: string;
  category?: string;
  // Seconds between checks (issue #204). Omitted keeps the stored interval.
  check_interval_sec?: number;
  // Replace-on-update policy (issue #101). replace_delete_data only matters
  // when replace_on_update is true.
  replace_on_update?: boolean;
  replace_delete_data?: boolean;
  // Notify-only watch mode (issue #184). notify_only_announce_current only
  // matters when notify_only is true.
  notify_only?: boolean;
  notify_only_announce_current?: boolean;
  // Update policy (issue #205).
  add_paused_on_update?: boolean;
  only_new_files?: boolean;
  // Folder name in the client (issue #225). Omitted keeps the stored setting.
  folder_name_mode?: "default" | "keep" | "custom";
  folder_name?: string;
  // Keep the display name in sync with the tracker's title. Omitted keeps the
  // stored flag; the backend clears it whenever display_name changes.
  follow_tracker_title?: boolean;
  quality?: string;
  start_season?: number;
  start_episode?: number;
}

// GET /system/settings — the instance-wide defaults new topics start with.
export interface InstanceSettings {
  default_follow_tracker_title: boolean;
  default_replace_on_update: boolean;
  default_replace_delete_data: boolean;
  // Seconds; new topics without their own interval use it (issue #250).
  default_check_interval_sec: number;
}

// PUT /system/settings body. Pointer semantics server-side: an omitted field
// keeps its stored value.
export interface UpdateSettingsBody {
  default_follow_tracker_title?: boolean;
  default_replace_on_update?: boolean;
  default_replace_delete_data?: boolean;
  default_check_interval_sec?: number;
}

// GET /notifiers/{id} — includes decrypted config for the edit form.
export interface NotifierDetail {
  id: string;
  notifier_name: string;
  display_name: string;
  events: string[];
  is_default: boolean;
  config: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

// PUT /notifiers/{id} body.
export interface UpdateNotifierBody {
  display_name: string;
  events: string[];
  is_default: boolean;
  config: Record<string, string>;
}

// --- Typed models mirroring backend/internal/domain ---------------------

// One season of a tracker's released-episode catalog, returned by
// GET /trackers/seasons. Episodes are the released episode numbers for
// that season (sorted ascending by the backend).
export interface SeasonInfo {
  number: number;
  episodes: number[];
}

export interface CredentialView {
  id: string;
  tracker_name: string;
  display_name: string;
  username: string;
  session_expired: boolean;
  /**
   * Outcome of the login round-trip the responding request performed.
   * Absent on list responses (nothing was checked). `false` means the
   * credential was accepted but the tracker plugin could not confirm the
   * session — usable, but unproven.
   */
  verified?: boolean;
  created_at: string;
  updated_at: string;
}

// Result of POST /credentials/interactive/begin. Either the tracker
// logged us straight in (no captcha required) or it handed back a
// captcha challenge to relay to the user.
export interface InteractiveBeginResult {
  status: "logged_in" | "captcha";
  challenge_id?: string;
  captcha_image?: string;
  credential?: CredentialView;
}

// Result of POST /credentials/interactive/refresh — a fresh captcha
// image bound to the same (or a rotated) challenge id.
export interface InteractiveRefreshResult {
  challenge_id: string;
  captcha_image: string;
}

export type Me = {
  id: string;
  username: string;
  email: string;
  role: "admin" | "user";
};

/** /auth/me/changelog-seen: the newest release the user has seen, empty when none is recorded. */
export interface ChangelogSeen {
  version: string;
}

export type TokenPair = {
  access_token: string;
  access_token_expires_at: string;
  refresh_token: string;
  refresh_token_expires_at: string;
  token_type: string;
};

// The capability fields a tracker plugin reads from a topic's Extra blob.
// Stored as lowercase keys in the JSONB map (see backend topics handler),
// so the JSON shape here is snake_case even though the surrounding Topic
// fields are PascalCase (domain.Topic has no JSON tags).
export interface TopicExtra {
  quality?: string;
  start_season?: number;
  start_episode?: number;
  // How the topic was created. "sonarr" marks topics auto-imported by the
  // Sonarr integration; absent for manually-added topics.
  source?: string;
  [key: string]: unknown;
}

// A series as GET /sonarr/series lists it. type is the numbering mode:
// standard, daily or anime.
export interface SonarrSeries {
  tvdb_id: number;
  title: string;
  year: number;
  type: string;
}

// The series of one Sonarr instance the user owns. An unreachable instance
// has an empty list that proves nothing.
export interface SonarrLibrary {
  instance_id: string;
  instance_name: string;
  unreachable: boolean;
  series: SonarrSeries[];
}

export interface UpdateTopicSonarrBody {
  instance_id?: string;
  tvdb_id?: number;
  normalize_title: boolean;
}

// GET /topics/{id}/sonarr/preview: the name a delivery would get. title is
// empty when the torrent keeps its own name; result says why.
export interface SonarrTitleProposal {
  // The topic's title; a delivery uses the tracker's current one.
  topic_title: string;
  series: SonarrSeries;
  title: string;
  result: string;
  numbering: string;
  gaps: boolean;
  // Custom formats Sonarr matches to the name, and those that match only the
  // topic's title.
  custom_formats: string[];
  lost_formats: string[];
  files_known: boolean;
}

// The Sonarr series a topic belongs to. TVDBID is the identity; the series ID
// is local to the Sonarr instance.
export interface SonarrLink {
  InstanceID: string;
  Series: {
    ID: number;
    TVDBID: number;
    Title: string;
    Year: number;
    Type: string;
  };
  // Give the topic's torrents a name Sonarr can read.
  NormalizeTitle: boolean;
  // When the cleanup paused the topic because the series left Sonarr.
  MissingHandledAt?: string | null;
  // When the cleanup will delete or pause the topic; empty while the series is
  // in Sonarr or the cleanup is off.
  CleanupAfter?: string | null;
  CleanupAction?: SonarrCleanupAction | "";
}

export type Topic = {
  ID: string;
  UserID: string;
  TrackerName: string;
  URL: string;
  DisplayName: string;
  ImageURL: string;
  ClientID: string | null;
  NotifierID: string | null;
  DownloadDir: string;
  Category: string;
  ReplaceOnUpdate: boolean;
  ReplaceDeleteData: boolean;
  NotifyOnly: boolean;
  NotifyOnlyAnnounceCurrent: boolean;
  AddPausedOnUpdate: boolean;
  OnlyNewFiles: boolean;
  FolderNameMode: "default" | "keep" | "custom";
  FolderName: string;
  FolderNameSeen: string;
  // While true the scheduler keeps DisplayName in sync with the title the
  // tracker reports on each check. Cleared by a manual rename.
  FollowTrackerTitle: boolean;
  // Absent or null when the topic has no known Sonarr series.
  SonarrLink?: SonarrLink | null;
  Extra: TopicExtra | null;
  LastHash: string;
  LastCheckedAt: string | null;
  LastUpdatedAt: string | null;
  NextCheckAt: string;
  CheckIntervalSec: number;
  ConsecutiveErrors: number;
  Status: "active" | "paused" | "error";
  LastError: string;
  LastErrorCode: string;
  CreatedAt: string;
  UpdatedAt: string;
};

export type SystemInfo = {
  version: { version: string; commit: string; buildDate: string };
  trackers: {
    name: string;
    display_name: string;
    supports_interactive_login: boolean;
    supports_credentials: boolean;
    supports_search: boolean;
    supports_page_export: boolean;
  }[];
  clients: {
    name: string;
    display_name: string;
    supports_file_selection: boolean;
    supports_rename: boolean;
    supports_title: boolean;
  }[];
  notifiers: { name: string; display_name: string }[];
};
