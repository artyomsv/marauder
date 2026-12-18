import { useT } from "@/i18n";
import type { SonarrLink } from "@/lib/api";

// Says what the cleanup will do, or did, with a topic whose series left Sonarr.
// Null when there is nothing to say.
export function useSonarrCleanupText(
  link: SonarrLink | null | undefined,
  topicStatus: string,
): string | null {
  const t = useT();
  if (!link) return null;
  const series = link.Series.Title;
  if (link.CleanupAfter) {
    const date = new Date(link.CleanupAfter).toLocaleDateString();
    return link.CleanupAction === "pause"
      ? t("topics.sonarr.cleanupPendingPause", { series, date })
      : t("topics.sonarr.cleanupPendingDelete", { series, date });
  }
  // A topic the user resumed runs again, so there is nothing left to explain.
  if (link.MissingHandledAt && topicStatus === "paused") {
    return t("topics.sonarr.cleanupPaused", { series });
  }
  return null;
}
