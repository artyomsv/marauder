import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, type SonarrInstance } from "@/lib/api";
import { QK } from "@/lib/queryKeys";
import { useT } from "@/i18n";
import { cn } from "@/lib/utils";
import { Field, CheckRow } from "@/components/integrations/SonarrFields";
import { SonarrCleanupFields } from "@/components/integrations/SonarrCleanupFields";
import { SonarrImportHelpField } from "@/components/integrations/SonarrImportHelpField";
import { SonarrNormalizeTitleField } from "@/components/integrations/SonarrNormalizeTitleField";
import { SonarrReplaceDefaultsFields } from "@/components/integrations/SonarrReplaceDefaultsFields";
import { CategoryField } from "@/components/topics/CategoryField";
import { SELECT_CLASS } from "@/components/topics/SeasonEpisodePicker";
import {
  EMPTY_FORM,
  errText,
  fromInstance,
  toBody,
  type SonarrForm,
} from "@/components/integrations/sonarrForm";

export interface ClientOption {
  id: string;
  display_name: string;
}

interface TrackerOption {
  name: string;
  display_name: string;
}

interface Props {
  /** The instance to edit, or null to create a new one. */
  initial: SonarrInstance | null;
  clients: ClientOption[];
  trackers: TrackerOption[];
  onDone: () => void;
  onCancel: () => void;
}

/**
 * Add/edit form for a single Sonarr instance. Rendered inline by the instance
 * list (create) or in place of a card (edit).
 */
