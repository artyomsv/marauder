import { useEffect, useRef, useState, type ReactNode } from "react";
import { useQuery } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";

import { api, type CredentialView, type SeasonInfo } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { QK } from "@/lib/queryKeys";
import { useT } from "@/i18n";
import { useDebouncedValue } from "@/lib/hooks/useDebouncedValue";
import { SeasonEpisodePicker, SELECT_CLASS } from "./SeasonEpisodePicker";
import { TopicPreviewCard } from "./TopicPreviewCard";
import { NotifierSelect } from "./NotifierSelect";
import { CategoryField } from "./CategoryField";
import { CheckIntervalSelect } from "./CheckIntervalSelect";
import { UpdatePolicyFields } from "./UpdatePolicyFields";
import { FolderNameFields, type FolderNameMode, type FolderNameValue } from "./FolderNameFields";
import { TitleSyncToggle } from "./TitleSyncToggle";
import { useUnsupportedClient } from "./useUnsupportedClient";

// Shape of GET /trackers/match. Drives which optional sections the form
// renders (quality, season/episode filter, credentials hint). Title-follow
// support is false for feed trackers, whose "titles" are the newest feed
// item — the form hides the follow-the-tracker-title toggle for them.
export interface TrackerMatch {
  tracker_name: string;
  display_name: string;
  qualities?: string[];
  default_quality?: string;
  supports_episode_filter: boolean;
  supports_season_catalog: boolean;
  requires_credentials: boolean;
  credentials_optional: boolean;
  uses_cloudflare: boolean;
  supports_title_follow: boolean;
}

// Minimal shape of a torrent client for the picker. The full ClientView
// lives in Clients.tsx; the form needs id + display_name to render the select
// and is_default to resolve which client's categories to suggest when the
// user leaves the picker on "Use default client".
interface ClientOption {
  id: string;
  display_name: string;
  client_name: string;
  is_default: boolean;
}

// Minimal shape of a configured notifier as GET /notifiers returns it. events
// is nullable because the backend serialises an unset subscription as null.
interface NotifierSubscription {
  id: string;
  is_default: boolean;
  events: string[] | null;
}

interface NotifiersList {
  notifiers: NotifierSubscription[] | null;
}

// A notify-only topic emits exactly one notifiable event: release.found. A
// notifier only hears it when it subscribes to that type, to the legacy
// "updated" keyword the backend dispatcher expands to it, or to nothing at
// all — an empty list means "every event" there.
function hearsReleases(n: NotifierSubscription): boolean {
  if (!n.events || n.events.length === 0) return true;
  return n.events.some((e) => e === "release.found" || e === "updated");
}

// The mutable fields the user edits. Grouped into one object so the form
// stays under the 8-useState component limit.
export interface TopicFormValues {
  url: string;
  displayName: string;
  quality: string;
  startSeason: string;
  startEpisode: string;
  clientId: string;
  notifierId: string;
  downloadDir: string;
  category: string;
  // Replace-on-update policy (issue #101). replaceDeleteData only applies when
  // replaceOnUpdate is on.
  replaceOnUpdate: boolean;
  replaceDeleteData: boolean;
  // Notify-only watch mode (issue #184). notifyOnlyAnnounceCurrent only
  // applies when notifyOnly is on.
  notifyOnly: boolean;
  notifyOnlyAnnounceCurrent: boolean;
  // Update policy (issue #205).
  addPausedOnUpdate: boolean;
  onlyNewFiles: boolean;
  // Seconds between checks (issue #204).
  checkIntervalSec: number;
  // Set on submit: true once the user picked an interval in this form. Lets
  // the add card tell a real choice from the built-in placeholder shown
  // before the instance default loads (issue #250). Ignored as an input.
  checkIntervalChosen?: boolean;
  // Folder name in the client (issue #225).
  folderNameMode: FolderNameMode;
  folderName: string;
  // Follow the tracker's title: the scheduler keeps displayName in sync with
  // the title the tracker reports. Unticked by the form when the user types a
  // name — a rename takes ownership of it.
  followTrackerTitle: boolean;
}

interface TopicFormProps {
  mode: "add" | "edit";
  initial: TopicFormValues;
  submitLabel: string;
  heading: string;
  isPending: boolean;
  error: string | null;
  onClose: () => void;
  onSubmit: (values: TopicFormValues) => void;
  // Extra settings that save on their own; gets the client picked in the form.
  renderExtra?: (clientId: string) => ReactNode;
}

