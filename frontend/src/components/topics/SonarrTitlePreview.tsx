import { useQuery } from "@tanstack/react-query";

import { useT } from "@/i18n";
import { api, type SonarrTitleProposal } from "@/lib/api";
import { QK } from "@/lib/queryKeys";
import { seriesLabel } from "./SonarrSeriesPicker";

interface SonarrTitlePreviewProps {
  topicId: string;
  instanceId: string;
  tvdbId: number;
}

// What a delivery of the topic would be called with this series. It shows the
// proposal also while the setting is off, so the user can look before turning
// it on.
export function SonarrTitlePreview({ topicId, instanceId, tvdbId }: SonarrTitlePreviewProps) {
  const t = useT();
  const { data, isPending, isError } = useQuery({
    queryKey: QK.sonarrPreview(topicId, instanceId, tvdbId),
    queryFn: () =>
      api.get<SonarrTitleProposal>(
        `/topics/${topicId}/sonarr/preview?instance_id=${instanceId}&tvdb_id=${tvdbId}`,
      ),
    staleTime: 60_000,
    retry: false,
  });

  if (isPending) {
    return <p className="text-xs text-muted-foreground">{t("topics.sonarrPreview.loading")}</p>;
  }
  if (isError) {
    return <p className="text-xs text-destructive">{t("topics.sonarrPreview.failed")}</p>;
  }
  const rows: [string, string][] = [
    ["topic", data.topic_title],
    ["title", data.title || t("topics.sonarrPreview.unchanged")],
    ["series", seriesLabel(data.series)],
    ["episodes", data.numbering || t("topics.sonarrPreview.unclear")],
    ...(data.title
      ? [["formats", data.custom_formats.join(", ") || t("topics.sonarrPreview.noFormats")] as [string, string]]
      : []),
    ["mode", t(`topics.sonarrPreview.mode.${data.series.type}`)],
  ];
  const notes = [
    !data.title && t(`topics.sonarrPreview.result.${data.result}`),
    data.lost_formats.length > 0 &&
      `${t("topics.sonarrPreview.lostFormats")} ${data.lost_formats.join(", ")}`,
    data.gaps && t("topics.sonarrPreview.gaps"),
    !data.files_known && t("topics.sonarrPreview.noFiles"),
  ].filter((note) => note !== false);

  return (
    <div className="space-y-2 rounded-md border border-border/60 bg-muted/20 p-3 text-xs">
      <p className="font-medium text-foreground">{t("topics.sonarrPreview.heading")}</p>
      <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1">
        {rows.map(([key, value]) => (
          <div key={key} className="contents">
            <dt className="text-muted-foreground">{t(`topics.sonarrPreview.${key}`)}</dt>
            <dd className="min-w-0 break-words text-foreground">{value}</dd>
          </div>
        ))}
      </dl>
      <p className="text-muted-foreground">{t("topics.sonarrPreview.basis")}</p>
      {notes.map((note) => (
        <p key={note} className="text-warning">
          {note}
        </p>
      ))}
    </div>
  );
}
