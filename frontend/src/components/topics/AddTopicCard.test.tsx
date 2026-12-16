import { describe, it, expect, vi, beforeEach } from "vitest";
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { type ReactNode } from "react";

// AddTopicCard pulls in TopicForm (clients/credentials/match/preview
// queries) and TrackerSearch (search query) — mock the whole api surface
// they touch.
vi.mock("@/lib/api", async () => {
  const actual = await vi.importActual<typeof import("@/lib/api")>("@/lib/api");
  return {
    ...actual,
    api: {
      get: vi.fn(),
      post: vi.fn(),
      previewTracker: vi.fn(),
      getClientCategories: vi.fn(),
      getSettings: vi.fn(),
    },
  };
});

import { api } from "@/lib/api";
import { AddTopicCard } from "./AddTopicCard";

const mockApi = api as unknown as {
  get: ReturnType<typeof vi.fn>;
  post: ReturnType<typeof vi.fn>;
  previewTracker: ReturnType<typeof vi.fn>;
  getClientCategories: ReturnType<typeof vi.fn>;
  getSettings: ReturnType<typeof vi.fn>;
};

function wrap() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
}

const SEARCH_RESULTS = {
  results: [
    {
      tracker_name: "rutor",
      tracker_display_name: "Rutor.org",
      title: "Picked release",
      url: "https://rutor.org/torrent/975045",
      size: "1.4 GB",
      seeders: 17,
    },
  ],
  errors: [],
};

beforeEach(() => {
  mockApi.getSettings.mockResolvedValue({ default_follow_tracker_title: false, default_replace_on_update: false, default_replace_delete_data: true, default_check_interval_sec: 900 });
  mockApi.get.mockReset();
  // Clear call history only (keep each test's own resolved value): a POST
  // left by an earlier test must never satisfy a later assertion.
  mockApi.post.mockClear();
  mockApi.get.mockImplementation((path: string) => {
    if (path.startsWith("/trackers/search")) return Promise.resolve(SEARCH_RESULTS);
    if (path.startsWith("/trackers/match"))
      return Promise.resolve({
        tracker_name: "rutor",
        display_name: "Rutor.org",
        supports_episode_filter: false,
        supports_season_catalog: false,
        requires_credentials: false,
        credentials_optional: false,
        uses_cloudflare: false,
      });
    if (path.startsWith("/clients")) return Promise.resolve({ clients: [] });
    if (path.startsWith("/credentials")) return Promise.resolve({ credentials: [] });
    return Promise.resolve({});
  });
  mockApi.previewTracker.mockResolvedValue({ title: "", image_url: "" });
  mockApi.getClientCategories.mockResolvedValue({ supported: false, categories: [] });
});