// Shared add/edit form for a topic. Owns the tracker-match / season-catalog
// / clients queries plus the editable field state, and hands the assembled
// values back to the caller's onSubmit. The caller owns the mutation so it
// can target POST /topics or PUT /topics/{id} as appropriate.
export function TopicForm({
  mode,
  initial,
  submitLabel,
  heading,
  isPending,
  error,
  onClose,
  onSubmit,
  renderExtra,
}: TopicFormProps) {
  const t = useT();
  const isEdit = mode === "edit";
  const [url] = useState(initial.url);
  const [displayName, setDisplayName] = useState(initial.displayName);
  // Tracks whether the current display name came from auto-fill (vs typed by
  // the user). A ref, not state, so it never triggers a re-render — it only
  // gates whether a new preview may replace the name. Flipped false the moment
  // the user edits the field, so a typed name is never clobbered.
  const nameAutoFilled = useRef(false);
  const [quality, setQuality] = useState(initial.quality);
  const [startSeason, setStartSeason] = useState(initial.startSeason);
  const [startEpisode, setStartEpisode] = useState(initial.startEpisode);
  // URL is editable only when adding; the edit form pins it to the topic's
  // current URL. We track free-text URL separately for the add flow.
  const [addUrl, setAddUrl] = useState(initial.url);

  const effectiveUrl = isEdit ? url : addUrl;

  const clientsQuery = useQuery({
    queryKey: QK.clients,
    queryFn: () => api.get<{ clients: ClientOption[] | null }>("/clients"),
    staleTime: 60_000,
  });
  const clients = clientsQuery.data?.clients ?? [];

  // Share NotifierSelect's cached list so we can tell the user, before they
  // save, that this topic would never reach anyone.
  const notifiersQuery = useQuery({
    queryKey: QK.notifiers,
    queryFn: () => api.get<NotifiersList>("/notifiers"),
    staleTime: 60_000,
  });
  const notifiers = notifiersQuery.data?.notifiers ?? [];
  const notifiersLoaded = notifiersQuery.isSuccess;

  // In edit mode the URL never changes, so the debounce is a no-op pass
  // through. In add mode it throttles the /trackers/match lookup.
  const debouncedUrl = useDebouncedValue(effectiveUrl, 350);
  const trackerMatchQuery = useQuery({
    queryKey: QK.trackerMatch(debouncedUrl),
    queryFn: () =>
      api.get<TrackerMatch>(`/trackers/match?url=${encodeURIComponent(debouncedUrl)}`),
    enabled: debouncedUrl.length >= 8,
    staleTime: 60_000,
    retry: false,
  });
  const match = trackerMatchQuery.data ?? null;

  // Resolve a real title + poster image for the preview card. Only fired once
  // a tracker actually claimed the URL (match present), to avoid a wasted
  // page fetch on every keystroke of an unrecognised URL.
  const previewQuery = useQuery({
    queryKey: QK.trackerPreview(debouncedUrl),
    queryFn: () => api.previewTracker(debouncedUrl),
    enabled: !isEdit && debouncedUrl.length >= 8 && !!match,
    // Deliberately short. The match lookup is a pure function of the URL and
    // can be cached for a minute, but a preview is resolved from the live
    // page: a poster that appears, or a tracker plugin that learns to read
    // one, should show on the next paste rather than after the cache ages
    // out. The cost is bounded on the server side instead — /trackers/preview
    // carries a per-user single-flight gate, so a burst of re-pastes cannot
    // turn into a burst of tracker logins.
    staleTime: 5_000,
    retry: false,
  });
  const preview = previewQuery.data ?? null;

  // "Something is happening" flags for the two lookups the URL field
  // triggers. Both key off isFetching rather than isLoading so a re-resolve
  // after editing the URL also shows, and both require the debounce to have
  // caught up (debouncedUrl === effectiveUrl) so the spinner doesn't flash
  // on every keystroke.
  const urlSettled = debouncedUrl === effectiveUrl && debouncedUrl.length >= 8;
  const matchPending = urlSettled && trackerMatchQuery.isFetching && !match;
  const previewPending = urlSettled && !!match && previewQuery.isFetching && !preview;

  const seasonsQuery = useQuery({
    queryKey: QK.trackerSeasons(debouncedUrl),
    queryFn: () =>
      api.get<{ seasons: SeasonInfo[] }>(
        `/trackers/seasons?url=${encodeURIComponent(debouncedUrl)}`,
      ),
    enabled: debouncedUrl.length >= 8 && !!match?.supports_season_catalog,
    staleTime: 60_000,
    retry: false,
  });
  const seasons = seasonsQuery.data?.seasons ?? [];
  const catalogReady =
    !!match?.supports_season_catalog && seasons.length > 0 && !seasonsQuery.isError;
  const selectedSeasonEpisodes =
    seasons.find((s) => String(s.number) === startSeason)?.episodes ?? [];

  const credentialsQuery = useQuery({
    queryKey: QK.credentials,
    queryFn: () => api.get<{ credentials: CredentialView[] | null }>("/credentials"),
    staleTime: 60_000,
  });
  const hasCredential = (credentialsQuery.data?.credentials ?? []).some(
    (c) => c.tracker_name === match?.tracker_name,
  );
  const matchError =
    !isEdit && trackerMatchQuery.isError ? "No tracker plugin matches this URL." : null;

  // Auto-populate quality once a default arrives from a fresh match, but
  // never overwrite a value the user already picked or one prefilled from
  // an existing topic.
  useEffect(() => {
    if (match?.default_quality && !quality) {
      setQuality(match.default_quality);
    }
  }, [match, quality]);

  // Prefill the display name from the resolved preview title. Fills when the
  // field is empty OR still holds a previously auto-filled value (so switching
  // the URL to a different tracker repopulates it), but never overwrites a name
  // the user typed or one prefilled from an existing topic.
  useEffect(() => {
    if (isEdit || !preview?.title) return;
    if (!displayName || nameAutoFilled.current) {
      setDisplayName(preview.title);
      nameAutoFilled.current = true;
    }
  }, [preview, isEdit, displayName]);

  // Reset URL-derived fields whenever the URL changes in the add flow: the
  // season/episode selection, and any auto-filled display name (so a stale
  // title doesn't linger before the new preview arrives). A user-typed name is
  // preserved. Skipped in edit mode where the URL is fixed and the prefilled
  // values must survive.
  useEffect(() => {
    if (isEdit) return;
    setStartSeason("");
    setStartEpisode("");
    if (nameAutoFilled.current) {
      setDisplayName("");
      nameAutoFilled.current = false;
    }
  }, [debouncedUrl, isEdit]);

  // Delivery field (client/dir/category) state lives in a single object to
  // respect the useState ceiling.
  const [delivery, setDelivery] = useState({
    clientId: initial.clientId,
    notifierId: initial.notifierId,
    downloadDir: initial.downloadDir,
    category: initial.category,
    replaceOnUpdate: initial.replaceOnUpdate,
    replaceDeleteData: initial.replaceDeleteData,
    notifyOnly: initial.notifyOnly,
    notifyOnlyAnnounceCurrent: initial.notifyOnlyAnnounceCurrent,
    addPausedOnUpdate: initial.addPausedOnUpdate,
    onlyNewFiles: initial.onlyNewFiles,
    checkIntervalSec: initial.checkIntervalSec,
    folderNameMode: initial.folderNameMode,
    folderName: initial.folderName,
    followTrackerTitle: initial.followTrackerTitle,
  });

  // The instance default seeds the follow-the-tracker-title toggle, but the
  // add card's settings query can settle after this form mounts. Keep applying
  // the loaded default until the user makes their own choice, so a late answer
  // is neither ignored (the toggle would silently save `false` over an enabled
  // default) nor able to overwrite one.
  const followOwned = useRef(false);
  useEffect(() => {
    if (!followOwned.current) {
      setDelivery((d) => ({ ...d, followTrackerTitle: initial.followTrackerTitle }));
    }
  }, [initial.followTrackerTitle]);

  // Late settings seed the add form until the user owns this block. Stored
  // topic values in edit mode never inherit a changed global default.
  const replaceOwned = useRef(false);
  useEffect(() => {
    if (!isEdit && !replaceOwned.current) {
      setDelivery((d) => ({
        ...d,
        replaceOnUpdate: initial.replaceOnUpdate,
        replaceDeleteData: initial.replaceDeleteData,
      }));
    }
  }, [isEdit, initial.replaceOnUpdate, initial.replaceDeleteData]);

  // Same late-seed rule for the instance default check interval (issue #250).
  const intervalOwned = useRef(false);
  useEffect(() => {
    if (!isEdit && !intervalOwned.current) {
      setDelivery((d) => ({ ...d, checkIntervalSec: initial.checkIntervalSec }));
    }
  }, [isEdit, initial.checkIntervalSec]);

  // While the name differs from the one the form was opened with, the checkbox
  // is forced off and disabled: the store clears follow_tracker_title on a
  // rename (see repo.Topics.Update), so a re-tick would be silently discarded
  // on save. Derived rather than stored, so reverting the name restores the
  // stored choice instead of losing it.
  const nameEdited = isEdit && displayName !== initial.displayName;
  const followTrackerTitle = nameEdited ? false : delivery.followTrackerTitle;
  // A feed tracker's "title" is the newest feed item, so following it would
  // rename the topic on every check (registry.WithFeedTitles). The toggle is
  // hidden for those and the flag is never sent as on.
  const titleFollowSupported = match?.supports_title_follow !== false;

  // A notify-only topic whose events reach nobody is a topic that silently
  // does nothing. An explicitly picked notifier replaces the defaults, so it
  // is the only one to inspect; otherwise the topic reaches the defaults.
  // Either way the question is the same — will anything that receives this
  // topic's events actually hear about a new release?
  const willBeSilent = delivery.notifierId
    ? !notifiers.some((n) => n.id === delivery.notifierId && hearsReleases(n))
    : !notifiers.some((n) => n.is_default && hearsReleases(n));

  // The category combobox suggests the categories of whichever client will
  // actually receive the topic: the one picked in the form, or the user's
  // default client when "Use default client" is selected.
  const effectiveClientId =
    delivery.clientId || clients.find((c) => c.is_default)?.id || "";
  const categoriesQuery = useQuery({
    queryKey: QK.clientCategories(effectiveClientId),
    queryFn: () => api.getClientCategories(effectiveClientId),
    enabled: !!effectiveClientId,
    staleTime: 60_000,
    retry: false,
  });
  const categorySuggestions = categoriesQuery.data?.supported
    ? categoriesQuery.data.categories
    : [];

  const unsupportedClient = useUnsupportedClient(clients, effectiveClientId);
  const renameUnsupported = useUnsupportedClient(clients, effectiveClientId, "supports_rename");
  // Choosing a folder name turns delete-files off, as only-new-files does:
  // both versions share the folder.
  const setFolderName = (v: FolderNameValue) =>
    setDelivery((d) => ({ ...d, ...v, replaceDeleteData: v.folderNameMode === "default" && d.replaceDeleteData }));

  const episodic = !!match?.supports_episode_filter;
  // Hidden (and sent as default) for per-episode trackers and notify-only topics.
  const folderNameHidden = episodic || delivery.notifyOnly;
  const folderNameSet = !folderNameHidden && delivery.folderNameMode !== "default";
  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onSubmit({
      url: effectiveUrl,
      displayName,
      quality,
      startSeason,
      startEpisode,
      clientId: delivery.clientId,
      notifierId: delivery.notifierId,
      downloadDir: delivery.downloadDir,
      category: delivery.category,
      // Hidden for per-episode trackers and notify-only topics. A new
      // notify-only topic must not store a seeded default nobody saw; an
      // edited one keeps the stored value the user saw before switching.
      replaceOnUpdate: !episodic && !(delivery.notifyOnly && !isEdit) && delivery.replaceOnUpdate,
      replaceDeleteData: delivery.replaceDeleteData && !delivery.onlyNewFiles && !folderNameSet,
      notifyOnly: delivery.notifyOnly,
      notifyOnlyAnnounceCurrent: delivery.notifyOnlyAnnounceCurrent,
      // Hidden for per-episode trackers; do not save state the user cannot see.
      addPausedOnUpdate: !episodic && delivery.addPausedOnUpdate,
      onlyNewFiles: !episodic && delivery.onlyNewFiles,
      checkIntervalSec: delivery.checkIntervalSec,
      checkIntervalChosen: intervalOwned.current,
      // Hidden for per-episode trackers and notify-only topics.
      folderNameMode: folderNameHidden ? "default" : delivery.folderNameMode,
      folderName: delivery.folderName,
      // A feed tracker has no title to follow (the toggle is hidden for one).
      followTrackerTitle: titleFollowSupported && followTrackerTitle,
    });
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-4 p-6">
      <h3 className="text-base font-semibold">{heading}</h3>

      <div className="space-y-1.5">
        <Label htmlFor="url">URL or magnet link</Label>
        {isEdit ? (
          <Input id="url" value={url} readOnly disabled className="font-mono text-xs" />
        ) : (
          <Input
            id="url"
            required
            value={addUrl}
            onChange={(e) => setAddUrl(e.target.value)}
            placeholder="magnet:?xt=urn:btih:... or https://tracker.example.com/.../file.torrent"
          />
        )}
        {matchPending && !isEdit && (
          <p className="flex items-center gap-1.5 text-xs text-muted-foreground">
            <Loader2 className="size-3 animate-spin" />
            Identifying tracker…
          </p>
        )}
        {match && !isEdit && (
          <p className="text-xs text-success">
            ✓ Detected: <span className="font-medium">{match.display_name}</span>
          </p>
        )}
        {matchError && <p className="text-xs text-muted-foreground">{matchError}</p>}
      </div>

      {!isEdit && <TopicPreviewCard preview={preview} pending={previewPending} />}

      <div className="space-y-1.5">
        <Label htmlFor="display">Display name (optional)</Label>
        <Input
          id="display"
          value={displayName}
          onChange={(e) => {
            setDisplayName(e.target.value);
            nameAutoFilled.current = false;
            // In add mode a typed name turns the toggle off once. In edit mode
            // the same rule is derived above, so a reverted edit restores the
            // stored choice instead of losing it.
            if (!isEdit && e.target.value !== initial.displayName) {
              followOwned.current = true;
              setDelivery((d) => ({ ...d, followTrackerTitle: false }));
            }
          }}
          placeholder="Leave blank to auto-detect"
        />
        {titleFollowSupported && (
          <TitleSyncToggle
            checked={followTrackerTitle}
            disabled={nameEdited}
            onChange={(next) => {
              followOwned.current = true;
              setDelivery((d) => ({ ...d, followTrackerTitle: next }));
            }}
          />
        )}
      </div>

      {match?.qualities && match.qualities.length > 0 && (
        <div className="space-y-1.5">
          <Label htmlFor="quality">Quality</Label>
          <select
            id="quality"
            value={quality}
            onChange={(e) => setQuality(e.target.value)}
            className={SELECT_CLASS}
          >
            {match.qualities.map((q) => (
              <option key={q} value={q}>
                {q}
              </option>
            ))}
          </select>
          <p className="text-xs text-muted-foreground">
            Marauder will pick this quality variant when the tracker offers more
            than one.
          </p>
        </div>
      )}

      {match?.supports_episode_filter && (
        <SeasonEpisodePicker
          catalogReady={catalogReady}
          seasons={seasons}
          selectedSeasonEpisodes={selectedSeasonEpisodes}
          startSeason={startSeason}
          startEpisode={startEpisode}
          onSeasonChange={(v) => {
            setStartSeason(v);
            setStartEpisode("");
          }}
          onEpisodeChange={setStartEpisode}
        />
      )}

      {match?.requires_credentials && !hasCredential && (
        <div className="rounded-md border border-warning/40 bg-warning/10 px-3 py-2 text-xs text-warning">
          This tracker requires login credentials.{" "}
          <a
            href="/accounts"
            className="font-semibold underline-offset-4 hover:underline"
          >
            Add a {match.display_name} account →
          </a>
        </div>
      )}

      {match?.credentials_optional && !hasCredential && (
        <div className="rounded-md border border-border bg-muted/50 px-3 py-2 text-xs text-muted-foreground">
          Works without an account. Optionally{" "}
          <a
            href="/accounts"
            className="font-semibold underline-offset-4 hover:underline"
          >
            add a {match.display_name} account →
          </a>{" "}
          to enable .torrent downloads.
        </div>
      )}

      {(match?.requires_credentials || match?.credentials_optional) &&
        hasCredential && (
          <div className="rounded-md border border-success/40 bg-success/10 px-3 py-2 text-xs text-success">
            ✓ Using your {match.display_name} account.
          </div>
        )}

      <div className="space-y-2 rounded-md border border-border/60 bg-muted/20 p-3">
        <label className="flex items-center gap-2 text-sm font-medium text-foreground">
          <input
            type="checkbox"
            checked={delivery.notifyOnly}
            onChange={(e) =>
              setDelivery((d) => ({ ...d, notifyOnly: e.target.checked }))
            }
          />
          <span>{t("topics.notifyOnly.label")}</span>
        </label>
        <p className="text-xs text-muted-foreground">
          {t("topics.notifyOnly.help")}
        </p>
        {delivery.notifyOnly && (
          <label className="flex items-center gap-2 pt-1 text-sm">
            <input
              type="checkbox"
              checked={delivery.notifyOnlyAnnounceCurrent}
              onChange={(e) =>
                setDelivery((d) => ({
                  ...d,
                  notifyOnlyAnnounceCurrent: e.target.checked,
                }))
              }
            />
            <span>{t("topics.notifyOnly.announceCurrent")}</span>
          </label>
        )}
      </div>

      {delivery.notifyOnly && notifiersLoaded && willBeSilent && (
        <p className="rounded-md border border-amber-500/30 bg-amber-500/10 px-3 py-2 text-xs text-amber-700 dark:text-amber-400">
          {t("topics.notifyOnly.silentWarning")}
        </p>
      )}

      {isEdit && initial.notifyOnly && !delivery.notifyOnly && (
        <p className="rounded-md border border-border/60 bg-muted/20 px-3 py-2 text-xs text-muted-foreground">
          {t("topics.notifyOnly.toggleBackNotice")}
        </p>
      )}

      {!delivery.notifyOnly && (
        <>
          <div className="space-y-1.5">
            <Label htmlFor="client">Client (optional)</Label>
            <select
              id="client"
              value={delivery.clientId}
              onChange={(e) => setDelivery((d) => ({ ...d, clientId: e.target.value }))}
              className={SELECT_CLASS}
            >
              <option value="">Use default client</option>
              {clients.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.display_name}
                </option>
              ))}
            </select>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-1.5">
              <Label htmlFor="download-dir">Download folder (optional)</Label>
              <Input
                id="download-dir"
                value={delivery.downloadDir}
                onChange={(e) =>
                  setDelivery((d) => ({ ...d, downloadDir: e.target.value }))
                }
                placeholder="/downloads/tv"
              />
              <p className="text-xs text-muted-foreground">
                Full path; overrides the client folder and category below.
              </p>
            </div>
            <CategoryField
              value={delivery.category}
              onChange={(v) => setDelivery((d) => ({ ...d, category: v }))}
              suggestions={categorySuggestions}
            />
          </div>

          {!episodic && (
            <UpdatePolicyFields
              value={{
                replaceOnUpdate: delivery.replaceOnUpdate,
                replaceDeleteData: delivery.replaceDeleteData,
                addPausedOnUpdate: delivery.addPausedOnUpdate,
                onlyNewFiles: delivery.onlyNewFiles,
              }}
              onChange={(v) => {
                replaceOwned.current = true;
                setDelivery((d) => ({ ...d, ...v }));
              }}
              episodic={episodic}
              unsupportedClient={unsupportedClient}
              folderNameSet={folderNameSet}
            />
          )}
          {!episodic && (
            <FolderNameFields
              value={{ folderNameMode: delivery.folderNameMode, folderName: delivery.folderName }}
              onChange={setFolderName}
              unsupportedClient={renameUnsupported}
            />
          )}
        </>
      )}

      <NotifierSelect
        value={delivery.notifierId}
        onChange={(v) => setDelivery((d) => ({ ...d, notifierId: v }))}
      />

      <CheckIntervalSelect
        value={delivery.checkIntervalSec}
        onChange={(v) => {
          intervalOwned.current = true;
          setDelivery((d) => ({ ...d, checkIntervalSec: v }));
        }}
      />

      {renderExtra?.(delivery.clientId)}

      {error && (
        <div className="rounded-md border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive">
          {error}
        </div>
      )}
      <div className="flex justify-end gap-2">
        <Button type="button" variant="outline" onClick={onClose}>
          Cancel
        </Button>
        <Button type="submit" disabled={isPending}>
          {isPending && <Loader2 className="size-4 animate-spin" />}
          {submitLabel}
        </Button>
      </div>
    </form>
  );
}
