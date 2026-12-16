import { useT } from "@/i18n";
import { Button } from "@/components/ui/button";

// Shown in place of the series picker when the series could not be read.
export function SonarrLoadFailed({ onRetry }: { onRetry: () => void }) {
  const t = useT();
  return (
    <p className="flex flex-wrap items-center gap-2 text-xs text-destructive">
      {t("topics.sonarrSeries.loadFailed")}
      <Button type="button" size="sm" variant="outline" onClick={onRetry}>
        {t("topics.sonarrSeries.retry")}
      </Button>
    </p>
  );
}
