import { useT } from "@/i18n";
import { CheckRow } from "@/components/integrations/SonarrFields";

interface SonarrImportHelpFieldProps {
  checked: boolean;
  onChange: (value: boolean) => void;
}

// Whether Marauder may ask this Sonarr to import a download it blocked.
export function SonarrImportHelpField({ checked, onChange }: SonarrImportHelpFieldProps) {
  const t = useT();
  return (
    <div className="space-y-1">
      <CheckRow label={t("settings.sonarr.importHelp")} checked={checked} onChange={onChange} />
      <p className="pl-6 text-xs text-muted-foreground">{t("settings.sonarr.importHelpHint")}</p>
    </div>
  );
}
