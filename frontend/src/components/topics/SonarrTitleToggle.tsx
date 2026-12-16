import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";

import { useT } from "@/i18n";
import { api, type SonarrLink } from "@/lib/api";
import { QK } from "@/lib/queryKeys";
import { useTitleUnsupportedClient } from "./useTitleUnsupportedClient";

interface SonarrTitleToggleProps {
  topicId: string;
  // The client picked in the form; "" means the user's default client.
  clientId: string;
  link: SonarrLink;
  onSaved?: (value: boolean) => void;
}

// Whether the topic's torrents get a name Sonarr can read. It has its own
// endpoint because it belongs to the series link, not to the topic, so it saves
// on change instead of with the form around it.
export function SonarrTitleToggle({ topicId, clientId, link, onSaved }: SonarrTitleToggleProps) {
  const t = useT();
  const queryClient = useQueryClient();
  const unsupported = useTitleUnsupportedClient(clientId);
  // What the server has. The edit card holds a snapshot of the topic, so link
  // does not change after a save; a failed save must fall back to the last
  // saved choice, not to the one from when the card opened.
  const [stored, setStored] = useState(link.NormalizeTitle);
  const save = useMutation({
    mutationFn: (value: boolean) => api.updateTopicSonarr(topicId, { normalize_title: value }),
    onSuccess: (_, value) => {
      setStored(value);
      onSaved?.(value);
      return queryClient.invalidateQueries({ queryKey: QK.topics });
    },
  });

  return (
    <div className="space-y-1">
      <label className="flex items-center gap-2 text-sm font-medium text-foreground">
        <input
          type="checkbox"
          checked={save.isPending ? save.variables : stored}
          // A stored "on" can still be turned off on a client without support.
          disabled={save.isPending || (unsupported !== null && !stored)}
          onChange={(e) => save.mutate(e.target.checked)}
        />
        <span>{t("topics.sonarrTitle.label", { series: link.Series.Title })}</span>
      </label>
      <p className="pl-6 text-xs text-muted-foreground">
        {unsupported
          ? t("topics.sonarrTitle.unsupported", { client: unsupported })
          : t("topics.sonarrTitle.help")}
      </p>
      {save.isError && (
        <p role="alert" className="pl-6 text-xs text-destructive">
          {t("topics.sonarrTitle.failed")}
        </p>
      )}
    </div>
  );
}