describe("AddTopicCard", () => {
  // Visibility is asserted via the panes' `hidden` attribute rather than
  // toBeVisible(): the card's framer-motion wrapper starts at opacity 0 in
  // jsdom (animations don't run), which makes CSS-visibility matchers lie.
  const inHiddenPane = (el: HTMLElement) => el.closest("div[hidden]") !== null;

  it("sends notify_only and hides the client selector when notify-only is on", async () => {
    const user = userEvent.setup();
    mockApi.post.mockResolvedValue({});
    render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, {
      wrapper: wrap(),
    });

    await user.type(screen.getByLabelText(/URL or magnet link/i), "https://example.com/t/1");
    await user.click(screen.getByLabelText(/Notify only/i));

    // Download settings are irrelevant in this mode and must be out of the way.
    expect(screen.queryByLabelText(/Client \(optional\)/i)).not.toBeInTheDocument();
    // The notifier selector must stay — it is the whole point of the mode.
    expect(screen.getByLabelText("Notifier (optional)")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /add topic/i }));

    expect(mockApi.post).toHaveBeenCalledWith(
      "/topics",
      expect.objectContaining({ notify_only: true, notify_only_announce_current: false }),
    );
  });

  it("forwards notify_only_announce_current when the sub-option is ticked", async () => {
    const user = userEvent.setup();
    mockApi.post.mockResolvedValue({});
    render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, {
      wrapper: wrap(),
    });

    await user.type(screen.getByLabelText(/URL or magnet link/i), "https://example.com/t/1");
    await user.click(screen.getByLabelText(/Notify only/i));
    // The sub-option only exists once notify-only is on.
    await user.click(screen.getByLabelText(/release that is there now/i));
    await user.click(screen.getByRole("button", { name: /add topic/i }));

    expect(mockApi.post).toHaveBeenCalledWith(
      "/topics",
      expect.objectContaining({ notify_only: true, notify_only_announce_current: true }),
    );
  });

  it.each([false, true])("checks the notifier list for a default (is_default=%s)", async (isDefault) => {
    const user = userEvent.setup();
    const routeGet = mockApi.get.getMockImplementation() as (path: string) => unknown;
    mockApi.get.mockImplementation((path: string) =>
      path === "/notifiers"
        ? Promise.resolve({ notifiers: [{ id: "n1", display_name: "Alerts", is_default: isDefault }] })
        : routeGet(path),
    );
    render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, {
      wrapper: wrap(),
    });
    await screen.findByRole("option", { name: "Alerts" });
    expect(screen.queryByText(/This topic has no notifier/)).not.toBeInTheDocument();

    await user.click(screen.getByLabelText(/Notify only/i));
    if (isDefault) {
      expect(screen.queryByText(/This topic has no notifier/)).not.toBeInTheDocument();
    } else {
      expect(screen.getByText(/This topic has no notifier/)).toBeInTheDocument();
    }

    await user.selectOptions(screen.getByLabelText("Notifier (optional)"), "n1");
    expect(screen.queryByText(/This topic has no notifier/)).not.toBeInTheDocument();
  });

  // The silent-topic warning must ask whether a notifier hears release.found —
  // the ONLY notifiable event a notify-only topic emits. Merely existing, or
  // merely being the default, is not enough.
  type TestNotifier = {
    id: string;
    display_name: string;
    is_default: boolean;
    events: string[] | null;
  };

  function withNotifiers(list: TestNotifier[]) {
    const routeGet = mockApi.get.getMockImplementation() as (path: string) => unknown;
    mockApi.get.mockImplementation((path: string) =>
      path === "/notifiers" ? Promise.resolve({ notifiers: list }) : routeGet(path),
    );
  }

  it.each([
    ["release.found", ["release.found"], false],
    ["the legacy updated alias", ["updated"], false],
    ["an empty list (means all events)", [], false],
    ["download events only", ["download.submitted", "download.completed"], true],
  ])(
    "default notifier subscribed to %s → warning shown: %j",
    async (_label, events, wantWarning) => {
      const user = userEvent.setup();
      withNotifiers([
        { id: "n1", display_name: "Alerts", is_default: true, events: events as string[] },
      ]);
      render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, {
        wrapper: wrap(),
      });
      await screen.findByRole("option", { name: "Alerts" });
      await user.click(screen.getByLabelText(/Notify only/i));

      const warning = screen.queryByText(/no notifier that is subscribed to new releases/i);
      expect(warning === null).toBe(!wantWarning);
    },
  );

  // An explicitly picked notifier replaces the defaults, so it — not the
  // default — is what decides whether the topic is silent.
  it("warns when the explicitly picked notifier ignores new releases", async () => {
    const user = userEvent.setup();
    withNotifiers([
      { id: "n1", display_name: "Alerts", is_default: true, events: ["release.found"] },
      { id: "n2", display_name: "Deaf", is_default: false, events: ["download.completed"] },
    ]);
    render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, {
      wrapper: wrap(),
    });
    await screen.findByRole("option", { name: "Deaf" });
    await user.click(screen.getByLabelText(/Notify only/i));
    // The default hears releases, so nothing is wrong yet.
    expect(
      screen.queryByText(/no notifier that is subscribed to new releases/i),
    ).not.toBeInTheDocument();

    await user.selectOptions(screen.getByLabelText("Notifier (optional)"), "n2");
    expect(
      screen.getByText(/no notifier that is subscribed to new releases/i),
    ).toBeInTheDocument();
  });

  it("opens in URL mode with the topic form visible", () => {
    render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, {
      wrapper: wrap(),
    });
    expect(inHiddenPane(screen.getByLabelText(/url or magnet link/i))).toBe(false);
    // The search pane stays mounted (state preservation) but hidden.
    expect(
      inHiddenPane(
        screen.getByPlaceholderText(/search releases across your trackers/i),
      ),
    ).toBe(true);
  });

  it("switches to search mode via the tab", async () => {
    render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, {
      wrapper: wrap(),
    });
    await userEvent.click(screen.getByRole("button", { name: /search trackers/i }));
    expect(
      inHiddenPane(
        screen.getByPlaceholderText(/search releases across your trackers/i),
      ),
    ).toBe(false);
    expect(inHiddenPane(screen.getByLabelText(/url or magnet link/i))).toBe(true);
  });

  it("preserves half-filled form state across a tab peek", async () => {
    render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, {
      wrapper: wrap(),
    });
    const urlInput = screen.getByLabelText(/url or magnet link/i);
    await userEvent.type(urlInput, "https://rutor.org/torrent/12345");

    await userEvent.click(screen.getByRole("button", { name: /search trackers/i }));
    await userEvent.click(screen.getByRole("button", { name: /by url/i }));

    // Peeking at the search tab must not wipe what the user typed.
    expect(screen.getByLabelText(/url or magnet link/i)).toHaveValue(
      "https://rutor.org/torrent/12345",
    );
  });

  it("prefills the URL form when a search result is picked", async () => {
    render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, {
      wrapper: wrap(),
    });
    await userEvent.click(screen.getByRole("button", { name: /search trackers/i }));
    await userEvent.type(
      screen.getByPlaceholderText(/search releases across your trackers/i),
      "picked",
    );
    await userEvent.click(screen.getByRole("button", { name: /^search$/i }));

    await userEvent.click(await screen.findByText("Picked release"));

    // Back in URL mode, form remounted with the picked URL prefilled.
    const urlInput = screen.getByLabelText(/url or magnet link/i);
    expect(urlInput).toHaveValue("https://rutor.org/torrent/975045");
  });
});

