import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { useT } from "@/i18n";
import { api, type SonarrLink, type Topic } from "@/lib/api";
import { QK } from "@/lib/queryKeys";
import { Button } from "@/components/ui/button";
import { SonarrLoadFailed } from "./SonarrLoadFailed";
import { SonarrRecheck } from "./SonarrRecheck";
import { SonarrSeriesPicker, seriesLabel, type SonarrChoice } from "./SonarrSeriesPicker";
import { SonarrTitlePreview } from "./SonarrTitlePreview";
import { SonarrTitleToggle } from "./SonarrTitleToggle";
import { useSonarrCleanupText } from "./useSonarrCleanupText";
import { useSonarrLibraries } from "./useSonarrLibraries";

interface SonarrLinkSectionProps {
  topic: Topic;
  // The client picked in the form; "" means the user's default client.
  clientId: string;
}

// The list's link, unless it is about another series than the one on screen:
// after a change here, the list is old for a moment.
function sameSeries(
  live: SonarrLink | null | undefined,
  shown: SonarrLink | null,
): SonarrLink | null {
  const same =
    live?.InstanceID === shown?.InstanceID && live?.Series.TVDBID === shown?.Series.TVDBID;
  return same ? (live ?? null) : null;
}

// The Sonarr series of an existing topic: choose, correct or remove it, and
// see the name a download would get. It saves on its own, because the link is
// not part of the topic's own settings.
export function SonarrLinkSection({ topic, clientId }: SonarrLinkSectionProps) {
  const t = useT();
  const queryClient = useQueryClient();
  const { libraries, failed, retry } = useSonarrLibraries();
  // What the server has; the topic is a snapshot from when the card opened.
  const [link, setLink] = useState<SonarrLink | null>(topic.SonarrLink ?? null);
  // The cleanup works while the card is open, so its notice comes from the list
  // that the Topics page keeps fresh. This only reads that list.
  const { data: live } = useQuery({
    queryKey: QK.topics,
    queryFn: () => api.get<{ topics: Topic[] | null }>("/topics"),
    enabled: false,
    select: (list) => list.topics?.find((item) => item.ID === topic.ID),
  });
  const cleanupLink = live ? sameSeries(live.SonarrLink, link) : link;
  const cleanup = useSonarrCleanupText(cleanupLink, (live ?? topic).Status);
  const [choosing, setChoosing] = useState(false);
  const [choice, setChoice] = useState<SonarrChoice | null>(null);

  const save = useMutation({
    mutationFn: async (next: SonarrLink | null) => {
      if (!next) return api.removeTopicSonarr(topic.ID);
      return api.updateTopicSonarr(topic.ID, {
        instance_id: next.InstanceID,
        tvdb_id: next.Series.TVDBID,
        normalize_title: next.NormalizeTitle,
      });
    },
    onSuccess: (_, next) => {
      setLink(next);
      setChoosing(false);
      setChoice(null);
      // The status says whether Sonarr is still asked about the downloads.
      void queryClient.invalidateQueries({ queryKey: QK.topicStatus(topic.ID) });
      return queryClient.invalidateQueries({ queryKey: QK.topics });
    },
  });

  if (!link && !failed && libraries.length === 0) return null;

  const saveChoice = ({ instanceId, series }: SonarrChoice) =>
    save.mutate({
      InstanceID: instanceId,
      Series: {
        ID: 0,
        TVDBID: series.tvdb_id,
        Title: series.title,
        Year: series.year,
        Type: series.type,
      },
      NormalizeTitle: link?.NormalizeTitle ?? false,
    });
  const shown = choosing
    ? choice && { instanceId: choice.instanceId, tvdbId: choice.series.tvdb_id }
    : link && { instanceId: link.InstanceID, tvdbId: link.Series.TVDBID };

  return (
    <section className="space-y-3 rounded-md border border-border/60 p-3" aria-label="Sonarr">
      {cleanup && (
        <p role="status" className="rounded-md border border-warning/30 bg-warning/10 p-2 text-xs">
          {cleanup} {cleanupLink?.CleanupAfter && t("topics.sonarr.cleanupKeep")}
        </p>
      )}
      {choosing ? (
        <SonarrSeriesPicker
          libraries={libraries}
          value={choice}
          onChange={setChoice}
          emptyLabel={t("topics.sonarrSeries.choose")}
        />
      ) : (
        <p className="text-sm">
          <span className="font-medium">{t("topics.sonarrSeries.label")}: </span>
          {link
            ? seriesLabel({ title: link.Series.Title, year: link.Series.Year })
            : t("topics.sonarrSeries.none")}
        </p>
      )}

      <div className="flex flex-wrap gap-2">
        {choosing ? (
          <>
            <Button
              type="button"
              size="sm"
              disabled={!choice || save.isPending}
              onClick={() => choice && saveChoice(choice)}
            >
              {t("topics.sonarrSeries.save")}
            </Button>
            <Button type="button" size="sm" variant="outline" onClick={() => setChoosing(false)}>
              {t("topics.sonarrSeries.cancel")}
            </Button>
          </>
        ) : (
          <>
            {libraries.length > 0 && (
              <Button type="button" size="sm" variant="outline" onClick={() => setChoosing(true)}>
                {t(link ? "topics.sonarrSeries.change" : "topics.sonarrSeries.choose")}
              </Button>
            )}
            {link && (
              <Button
                type="button"
                size="sm"
                variant="outline"
                disabled={save.isPending}
                onClick={() => save.mutate(null)}
              >
                {t("topics.sonarrSeries.remove")}
              </Button>
            )}
          </>
        )}
      </div>
      {failed && libraries.length === 0 && <SonarrLoadFailed onRetry={retry} />}
      {save.isError && (
        <p role="alert" className="text-xs text-destructive">
          {t("topics.sonarrSeries.failed")}
        </p>
      )}

      {link && !choosing && (
        <SonarrTitleToggle
          key={`${link.InstanceID}:${link.Series.TVDBID}`}
          topicId={topic.ID}
          clientId={clientId}
          link={link}
          // The link may have changed while this was being saved.
          onSaved={(on) =>
            setLink((now) =>
              now?.InstanceID === link.InstanceID && now.Series.TVDBID === link.Series.TVDBID
                ? { ...now, NormalizeTitle: on }
                : now,
            )
          }
        />
      )}
      {link && !choosing && <SonarrRecheck topicId={topic.ID} />}
      {(link || choosing) && (
        <p className="text-xs text-muted-foreground">{t("topics.sonarrSeries.categoryHint")}</p>
      )}
      {shown && (
        <SonarrTitlePreview
          topicId={topic.ID}
          instanceId={shown.instanceId}
          tvdbId={shown.tvdbId}
        />
      )}
    </section>
  );
}
