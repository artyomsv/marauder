import { Tv } from "lucide-react";

import { useT } from "@/i18n";
import { type DeliveryStatus } from "@/lib/api";
import { cn } from "@/lib/utils";

interface ImportResultsProps {
  // Per-episode deliveries: each one counts.
  episodes: DeliveryStatus[];
  // Versions of one torrent: only the newest counts, the others are replaced.
  releases: DeliveryStatus[];
}

// What Sonarr did with the topic's downloads. For a series with a torrent per
// episode only the problems are shown, or every old episode would add a line.
export function ImportResults({ episodes, releases }: ImportResultsProps) {
  const t = useT();
  const newest = releases.reduce<DeliveryStatus | null>(
    (a, b) => (a && a.delivered_at >= b.delivered_at ? a : b),
    null,
  );
  const shown = [
    ...episodes.filter((d) => d.import_state === "blocked"),
    ...(newest?.import_state ? [newest] : []),
  ];
  return shown.map((d) => (
    <p
      key={d.infohash}
      className={cn(
        "flex items-start gap-1 text-xs",
        d.import_state === "blocked" ? "text-warning" : "text-muted-foreground",
      )}
    >
      <Tv className="mt-0.5 size-3 shrink-0" />
      <span className="min-w-0 break-words">
        {t(`topics.import.${d.import_state}`, {
          label: d.label,
          detail: d.import_detail ?? "",
        })}
      </span>
    </p>
  ));
}
