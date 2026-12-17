import { useMutation, useQueryClient } from "@tanstack/react-query";

import { useT } from "@/i18n";
import { api, ApiError } from "@/lib/api";
import { QK } from "@/lib/queryKeys";
import { Button } from "@/components/ui/button";

// Asks Sonarr again about the topic's last finished download, also one from
// before Marauder watched imports.
export function SonarrRecheck({ topicId }: { topicId: string }) {
  const t = useT();
  const queryClient = useQueryClient();
  const recheck = useMutation({
    mutationFn: () => api.recheckTopicSonarr(topicId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: QK.topicStatus(topicId) }),
  });
  const nothing = recheck.error instanceof ApiError && recheck.error.problem.status === 404;
  return (
    <div className="space-y-1">
      <Button
        type="button"
        size="sm"
        variant="outline"
        disabled={recheck.isPending}
        onClick={() => recheck.mutate()}
      >
        {t("topics.sonarrRecheck.button")}
      </Button>
      {recheck.isSuccess && (
        <p role="status" className="text-xs text-muted-foreground">
          {t("topics.sonarrRecheck.started")}
        </p>
      )}
      {recheck.isError && (
        <p role="alert" className="text-xs text-destructive">
          {t(nothing ? "topics.sonarrRecheck.nothing" : "topics.sonarrRecheck.failed")}
        </p>
      )}
    </div>
  );
}
