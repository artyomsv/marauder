import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";

import { Label } from "@/components/ui/label";
import { useT } from "@/i18n";
import { api, type SonarrLink } from "@/lib/api";
import { QK } from "@/lib/queryKeys";
import { SELECT_CLASS } from "./SeasonEpisodePicker";

interface SonarrTitleSelectProps {
  topicId: string;
  link: SonarrLink;
}

// The topic's own choice about naming its torrents for Sonarr. It has its own
// endpoint because it belongs to the series link, not to the topic, so it saves
// on change instead of with the form above it.
export function SonarrTitleSelect({ topicId, link }: SonarrTitleSelectProps) {
  const t = useT();
  const queryClient = useQueryClient();
  // What the server has. The edit card holds a snapshot of the topic, so link
  // does not change after a save; a failed save must fall back to the last
  // saved choice, not to the one from when the card opened.
  const [stored, setStored] = useState(link.NormalizeTitle ?? null);
  const save = useMutation({
    mutationFn: (value: boolean | null) => api.updateTopicSonarr(topicId, { normalize_title: value }),
    onSuccess: (_, value) => {
      setStored(value);
      return queryClient.invalidateQueries({ queryKey: QK.topics });
    },
  });
  const value = save.isPending ? save.variables : stored;

  return (
    <div className="space-y-1.5 border-t border-border/50 p-5">
      <Label htmlFor="sonarr-title">
        {t("topics.sonarrTitle.label", { series: link.Series.Title })}
      </Label>
      <select
        id="sonarr-title"
        value={value === null ? "inherit" : String(value)}
        disabled={save.isPending}
        onChange={(e) =>
          save.mutate(e.target.value === "inherit" ? null : e.target.value === "true")
        }
        className={SELECT_CLASS}
      >
        <option value="inherit">{t("topics.sonarrTitle.inherit")}</option>
        <option value="true">{t("topics.sonarrTitle.on")}</option>
        <option value="false">{t("topics.sonarrTitle.off")}</option>
      </select>
      <p className="text-xs text-muted-foreground">{t("topics.sonarrTitle.help")}</p>
      {save.isError && (
        <p role="alert" className="text-xs text-destructive">
          {t("topics.sonarrTitle.failed")}
        </p>
      )}
    </div>
  );
}
