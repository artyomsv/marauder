import { Tv } from "lucide-react";

import { Badge } from "@/components/ui/badge";
import { useT } from "@/i18n";
import type { Topic } from "@/lib/api";

/**
 * Shows a "Sonarr" badge for topics auto-imported by the Sonarr integration
 * (marked with extra.source === "sonarr") and for topics linked to a Sonarr
 * series, whose title it then carries. Renders nothing for other topics.
 * Mirrors ClientBadge / NotifierBadge.
 */
export function SonarrBadge({ topic }: { topic: Topic }) {
  const t = useT();
  const series = topic.SonarrLink?.Series;
  if (topic.Extra?.source !== "sonarr" && !series) return null;
  return (
    <Badge
      variant="secondary"
      className="max-w-64 shrink-0 gap-1 font-normal"
      title={series ? t("topics.sonarr.linked", { series: series.Title }) : undefined}
    >
      <Tv className="size-3 shrink-0" />
      <span className="truncate">{series ? `Sonarr: ${series.Title}` : "Sonarr"}</span>
    </Badge>
  );
}