describe("new topic replace defaults", () => {
  it("seeds and submits the configured season-pack policy", async () => {
    mockApi.getSettings.mockResolvedValue({ default_follow_tracker_title: false, default_replace_on_update: true, default_replace_delete_data: false });
    mockApi.post.mockResolvedValue({});
    render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, { wrapper: wrap() });
    await waitFor(() => expect(screen.getByLabelText(/replace previous version/i)).toBeChecked());
    expect(screen.getByLabelText(/also delete the old files/i)).not.toBeChecked();
    await userEvent.type(screen.getByLabelText(/URL or magnet link/i), "https://tracker.test/topic/239");
    await userEvent.click(screen.getByRole("button", { name: /add topic/i }));
    expect(mockApi.post).toHaveBeenCalledWith("/topics", expect.objectContaining({ replace_on_update: true, replace_delete_data: false }));
  });

  it.each([false, true])("applies a late default only while untouched (user changed: %s)", async (changed) => {
    let finish!: (value: { default_follow_tracker_title: boolean; default_replace_on_update: boolean; default_replace_delete_data: boolean }) => void;
    mockApi.getSettings.mockReturnValue(new Promise((resolve) => { finish = resolve; }));
    render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, { wrapper: wrap() });
    const replace = screen.getByLabelText(/replace previous version/i);
    expect(replace).not.toBeChecked();
    if (changed) {
      await userEvent.click(replace);
      await userEvent.click(screen.getByLabelText(/also delete the old files/i));
      await userEvent.click(replace);
    }
    await act(async () => finish({ default_follow_tracker_title: false, default_replace_on_update: true, default_replace_delete_data: changed }));
    if (changed) {
      expect(replace).not.toBeChecked();
      await userEvent.click(replace);
      expect(screen.getByLabelText(/also delete the old files/i)).not.toBeChecked();
    } else {
      await waitFor(() => expect(replace).toBeChecked());
      expect(screen.getByLabelText(/also delete the old files/i)).not.toBeChecked();
    }
  });

  it("masks the inherited replace flag for per-episode trackers", async () => {
    const routeGet = mockApi.get.getMockImplementation() as (path: string) => unknown;
    mockApi.get.mockImplementation((path: string) => path.startsWith("/trackers/match")
      ? Promise.resolve({ tracker_name: "lostfilm", display_name: "LostFilm", supports_episode_filter: true, supports_season_catalog: false })
      : routeGet(path));
    mockApi.getSettings.mockResolvedValue({ default_follow_tracker_title: false, default_replace_on_update: true, default_replace_delete_data: true });
    mockApi.post.mockResolvedValue({});
    render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, { wrapper: wrap() });
    await waitFor(() => expect(screen.getByLabelText(/replace previous version/i)).toBeChecked());
    await userEvent.type(screen.getByLabelText(/URL or magnet link/i), "https://tracker.test/topic/239");
    await waitFor(() => expect(screen.queryByLabelText(/replace previous version/i)).not.toBeInTheDocument());
    await userEvent.click(screen.getByRole("button", { name: /add topic/i }));
    expect(mockApi.post).toHaveBeenCalledWith("/topics", expect.objectContaining({ replace_on_update: false }));
  });
});

