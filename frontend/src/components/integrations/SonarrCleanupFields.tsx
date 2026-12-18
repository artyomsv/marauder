import { useT } from "@/i18n";
import { CheckRow, Field } from "@/components/integrations/SonarrFields";
import type { SonarrForm } from "@/components/integrations/sonarrForm";
import { SELECT_CLASS } from "@/components/topics/SeasonEpisodePicker";
import { Input } from "@/components/ui/input";
import type { SonarrCleanupAction } from "@/lib/api";

interface SonarrCleanupFieldsProps {
  form: SonarrForm;
  onChange: <K extends keyof SonarrForm>(key: K, value: SonarrForm[K]) => void;
}

// What happens to a linked topic after its series was removed from this Sonarr.
export function SonarrCleanupFields({ form, onChange }: SonarrCleanupFieldsProps) {
  const t = useT();
  return (
    <div className="space-y-3">
      <div className="space-y-1">
        <CheckRow
          label={t("settings.sonarr.cleanup")}
          checked={form.cleanup_missing}
          onChange={(v) => onChange("cleanup_missing", v)}
        />
        <p className="pl-6 text-xs text-muted-foreground">{t("settings.sonarr.cleanupHint")}</p>
      </div>
      {form.cleanup_missing && (
        <div className="grid gap-4 pl-6 sm:grid-cols-2">
          <Field label={t("settings.sonarr.cleanupDays")}>
            <Input
              type="number"
              min={1}
              max={90}
              aria-label={t("settings.sonarr.cleanupDays")}
              value={form.cleanup_grace_days}
              onChange={(e) => onChange("cleanup_grace_days", Number(e.target.value))}
            />
          </Field>
          <Field label={t("settings.sonarr.cleanupAction")}>
            <select
              aria-label={t("settings.sonarr.cleanupAction")}
              value={form.cleanup_action}
              onChange={(e) => onChange("cleanup_action", e.target.value as SonarrCleanupAction)}
              className={SELECT_CLASS}
            >
              <option value="delete">{t("settings.sonarr.cleanupActionDelete")}</option>
              <option value="pause">{t("settings.sonarr.cleanupActionPause")}</option>
            </select>
          </Field>
        </div>
      )}
    </div>
  );
}
