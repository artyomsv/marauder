import { useId, useState } from "react";

import { useT } from "@/i18n";
import { type SonarrLibrary, type SonarrSeries } from "@/lib/api";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { SELECT_CLASS } from "./SeasonEpisodePicker";

export interface SonarrChoice {
  instanceId: string;
  series: SonarrSeries;
}

interface SonarrSeriesPickerProps {
  libraries: SonarrLibrary[];
  value: SonarrChoice | null;
  onChange: (value: SonarrChoice | null) => void;
  // The text while nothing is chosen. The default says what saving does then.
  emptyLabel?: string;
}

const keyOf = (instanceId: string, tvdbId: number) => `${instanceId}:${tvdbId}`;

export function seriesLabel(series: { title: string; year: number }): string {
  return series.year ? `${series.title} (${series.year})` : series.title;
}

// Choose a series from the user's Sonarr instances. The text field narrows the
// list, because a library can hold hundreds of series.
export function SonarrSeriesPicker({
  libraries,
  value,
  onChange,
  emptyLabel,
}: SonarrSeriesPickerProps) {
  const t = useT();
  // The add and the edit card can be open together.
  const id = useId();
  const [filter, setFilter] = useState("");
  const needle = filter.trim().toLowerCase();
  const selected = value ? keyOf(value.instanceId, value.series.tvdb_id) : "";
  // The chosen series stays in the list whatever the filter says: a select
  // whose value has no option shows another one.
  const groups = libraries.map((lib) => ({
    ...lib,
    series: lib.series.filter(
      (s) =>
        s.title.toLowerCase().includes(needle) || keyOf(lib.instance_id, s.tvdb_id) === selected,
    ),
  }));
  const unreachable = libraries.filter((lib) => lib.unreachable).map((lib) => lib.instance_name);

  const pick = (key: string) => {
    for (const lib of libraries) {
      const series = lib.series.find((s) => keyOf(lib.instance_id, s.tvdb_id) === key);
      if (series) return onChange({ instanceId: lib.instance_id, series });
    }
    onChange(null);
  };

  return (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{t("topics.sonarrSeries.label")}</Label>
      <Input
        value={filter}
        aria-label={t("topics.sonarrSeries.filter")}
        placeholder={t("topics.sonarrSeries.filter")}
        onChange={(e) => setFilter(e.target.value)}
        // Enter would submit the topic form around this field.
        onKeyDown={(e) => {
          if (e.key === "Enter") e.preventDefault();
        }}
      />
      <select
        id={id}
        value={selected}
        onChange={(e) => pick(e.target.value)}
        className={SELECT_CLASS}
      >
        <option value="">{emptyLabel ?? t("topics.sonarrSeries.none")}</option>
        {groups.map((lib) => (
          <optgroup key={lib.instance_id} label={lib.instance_name}>
            {lib.series.map((s) => (
              <option key={s.tvdb_id} value={keyOf(lib.instance_id, s.tvdb_id)}>
                {seriesLabel(s)}
              </option>
            ))}
          </optgroup>
        ))}
      </select>
      {unreachable.length > 0 && (
        <p className="text-xs text-warning">
          {t("topics.sonarrSeries.unreachable", { instance: unreachable.join(", ") })}
        </p>
      )}
    </div>
  );
}
