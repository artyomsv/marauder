import { useT } from "@/i18n";
import { useTitleUnsupportedClient } from "@/components/topics/useTitleUnsupportedClient";

interface SonarrNormalizeTitleFieldProps {
  checked: boolean;
  // The instance's default client; "" means the user's default client.
  clientId: string;
  onChange: (value: boolean) => void;
}

// The name-for-Sonarr default for topics this instance creates.
export function SonarrNormalizeTitleField({
  checked,
  clientId,
  onChange,
}: SonarrNormalizeTitleFieldProps) {
  const t = useT();
  const unsupported = useTitleUnsupportedClient(clientId);
  return (
    <div className="space-y-1">
      <label className="flex items-center gap-2 text-sm font-medium text-foreground">
        <input
          type="checkbox"
          checked={checked}
          disabled={unsupported !== null && !checked}
          onChange={(e) => onChange(e.target.checked)}
        />
        <span>{t("settings.sonarr.normalizeTitle")}</span>
      </label>
      <p className="pl-6 text-xs text-muted-foreground">
        {unsupported
          ? t("topics.sonarrTitle.unsupported", { client: unsupported })
          : t("settings.sonarr.normalizeTitleHint")}
      </p>
    </div>
  );
}
