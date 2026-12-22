/**
 * The app's model of the recorded releases (`releases.json`, written by the
 * release step of `tools/changelog/changelog.mjs`) and the rule that decides
 * when the "What's new" dialog opens.
 */

export type ChangelogEntryType =
  | "added"
  | "changed"
  | "deprecated"
  | "removed"
  | "fixed"
  | "security";

export interface ChangelogEntry {
  type: ChangelogEntryType;
  headline: string;
  /** Each `owner/repo#N`. */
  refs: string[];
}

export interface ChangelogRelease {
  version: string;
  date: string;
  entries: ChangelogEntry[];
}

export interface ChangelogFile {
  releases: ChangelogRelease[];
}

export type EntryGroupKey = "added" | "changed" | "security" | "fixed";

export interface EntryGroup {
  key: EntryGroupKey;
  entries: ChangelogEntry[];
}

export type WhatsNewDecision =
  | { kind: "none" }
  | { kind: "mark"; version: string }
  | { kind: "show"; version: string; from: string; releases: ChangelogRelease[] };

export interface WhatsNewInput {
  /** The stored marker; empty when none is recorded for the user. */
  seen: string;
  /** Newest first. */
  releases: ChangelogRelease[];
}

const VERSION = /^(\d+)\.(\d+)\.(\d+)$/;

const GROUP_OF: Record<ChangelogEntryType, EntryGroupKey> = {
  added: "added",
  changed: "changed",
  deprecated: "changed",
  removed: "changed",
  security: "security",
  fixed: "fixed",
};

const GROUP_ORDER: EntryGroupKey[] = ["added", "changed", "security", "fixed"];

/** Compares `X.Y.Z` versions part by part as numbers; null when either is not one. */
export function compareVersions(a: string, b: string): number | null {
  const x = VERSION.exec(a);
  const y = VERSION.exec(b);
  if (!x || !y) return null;
  for (let i = 1; i <= 3; i++) {
    const diff = Number(x[i]) - Number(y[i]);
    if (diff !== 0) return diff;
  }
  return 0;
}

/** Added, Changed (with deprecated and removed), Security, Fixed; each headline once, with the refs of all its entries. */
export function groupEntries(releases: ChangelogRelease[]): EntryGroup[] {
  const all = releases.flatMap((r) => r.entries);
  return GROUP_ORDER.map((key) => {
    const byHeadline = new Map<string, ChangelogEntry>();
    for (const entry of all) {
      if (GROUP_OF[entry.type] !== key) continue;
      const refs = [...(byHeadline.get(entry.headline)?.refs ?? []), ...entry.refs];
      byHeadline.set(entry.headline, { ...entry, refs: [...new Set(refs)] });
    }
    return { key, entries: [...byHeadline.values()] };
  }).filter((g) => g.entries.length > 0);
}

/**
 * Whether to open "What's new". An empty marker is a new user, or the first
 * load after this feature shipped: record the newest release and show nothing,
 * so nobody is handed the whole history.
 */
export function decideWhatsNew({ seen, releases }: WhatsNewInput): WhatsNewDecision {
  const newest = releases[0]?.version;
  if (!newest) return { kind: "none" };
  if (seen === "") return { kind: "mark", version: newest };
  const order = compareVersions(newest, seen);
  if (order === null || order <= 0) return { kind: "none" };
  const unseen = releases.filter(
    (r) => r.entries.length > 0 && (compareVersions(r.version, seen) ?? 0) > 0,
  );
  if (unseen.length === 0) return { kind: "mark", version: newest };
  return { kind: "show", version: newest, from: seen, releases: unseen };
}

/** The bundled releases, newest first. Its own chunk, so the first paint does not carry it. */
export async function loadReleases(): Promise<ChangelogRelease[]> {
  const file = (await import("./releases.json")).default as ChangelogFile;
  return file.releases;
}
