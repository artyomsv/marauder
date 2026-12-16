import { useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { motion } from "framer-motion";

import { api, type Topic } from "@/lib/api";
import { QK } from "@/lib/queryKeys";
import { useT } from "@/i18n";
import { cn } from "@/lib/utils";
import { Card } from "@/components/ui/card";
import { SonarrNewTopicFields, type NewTopicSonarr } from "./SonarrNewTopicFields";
import { TopicForm, type TopicFormValues } from "./TopicForm";
import { TrackerSearch } from "./TrackerSearch";
import { DEFAULT_CHECK_INTERVAL_SEC } from "@/lib/check-interval";

interface AddTopicCardProps {
  onClose: () => void;
  onCreated: () => void;
}

const EMPTY: TopicFormValues = {
  url: "",
  displayName: "",
  quality: "",
  startSeason: "",
  startEpisode: "",
  clientId: "",
  notifierId: "",
  downloadDir: "",
  category: "",
  // Default to the historical behaviour: keep every version. Delete-data is the
  // default once replace is enabled, matching the backend column default.
  replaceOnUpdate: false,
  replaceDeleteData: true,
  // Default to today's behaviour: download automatically. The announce-current
  // sub-option stays off so adding a topic is silent.
  notifyOnly: false,
  notifyOnlyAnnounceCurrent: false,
  addPausedOnUpdate: false,
  onlyNewFiles: false,
  checkIntervalSec: DEFAULT_CHECK_INTERVAL_SEC,
  folderNameMode: "default",
  folderName: "",
  // Seeded from the instance default by the query below; false until (and
  // unless) that answers, so a create fired before it lands stores the
  // built-in default rather than opting the topic in by accident.
  followTrackerTitle: false,
};

const NO_SERIES: NewTopicSonarr = { choice: null, normalizeTitle: false };

type AddMode = "url" | "search";

interface ModeTabProps {
  active: boolean;
  onClick: () => void;
  children: React.ReactNode;
}

function ModeTab({ active, onClick, children }: ModeTabProps) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        "rounded-md px-3 py-1.5 text-xs font-medium transition-colors",
        active
          ? "bg-muted text-foreground"
          : "text-muted-foreground hover:text-foreground",
      )}
    >
      {children}
    </button>
  );
}

// Card wrapping the shared TopicForm for creating a new topic via
// POST /topics. Owns the create mutation and the URL/search mode toggle
// (issue #129); the form owns the field state. A picked search result
// remounts TopicForm via key with the URL prefilled, so the existing
// debounced match/preview flow fires as if the URL was pasted.
export function AddTopicCard({ onClose, onCreated }: AddTopicCardProps) {
  const t = useT();
  const [error, setError] = useState<string | null>(null);
  const [mode, setMode] = useState<AddMode>("url");
  const [prefillUrl, setPrefillUrl] = useState("");
  const [sonarr, setSonarr] = useState<NewTopicSonarr>(NO_SERIES);

  // The instance default seeds the follow-the-tracker-title toggle, so a
  // fresh topic starts where the admin configured it unless the user says
  // otherwise. Fail-open: an unreadable setting leaves the toggle off.
  const settings = useQuery({
    queryKey: QK.settings,
    queryFn: () => api.getSettings(),
    staleTime: 60_000,
    retry: false,
  });

  const create = useMutation({
    mutationFn: (v: TopicFormValues) =>
      api.post<Topic>("/topics", {
        url: v.url,
        display_name: v.displayName || undefined,
        quality: v.quality || undefined,
        start_season: v.startSeason ? parseInt(v.startSeason, 10) : undefined,
        start_episode: v.startEpisode ? parseInt(v.startEpisode, 10) : undefined,
        client_id: v.clientId || undefined,
        notifier_id: v.notifierId || undefined,
        download_dir: v.downloadDir || undefined,
        category: v.category || undefined,
        replace_on_update: v.replaceOnUpdate,
        replace_delete_data: v.replaceDeleteData,
        notify_only: v.notifyOnly,
        notify_only_announce_current: v.notifyOnlyAnnounceCurrent,
        add_paused_on_update: v.addPausedOnUpdate,
        only_new_files: v.onlyNewFiles,
        check_interval_sec: intervalToSend(v, settings.isSuccess),
        folder_name_mode: v.folderNameMode,
        folder_name: v.folderNameMode === "custom" ? v.folderName : undefined,
        follow_tracker_title: v.followTrackerTitle,
        sonarr: sonarr.choice
          ? {
              instance_id: sonarr.choice.instanceId,
              tvdb_id: sonarr.choice.series.tvdb_id,
              normalize_title: sonarr.normalizeTitle,
            }
          : undefined,
      }),
    onSuccess: () => onCreated(),
    onError: (err) => setError(err instanceof Error ? err.message : "Failed"),
  });

  return (
    <motion.div
      initial={{ opacity: 0, y: -8, height: 0 }}
      animate={{ opacity: 1, y: 0, height: "auto" }}
      exit={{ opacity: 0, y: -8, height: 0 }}
      transition={{ duration: 0.2 }}
    >
      <Card className="overflow-hidden">
        <div className="flex gap-1 px-6 pt-4">
          <ModeTab active={mode === "url"} onClick={() => setMode("url")}>
            {t("topics.search.byUrl")}
          </ModeTab>
          <ModeTab active={mode === "search"} onClick={() => setMode("search")}>
            {t("topics.search.tab")}
          </ModeTab>
        </div>
        {/* Both panes stay mounted; tabs only toggle the `hidden` attribute.
            Unmounting TopicForm on a tab peek would silently discard any
            half-filled fields (URL, quality, client, …). The key-remount
            still fires when a search result is picked — that reset is
            intentional (the user chose a new URL). */}
        <div hidden={mode !== "search"} className="p-6 pt-4">
          <TrackerSearch
            onSelect={(url) => {
              setPrefillUrl(url);
              // Another release, so the series chosen for the last one is void.
              setSonarr(NO_SERIES);
              setMode("url");
            }}
          />
        </div>
        <div hidden={mode === "search"}>
          <TopicForm
            key={prefillUrl} /* remount when a search result is picked */
            mode="add"
            heading="Add a new topic"
            submitLabel="Add topic"
            initial={{
              ...EMPTY,
              url: prefillUrl,
              followTrackerTitle: settings.data?.default_follow_tracker_title ?? false,
              replaceOnUpdate: settings.data?.default_replace_on_update ?? EMPTY.replaceOnUpdate,
              replaceDeleteData: settings.data?.default_replace_delete_data ?? EMPTY.replaceDeleteData,
              checkIntervalSec: settings.data?.default_check_interval_sec ?? EMPTY.checkIntervalSec,
            }}
            isPending={create.isPending}
            error={error}
            onClose={onClose}
            onSubmit={(v) => {
              setError(null);
              create.mutate(v);
            }}
            renderExtra={(clientId) => (
              <SonarrNewTopicFields value={sonarr} onChange={setSonarr} clientId={clientId} />
            )}
          />
        </div>
      </Card>
    </motion.div>
  );
}

// Until the instance settings load, the form shows the built-in 15 min as a
// placeholder, not the admin's default. An untouched placeholder is omitted so
// the server applies the real default (issue #250). A value the user picked
// is sent even when it equals the placeholder: the decision rests on the
// form's own "chosen" flag, never on the number.
function intervalToSend(v: TopicFormValues, settingsKnown: boolean): number | undefined {
  if (settingsKnown || v.checkIntervalChosen) return v.checkIntervalSec;
  return undefined;
}
