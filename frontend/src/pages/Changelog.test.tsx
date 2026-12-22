import { beforeEach, describe, expect, it, vi } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

import { api } from "@/lib/api";
import { loadReleases } from "@/lib/changelog/whats-new";
import { ChangelogPage } from "./Changelog";

vi.mock("@/lib/api", async () => {
  const actual = await vi.importActual<typeof import("@/lib/api")>("@/lib/api");
  return { ...actual, api: { put: vi.fn() } };
});

vi.mock("@/lib/changelog/whats-new", async () => {
  const actual = await vi.importActual<typeof import("@/lib/changelog/whats-new")>(
    "@/lib/changelog/whats-new",
  );
  return { ...actual, loadReleases: vi.fn() };
});

function renderPage() {
  render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
      <ChangelogPage />
    </QueryClientProvider>,
  );
}

describe("ChangelogPage", () => {
  beforeEach(() => {
    vi.mocked(loadReleases).mockReset();
    vi.mocked(api.put).mockReset().mockResolvedValue(undefined);
  });

  it("lists every release, links the refs and records the newest as seen", async () => {
    vi.mocked(loadReleases).mockResolvedValue([
      {
        version: "1.38.0",
        date: "1970-01-02",
        entries: [{ type: "added", headline: "TEST added", refs: ["artyomsv/marauder#1"] }],
      },
      { version: "1.37.0", date: "1970-01-01", entries: [] },
    ]);
    renderPage();

    const newest = await screen.findByRole("article", { name: "1.38.0" });
    expect(within(newest).getByText("TEST added")).toBeInTheDocument();
    expect(within(newest).getByRole("link", { name: "artyomsv/marauder#1" })).toHaveAttribute(
      "href",
      "https://github.com/artyomsv/marauder/issues/1",
    );
    expect(screen.getAllByRole("article").map((a) => a.getAttribute("aria-label"))).toEqual([
      "1.38.0",
      "1.37.0",
    ]);
    expect(
      within(screen.getByRole("article", { name: "1.37.0" })).getByText("No user-facing changes"),
    ).toBeInTheDocument();
    await waitFor(() =>
      expect(api.put).toHaveBeenCalledExactlyOnceWith("/auth/me/changelog-seen", { version: "1.38.0" }),
    );
  });

  it("says so when no release is recorded, and records nothing", async () => {
    vi.mocked(loadReleases).mockResolvedValue([]);
    renderPage();
    expect(await screen.findByText("No releases recorded yet")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Older releases on GitHub" })).toBeInTheDocument();
    expect(api.put).not.toHaveBeenCalled();
  });

  it("shows an error when the releases cannot be loaded", async () => {
    vi.mocked(loadReleases).mockRejectedValue(new Error("TEST"));
    renderPage();
    expect(await screen.findByText("The changelog could not be loaded.")).toBeInTheDocument();
  });
});