// Issue #250: the add form and the instance default check interval. Each test
// reads only its own POST (beforeEach clears the call history), so a payload
// sent by an earlier test can never satisfy an assertion here.
function settingsWith(sec: number) {
  return { default_follow_tracker_title: false, default_replace_on_update: false, default_replace_delete_data: true, default_check_interval_sec: sec };
}

async function submitTopic() {
  await userEvent.type(screen.getByLabelText(/URL or magnet link/i), "https://tracker.test/topic/250");
  await userEvent.click(screen.getByRole("button", { name: /add topic/i }));
}

// The body of the one POST this test made.
function postedBody(): Record<string, unknown> {
  expect(mockApi.post).toHaveBeenCalledTimes(1);
  const [path, body] = mockApi.post.mock.calls[0];
  expect(path).toBe("/topics");
  return body as Record<string, unknown>;
}

function renderAddCard() {
  mockApi.post.mockResolvedValue({});
  render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, { wrapper: wrap() });
}

const pendingSettings = () => mockApi.getSettings.mockReturnValue(new Promise(() => {}));
const failedSettings = () => mockApi.getSettings.mockRejectedValue(new Error("db down"));

describe("new topic check interval default", () => {
  it("seeds and submits the configured interval", async () => {
    mockApi.getSettings.mockResolvedValue(settingsWith(21600));
    renderAddCard();
    await waitFor(() => expect(screen.getByLabelText(/check interval/i)).toHaveValue("21600"));
    await submitTopic();
    expect(postedBody().check_interval_sec).toBe(21600);
  });

  it("does not overwrite an interval the user already picked", async () => {
    let finish!: (value: ReturnType<typeof settingsWith>) => void;
    mockApi.getSettings.mockReturnValue(new Promise((resolve) => { finish = resolve; }));
    renderAddCard();
    const select = screen.getByLabelText(/check interval/i);
    expect(select).toHaveValue("900");
    await userEvent.selectOptions(select, "1800");
    await act(async () => finish(settingsWith(21600)));
    expect(select).toHaveValue("1800");
  });

  it.each([
    ["pending", pendingSettings],
    ["failed", failedSettings],
  ])("omits the untouched placeholder when settings are %s", async (_state, arrange) => {
    arrange();
    renderAddCard();
    await submitTopic();
    const body = postedBody();
    expect(body.check_interval_sec).toBeUndefined();
  });

  // Review M-1: 900 equals the placeholder, so only the form's "chosen" flag
  // can tell this apart from the untouched case above.
  it.each([
    ["pending", pendingSettings],
    ["failed", failedSettings],
  ])("sends an explicit 15-minute choice when settings are %s", async (_state, arrange) => {
    arrange();
    renderAddCard();
    const select = screen.getByLabelText(/check interval/i);
    await userEvent.selectOptions(select, "1800");
    await userEvent.selectOptions(select, "900");
    await submitTopic();
    expect(postedBody().check_interval_sec).toBe(900);
  });

  it("sends another interval the user picked when settings failed", async () => {
    failedSettings();
    renderAddCard();
    await userEvent.selectOptions(screen.getByLabelText(/check interval/i), "3600");
    await submitTopic();
    expect(postedBody().check_interval_sec).toBe(3600);
  });

  it("links the new topic to the chosen Sonarr series", async () => {
    const base = mockApi.get.getMockImplementation() as (path: string) => Promise<unknown>;
    mockApi.get.mockImplementation((path: string) =>
      path === "/sonarr/series"
        ? Promise.resolve({
            instances: [
              {
                instance_id: "i-1",
                instance_name: "TEST main",
                unreachable: false,
                series: [{ tvdb_id: 700, title: "TEST Show", year: 1970, type: "standard" }],
              },
            ],
          })
        : base(path),
    );
    mockApi.post.mockResolvedValue({});
    render(<AddTopicCard onClose={() => {}} onCreated={() => {}} />, { wrapper: wrap() });
    await userEvent.type(screen.getByLabelText(/URL or magnet link/i), "https://example.com/t/1");
    await userEvent.selectOptions(await screen.findByLabelText("Sonarr series"), "TEST Show (1970)");
    await userEvent.click(screen.getByRole("checkbox", { name: /TEST Show/ }));
    await userEvent.click(screen.getByRole("button", { name: /add topic/i }));

    expect(mockApi.post).toHaveBeenCalledWith(
      "/topics",
      expect.objectContaining({
        sonarr: { instance_id: "i-1", tvdb_id: 700, normalize_title: true },
      }),
    );
  });
});
