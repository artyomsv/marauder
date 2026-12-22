import { useEffect, useState, type ReactNode } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { MemoryRouter, Route, Routes } from "react-router-dom";

import { api } from "@/lib/api";
import { loadReleases, type ChangelogRelease } from "@/lib/changelog/whats-new";
import { useChangelogReleases, useChangelogSeen } from "@/lib/hooks/useChangelog";
import { ChangelogPage } from "@/pages/Changelog";
import { WhatsNewDialog } from "./WhatsNewDialog";

vi.mock("@/lib/api", async () => {
  const actual = await vi.importActual<typeof import("@/lib/api")>("@/lib/api");
  return { ...actual, api: { get: vi.fn(), put: vi.fn() } };
});

vi.mock("@/lib/changelog/whats-new", async () => {
  const actual = await vi.importActual<typeof import("@/lib/changelog/whats-new")>(
    "@/lib/changelog/whats-new",
  );
  return { ...actual, loadReleases: vi.fn() };
});

const SEEN = "/auth/me/changelog-seen";

const RELEASES: ChangelogRelease[] = [
  {
    version: "1.38.0",
    date: "1970-01-02",
    entries: Array.from({ length: 10 }, (_, i) => ({
      type: "added" as const,
      headline: `TEST added ${i}`,
      refs: [],
    })),
  },
  {
    version: "1.37.0",
    date: "1970-01-01",
    entries: [{ type: "fixed", headline: "TEST old fix", refs: [] }],
  },
];

/**
 * Says SETTLED one render after both queries ended. It stands after the dialog,
 * so its effect runs after the dialog's in the same commit: what the dialog
 * decided is on the screen by then.
 */
function Settled() {
  const releases = useChangelogReleases();
  const seen = useChangelogSeen();
  const ended = !releases.isPending && !seen.isPending;
  const [settled, setSettled] = useState(false);
  useEffect(() => setSettled(ended), [ended]);
  return settled ? <div>SETTLED</div> : null;
}

function renderDialog(path = "/", page: ReactNode = <div>CHANGELOG PAGE</div>) {
  render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="/changelog" element={page} />
          <Route path="*" element={<div>HOME</div>} />
        </Routes>
        <WhatsNewDialog />
        <Settled />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

describe("WhatsNewDialog", () => {
  beforeEach(() => {
    vi.mocked(loadReleases).mockReset().mockResolvedValue(RELEASES);
    vi.mocked(api.get).mockReset().mockResolvedValue({ version: "1.37.0" });
    vi.mocked(api.put).mockReset().mockResolvedValue(undefined);
  });

  it("shows only what changed since the last seen release, cut to 8 lines", async () => {
    renderDialog();
    const dialog = await screen.findByRole("dialog", { name: "What's new" });
    expect(dialog).toHaveTextContent("1.37.0 → 1.38.0 · 1 release");
    expect(screen.getByText("TEST added 7")).toBeInTheDocument();
    expect(screen.queryByText("TEST added 8")).not.toBeInTheDocument();
    expect(screen.getByText("and 2 more")).toBeInTheDocument();
    expect(screen.queryByText("TEST old fix")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Got it" })).toHaveFocus();
    expect(api.put).not.toHaveBeenCalled();
  });

  it.each([
    ["Got it", async (user: ReturnType<typeof userEvent.setup>) => user.click(screen.getByRole("button", { name: "Got it" }))],
    ["the close icon", async (user: ReturnType<typeof userEvent.setup>) => user.click(screen.getByRole("button", { name: "Close" }))],
    ["Escape", async (user: ReturnType<typeof userEvent.setup>) => user.keyboard("{Escape}")],
  ])("%s closes it and records the release", async (_, close) => {
    const user = userEvent.setup();
    renderDialog();
    await screen.findByRole("dialog");
    await close(user);
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(api.put).toHaveBeenCalledExactlyOnceWith(SEEN, { version: "1.38.0" });
  });

  it("All changes opens the changelog page, which records the release once", async () => {
    const user = userEvent.setup();
    renderDialog("/", <ChangelogPage />);
    await user.click(await screen.findByRole("link", { name: "All changes" }));
    expect(await screen.findByRole("article", { name: "1.38.0" })).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(api.put).toHaveBeenCalledExactlyOnceWith(SEEN, { version: "1.38.0" });
  });

  it("stays open on a press outside", async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderDialog();
    await screen.findByRole("dialog");
    await user.click(screen.getByTestId("whats-new-backdrop"));
    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(api.put).not.toHaveBeenCalled();
  });

  it("closes even when the release cannot be recorded", async () => {
    vi.mocked(api.put).mockRejectedValue(new Error("TEST"));
    const user = userEvent.setup();
    renderDialog();
    await user.click(await screen.findByRole("button", { name: "Got it" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("shows a new user nothing and records the newest release", async () => {
    vi.mocked(api.get).mockResolvedValue({ version: "" });
    renderDialog();
    await waitFor(() => expect(api.put).toHaveBeenCalledWith(SEEN, { version: "1.38.0" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("shows nothing when the newest release was already seen", async () => {
    vi.mocked(api.get).mockResolvedValue({ version: "1.38.0" });
    renderDialog();
    await screen.findByText("SETTLED");
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(api.put).not.toHaveBeenCalled();
  });

  it("shows and records nothing when the marker cannot be read", async () => {
    vi.mocked(api.get).mockRejectedValue(new Error("TEST"));
    renderDialog();
    await screen.findByText("SETTLED");
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(api.put).not.toHaveBeenCalled();
  });

  it.each(["/changelog", "/changelog/"])("does not open over the changelog page at %s", async (path) => {
    renderDialog(path);
    await screen.findByText("SETTLED");
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });
});
