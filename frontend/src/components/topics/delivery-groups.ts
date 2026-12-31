import { type DeliveryStatus } from "@/lib/api";

// Episodic labels are "sNNeNN" (LostFilm). Anything else (a RuTracker
// release name, etc.) is a single-torrent delivery shown ungrouped.
const SEASON_EP_RE = /^s(\d+)e(\d+)$/i;

export type DeliveryKind = "downloading" | "finished" | "delivered";

export function classify(d: DeliveryStatus): DeliveryKind {
  if (d.percent_done == null) return "delivered";
  if (d.percent_done >= 1 || d.state === "seeding") return "finished";
  return "downloading";
}

interface SeasonItem {
  delivery: DeliveryStatus;
  // Ascending; more than one for a season pack.
  episodes: number[];
}

export interface SeasonGroup {
  season: number;
  items: SeasonItem[];
  // Distinct episodes, so one that came alone and in a pack counts once.
  total: number;
  done: number;
}

function toGroup(season: number, items: SeasonItem[]): SeasonGroup {
  const arrived = items.filter((it) => classify(it.delivery) !== "downloading");
  return {
    season,
    items: items.sort((a, b) => a.episodes[0] - b.episodes[0]),
    total: new Set(items.flatMap((it) => it.episodes)).size,
    done: new Set(arrived.flatMap((it) => it.episodes)).size,
  };
}

// groupDeliveries splits deliveries into per-season episode groups (sorted by
// season, then episode ascending) plus a flat list of non-episodic releases.
export function groupDeliveries(deliveries: DeliveryStatus[]): {
  seasons: SeasonGroup[];
  loose: DeliveryStatus[];
} {
  const bySeason = new Map<number, SeasonItem[]>();
  const loose: DeliveryStatus[] = [];
  for (const delivery of deliveries) {
    const m = SEASON_EP_RE.exec(delivery.label.trim());
    if (!m) {
      loose.push(delivery);
      continue;
    }
    const season = parseInt(m[1], 10);
    const episodes = delivery.episodes?.length ? delivery.episodes : [parseInt(m[2], 10)];
    bySeason.set(season, [...(bySeason.get(season) ?? []), { delivery, episodes }]);
  }
  const seasons = [...bySeason.entries()]
    .map(([season, items]) => toGroup(season, items))
    .sort((a, b) => a.season - b.season);
  return { seasons, loose };
}

// formatEpisodes writes ascending episodes as "E01", "E01–E10" or, with a gap,
// "E01–E03, E05": a missing episode must stay visible.
export function formatEpisodes(episodes: number[]): string {
  const runs: [number, number][] = [];
  for (const e of episodes) {
    const last = runs[runs.length - 1];
    if (last && e === last[1] + 1) last[1] = e;
    else runs.push([e, e]);
  }
  const name = (e: number) => `E${String(e).padStart(2, "0")}`;
  return runs.map(([a, b]) => (a === b ? name(a) : `${name(a)}–${name(b)}`)).join(", ");
}