export function SonarrInstanceForm({ initial, clients, trackers, onDone, onCancel }: Props) {
  const t = useT();
  const qc = useQueryClient();
  const isEdit = initial !== null;

  const [form, setForm] = useState<SonarrForm>(initial ? fromInstance(initial) : EMPTY_FORM);
  const keyStored = initial?.api_key_set ?? false;
  const [message, setMessage] = useState<{ kind: "ok" | "err"; text: string } | null>(null);

  // When a default client is chosen, offer its existing categories (qBittorrent)
  // so the user can pick one or type a new one — same as the AddTopic form.
  const categoriesQuery = useQuery({
    queryKey: QK.clientCategories(form.default_client_id),
    queryFn: () => api.getClientCategories(form.default_client_id),
    enabled: !!form.default_client_id,
    staleTime: 60_000,
    retry: false,
  });
  const categorySuggestions = categoriesQuery.data?.supported
    ? categoriesQuery.data.categories
    : [];

  const update = <K extends keyof SonarrForm>(k: K, v: SonarrForm[K]) =>
    setForm((f) => ({ ...f, [k]: v }));

  const toggleTracker = (name: string) =>
    setForm((f) => ({
      ...f,
      allowed_trackers: f.allowed_trackers.includes(name)
        ? f.allowed_trackers.filter((n) => n !== name)
        : [...f.allowed_trackers, name],
    }));

  const saveMut = useMutation({
    mutationFn: () =>
      isEdit
        ? api.updateSonarrInstance(initial.id, toBody(form))
        : api.createSonarrInstance(toBody(form)),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: QK.sonarrInstances });
      onDone();
    },
    onError: (e) => setMessage({ kind: "err", text: errText(e) }),
  });

  const testMut = useMutation({
    // Editing with the key left blank tests the stored key; otherwise test the
    // url + key currently typed in (also the create path, pre-persist).
    mutationFn: () =>
      isEdit && form.api_key === ""
        ? api.testSonarrInstance(initial.id)
        : api.testSonarr({ sonarr_url: form.sonarr_url.trim(), api_key: form.api_key }),
    onSuccess: (r) =>
      setMessage({ kind: "ok", text: `${t("settings.sonarr.testOk")} ${r.version}` }),
    onError: (e) => setMessage({ kind: "err", text: errText(e) }),
  });

  return (
    <div className="space-y-5">
      <CheckRow
        label={t("settings.sonarr.enabled")}
        checked={form.enabled}
        onChange={(v) => update("enabled", v)}
      />

      <div className="grid gap-4 sm:grid-cols-2">
        <Field label={t("settings.sonarr.name")}>
          <Input
            value={form.name}
            placeholder={t("settings.sonarr.namePlaceholder")}
            onChange={(e) => update("name", e.target.value)}
          />
        </Field>

        <Field label={t("settings.sonarr.url")}>
          <Input
            value={form.sonarr_url}
            placeholder="http://sonarr:8989"
            onChange={(e) => update("sonarr_url", e.target.value)}
          />
        </Field>

        <Field label={t("settings.sonarr.apiKey")}>
          <Input
            type="password"
            value={form.api_key}
            placeholder={keyStored ? t("settings.sonarr.apiKeySet") : ""}
            onChange={(e) => update("api_key", e.target.value)}
            autoComplete="off"
          />
        </Field>

        <Field label={t("settings.sonarr.pollInterval")}>
          <Input
            type="number"
            min={60}
            value={form.poll_interval_sec}
            onChange={(e) => update("poll_interval_sec", Number(e.target.value))}
          />
        </Field>

        <Field label={t("settings.sonarr.defaultClient")}>
          <select
            value={form.default_client_id}
            onChange={(e) => update("default_client_id", e.target.value)}
            className={SELECT_CLASS}
          >
            <option value="">{t("settings.sonarr.defaultClientNone")}</option>
            {clients.map((c) => (
              <option key={c.id} value={c.id}>
                {c.display_name}
              </option>
            ))}
          </select>
        </Field>

        <CategoryField
          value={form.default_category}
          onChange={(v) => update("default_category", v)}
          suggestions={categorySuggestions}
          label={t("settings.sonarr.defaultCategory")}
          helpWithSuggestions={t("settings.sonarr.categoryHintSuggestions")}
          helpWithoutSuggestions={t("settings.sonarr.categoryHintFree")}
        />

        <Field label={t("settings.sonarr.defaultDownloadDir")}>
          <Input
            value={form.default_download_dir}
            onChange={(e) => update("default_download_dir", e.target.value)}
          />
        </Field>
        <SonarrReplaceDefaultsFields
          replace={form.default_replace_on_update}
          deleteData={form.default_replace_delete_data}
          onReplaceChange={(v) => update("default_replace_on_update", v)}
          onDeleteDataChange={(v) => update("default_replace_delete_data", v)}
        />
      </div>

      <div className="space-y-2">
        <span className="text-sm font-medium text-foreground">
          {t("settings.sonarr.allowedTrackers")}
        </span>
        <p className="text-xs text-muted-foreground">{t("settings.sonarr.allowedTrackersHint")}</p>
        <div className="grid grid-cols-2 gap-1.5 sm:grid-cols-3 lg:grid-cols-4">
          {trackers.map((tr) => (
            <label key={tr.name} className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={form.allowed_trackers.includes(tr.name)}
                onChange={() => toggleTracker(tr.name)}
              />
              <span>{tr.display_name}</span>
            </label>
          ))}
        </div>
      </div>

      <CheckRow
        label={t("settings.sonarr.updateExisting")}
        checked={form.update_existing}
        onChange={(v) => update("update_existing", v)}
      />

      <SonarrNormalizeTitleField
        checked={form.default_normalize_title}
        clientId={form.default_client_id}
        onChange={(v) => update("default_normalize_title", v)}
      />

      <SonarrImportHelpField
        checked={form.import_help}
        onChange={(v) => update("import_help", v)}
      />
      <SonarrCleanupFields form={form} onChange={update} />

      {message && (
        <div
          className={cn(
            "rounded-md border px-3 py-2 text-xs",
            message.kind === "ok"
              ? "border-success/40 bg-success/10 text-success"
              : "border-destructive/40 bg-destructive/10 text-destructive",
          )}
        >
          {message.text}
        </div>
      )}

      <div className="flex gap-3 border-t border-border/50 pt-5">
        <Button onClick={() => saveMut.mutate()} disabled={saveMut.isPending}>
          {saveMut.isPending ? t("settings.sonarr.saving") : t("settings.sonarr.save")}
        </Button>
        <Button variant="outline" onClick={() => testMut.mutate()} disabled={testMut.isPending}>
          {testMut.isPending ? t("settings.sonarr.testing") : t("settings.sonarr.test")}
        </Button>
        <Button variant="ghost" onClick={onCancel} disabled={saveMut.isPending}>
          {t("settings.sonarr.cancel")}
        </Button>
      </div>
    </div>
  );
}
