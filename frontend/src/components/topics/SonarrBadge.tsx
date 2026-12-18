import { Clock, Tv } from "lucide-react";

import { Badge } from "@/components/ui/badge";
import { useT } from "@/i18n";
import type { Topic } from "@/lib/api";
import { cn } from "@/lib/utils";
import { useSonarrCleanupText } from "./useSonarrCleanupText";

/**
 * Shows a "Sonarr" badge for topics auto-imported by the Sonarr integration
 * (marked with extra.source === "sonarr") and for topics linked to a Sonarr
 * series, whose title it then carries. It warns when that series left Sonarr
 * and the topic is going to be cleaned up. Renders nothing for other topics.
 * Mirrors ClientBadge / NotifierBadge.
 */
export function SonarrBadge({ topic }: { topic: Topic }) {
  const t = useT();
  const series = topic.SonarrLink?.Series;
  const cleanup = useSonarrCleanupText(topic.SonarrLink, topic.Status);
  const Icon = cleanup ? Clock : Tv;
  if (topic.Extra?.source !== "sonarr" && !series) return null;
  return (
    <Badge
      variant={cleanup ? "warning" : "secondary"}
      className={cn("max-w-64 shrink-0 gap-1 font-normal", cleanup && "text-warning")}
      title={cleanup ?? (series ? t("topics.sonarr.linked", { series: series.Title }) : undefined)}
    >
      <Icon className="size-3 shrink-0" />
      <span className="truncate">{series ? `Sonarr: ${series.Title}` : "Sonarr"}</span>
    </Badge>
  );
}
