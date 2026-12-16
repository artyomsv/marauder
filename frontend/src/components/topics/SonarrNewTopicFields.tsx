import { useT } from "@/i18n";
import { SonarrLoadFailed } from "./SonarrLoadFailed";
import { SonarrSeriesPicker, type SonarrChoice } from "./SonarrSeriesPicker";
import { useSonarrLibraries } from "./useSonarrLibraries";
import { useTitleUnsupportedClient } from "./useTitleUnsupportedClient";

export interface NewTopicSonarr {
  choice: SonarrChoice | null;
  normalizeTitle: boolean;
}

interface SonarrNewTopicFieldsProps {
  value: NewTopicSonarr;
  onChange: (value: NewTopicSonarr) => void;
  // The client picked in the form; "" means the user's default client.
  clientId: string;
}

// The Sonarr series of a topic that is being added. The name preview needs a
// topic, so it is in the edit card only.
export function SonarrNewTopicFields({ value, onChange, clientId }: SonarrNewTopicFieldsProps) {
  const t = useT();
  const { libraries, failed, retry } = useSonarrLibraries();
  const unsupported = useTitleUnsupportedClient(clientId);
  if (failed && libraries.length === 0) return <SonarrLoadFailed onRetry={retry} />;
  if (libraries.length === 0) return null;
  return (
    <section className="space-y-3 rounded-md border border-border/60 p-3" aria-label="Sonarr">
      <SonarrSeriesPicker
        libraries={libraries}
        value={value.choice}
        onChange={(choice) => onChange({ ...value, choice })}
      />
      {value.choice && (
        <div className="space-y-1">
          <label className="flex items-center gap-2 text-sm font-medium text-foreground">
            <input
              type="checkbox"
              checked={value.normalizeTitle}
              disabled={unsupported !== null && !value.normalizeTitle}
              onChange={(e) => onChange({ ...value, normalizeTitle: e.target.checked })}
            />
            <span>{t("topics.sonarrTitle.label", { series: value.choice.series.title })}</span>
          </label>
          <p className="pl-6 text-xs text-muted-foreground">
            {unsupported
              ? t("topics.sonarrTitle.unsupported", { client: unsupported })
              : t("topics.sonarrSeries.categoryHint")}
          </p>
        </div>
      )}
    </section>
  );
}
