import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { motion } from "framer-motion";

import { api, type Topic } from "@/lib/api";
import { Card } from "@/components/ui/card";
import { DEFAULT_CHECK_INTERVAL_SEC } from "@/lib/check-interval";
import { SonarrTitleToggle } from "./SonarrTitleToggle";
import { TopicForm, type TopicFormValues } from "./TopicForm";

interface EditTopicCardProps {
  topic: Topic;
  onClose: () => void;
  onSaved: () => void;
}

// Build the form's initial values from an existing topic. The capability
// fields live in the (PascalCase-serialized) topic's lowercase Extra blob;
// client_id / download_dir / category are top-level PascalCase fields.
function initialFrom(topic: Topic): TopicFormValues {
  const extra = topic.Extra ?? {};
  const season = extra.start_season;
  const episode = extra.start_episode;
  return {
    url: topic.URL,
    displayName: topic.DisplayName ?? "",
    quality: extra.quality ?? "",
    startSeason: season != null ? String(season) : "",
    startEpisode: episode != null ? String(episode) : "",
    clientId: topic.ClientID ?? "",
    notifierId: topic.NotifierID ?? "",
    downloadDir: topic.DownloadDir ?? "",
    category: topic.Category ?? "",
    replaceOnUpdate: topic.ReplaceOnUpdate ?? false,
    replaceDeleteData: topic.ReplaceDeleteData ?? true,
    notifyOnly: topic.NotifyOnly ?? false,
    notifyOnlyAnnounceCurrent: topic.NotifyOnlyAnnounceCurrent ?? false,
    addPausedOnUpdate: topic.AddPausedOnUpdate ?? false,
    onlyNewFiles: topic.OnlyNewFiles ?? false,
    checkIntervalSec: topic.CheckIntervalSec || DEFAULT_CHECK_INTERVAL_SEC,
    folderNameMode: topic.FolderNameMode || "default",
    folderName: topic.FolderName ?? "",
    followTrackerTitle: topic.FollowTrackerTitle ?? false,
  };
}

// Card wrapping the shared TopicForm for editing an existing topic via
// PUT /topics/{id}. URL/tracker are immutable (shown read-only by the
// form). Owns the update mutation; the form owns the field state.
export function EditTopicCard({ topic, onClose, onSaved }: EditTopicCardProps) {
  const [error, setError] = useState<string | null>(null);

  const update = useMutation({
    mutationFn: (v: TopicFormValues) =>
      api.updateTopic(topic.ID, {
        // Sent only when edited: a stale name is not a rename (the store would
        // read one and disable following, and revert a tracker title update
        // that landed while the form was open), and a stale flag would restore
        // one a concurrent rename just cleared.
        display_name: v.displayName !== topic.DisplayName ? v.displayName : undefined,
        client_id: v.clientId || null,
        notifier_id: v.notifierId || null,
        // Backend Update overwrites DownloadDir/Category as plain strings,
        // so send the raw values — "" unambiguously clears the column,
        // matching the always-overwrite semantics.
        download_dir: v.downloadDir,
        category: v.category,
        replace_on_update: v.replaceOnUpdate,
        replace_delete_data: v.replaceDeleteData,
        notify_only: v.notifyOnly,
        notify_only_announce_current: v.notifyOnlyAnnounceCurrent,
        add_paused_on_update: v.addPausedOnUpdate,
        only_new_files: v.onlyNewFiles,
        check_interval_sec: v.checkIntervalSec,
        folder_name_mode: v.folderNameMode,
        folder_name: v.folderName,
        follow_tracker_title:
          v.followTrackerTitle !== topic.FollowTrackerTitle ? v.followTrackerTitle : undefined,
        quality: v.quality || undefined,
        start_season: v.startSeason ? parseInt(v.startSeason, 10) : undefined,
        start_episode: v.startEpisode ? parseInt(v.startEpisode, 10) : undefined,
      }),
    onSuccess: () => onSaved(),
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
        <TopicForm
          mode="edit"
          heading="Edit topic"
          submitLabel="Save changes"
          initial={initialFrom(topic)}
          isPending={update.isPending}
          error={error}
          onClose={onClose}
          onSubmit={(v) => {
            setError(null);
            update.mutate(v);
          }}
          renderExtra={(clientId) =>
            topic.SonarrLink && (
              <SonarrTitleToggle topicId={topic.ID} clientId={clientId} link={topic.SonarrLink} />
            )
          }
        />
      </Card>
    </motion.div>
  );
}
