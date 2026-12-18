import {
  ApiError,
  type SonarrCleanupAction,
  type SonarrInstance,
  type SonarrInstanceBody,
} from "@/lib/api";

/** Local editable form state for one Sonarr instance. */
export interface SonarrForm {
  name: string;
  enabled: boolean;
  sonarr_url: string;
  api_key: string;
  poll_interval_sec: number;
  allowed_trackers: string[];
  default_client_id: string;
  default_category: string;
  default_download_dir: string;
  default_replace_on_update: boolean | null;
  default_replace_delete_data: boolean | null;
  update_existing: boolean;
  default_normalize_title: boolean;
  import_help: boolean;
  cleanup_missing: boolean;
  cleanup_grace_days: number;
  cleanup_action: SonarrCleanupAction;
}

export const EMPTY_FORM: SonarrForm = {
  name: "",
  enabled: false,
  sonarr_url: "",
  api_key: "",
  poll_interval_sec: 900,
  allowed_trackers: [],
  default_client_id: "",
  default_category: "",
  default_download_dir: "",
  default_replace_on_update: null,
  default_replace_delete_data: null,
  update_existing: false,
  default_normalize_title: false,
  import_help: false,
  cleanup_missing: false,
  cleanup_grace_days: 7,
  cleanup_action: "delete",
};

/** Seed the form from a server instance. The API key never round-trips. */
export function fromInstance(c: SonarrInstance): SonarrForm {
  return {
    name: c.name,
    enabled: c.enabled,
    sonarr_url: c.sonarr_url,
    api_key: "", // blank means "keep stored"
    poll_interval_sec: c.poll_interval_sec || 900,
    allowed_trackers: c.allowed_trackers ?? [],
    default_client_id: c.default_client_id ?? "",
    default_category: c.default_category,
    default_download_dir: c.default_download_dir,
    default_replace_on_update: c.default_replace_on_update,
    default_replace_delete_data: c.default_replace_delete_data,
    update_existing: c.update_existing,
    default_normalize_title: c.default_normalize_title,
    import_help: c.import_help,
    cleanup_missing: c.cleanup_missing,
    cleanup_grace_days: c.cleanup_grace_days,
    cleanup_action: c.cleanup_action,
  };
}

/** Build the create/update request body from the form. */
export function toBody(f: SonarrForm): SonarrInstanceBody {
  return {
    name: f.name.trim(),
    enabled: f.enabled,
    sonarr_url: f.sonarr_url.trim(),
    api_key: f.api_key,
    poll_interval_sec: f.poll_interval_sec,
    allowed_trackers: f.allowed_trackers,
    default_client_id: f.default_client_id || null,
    default_category: f.default_category.trim(),
    default_download_dir: f.default_download_dir.trim(),
    default_replace_on_update: f.default_replace_on_update,
    default_replace_delete_data: f.default_replace_delete_data,
    update_existing: f.update_existing,
    default_normalize_title: f.default_normalize_title,
    import_help: f.import_help,
    cleanup_missing: f.cleanup_missing,
    // The field is hidden while the cleanup is off, so a wrong value left in it
    // must not stop the save.
    cleanup_grace_days: f.cleanup_missing ? f.cleanup_grace_days : f.cleanup_grace_days || 7,
    cleanup_action: f.cleanup_action,
  };
}

/**
 * Build a request body straight from a server instance (api_key blank, so the
 * stored key is preserved). Used by the card's enable/disable toggle, which
 * flips one field without opening the form.
 */
export function instanceToBody(c: SonarrInstance): SonarrInstanceBody {
  return {
    name: c.name,
    enabled: c.enabled,
    sonarr_url: c.sonarr_url,
    api_key: "",
    poll_interval_sec: c.poll_interval_sec,
    allowed_trackers: c.allowed_trackers ?? [],
    default_client_id: c.default_client_id,
    default_category: c.default_category,
    default_download_dir: c.default_download_dir,
    default_replace_on_update: c.default_replace_on_update,
    default_replace_delete_data: c.default_replace_delete_data,
    update_existing: c.update_existing,
    default_normalize_title: c.default_normalize_title,
    import_help: c.import_help,
    cleanup_missing: c.cleanup_missing,
    cleanup_grace_days: c.cleanup_grace_days,
    cleanup_action: c.cleanup_action,
  };
}

export function errText(e: unknown): string {
  return e instanceof ApiError ? e.problem.detail || e.problem.title : String(e);
}
