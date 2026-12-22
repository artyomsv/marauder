import { useCallback } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";

import { api, type ChangelogSeen } from "@/lib/api";
import { loadReleases } from "@/lib/changelog/whats-new";
import { QK } from "@/lib/queryKeys";

/** The releases bundled into this build. They cannot change while the tab is open. */
export function useChangelogReleases() {
  return useQuery({
    queryKey: QK.changelogReleases,
    queryFn: loadReleases,
    staleTime: Infinity,
  });
}

/** The newest release the signed-in user has seen; `version` is empty when none is recorded. */
export function useChangelogSeen() {
  return useQuery({
    queryKey: QK.changelogSeen,
    queryFn: () => api.get<ChangelogSeen>("/auth/me/changelog-seen"),
    staleTime: Infinity,
  });
}

/**
 * Records a release as seen. A failure is neither shown nor retried: the only
 * result is that the dialog opens again on the next page load.
 *
 * The cache is written before the request, not after it: an answer that arrives
 * after a sign-out would put this user's marker into the next user's cache.
 */
export function useMarkChangelogSeen() {
  const client = useQueryClient();
  return useCallback(
    async (version: string) => {
      client.setQueryData<ChangelogSeen>(QK.changelogSeen, { version });
      try {
        await api.put("/auth/me/changelog-seen", { version });
      } catch {
        // See above.
      }
    },
    [client],
  );
}
