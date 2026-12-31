import { describe, it, expect, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { type ReactNode } from "react";
import { pollInterval, ACTIVE_POLL_MS, IDLE_POLL_MS } from "@/components/topics/DeliveryStatus";

// The component talks to the backend only through api.topicStatus, so a
// single mock exercises every render path without a network.
vi.mock("@/lib/api", async () => {
  const actual = await vi.importActual<typeof import("@/lib/api")>("@/lib/api");
  return { ...actual, api: { topicStatus: vi.fn() } };
});

import { api } from "@/lib/api";
import { DeliveryStatus } from "./DeliveryStatus";

const mockApi = api as unknown as { topicStatus: ReturnType<typeof vi.fn> };

function wrap() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
}

describe("DeliveryStatus", () => {
  it("renders nothing when there are no deliveries", async () => {
    mockApi.topicStatus.mockResolvedValue({
      client_supports_status: false,
      deliveries: [],
    });
    const { container } = render(<DeliveryStatus topicId="t1" />, {
      wrapper: wrap(),
    });
    await new Promise((r) => setTimeout(r, 0));
    expect(container.textContent).toBe("");
  });

  it("groups episodes by season with a live percentage and a finished mark", async () => {
    mockApi.topicStatus.mockResolvedValue({
      client_supports_status: true,
      deliveries: [
        {
          label: "s01e01",
          infohash: "aaa",
          delivered_at: "2026-05-30T00:00:00Z",
          state: "downloading",
          percent_done: 0.42,
        },
        {
          label: "s01e02",
          infohash: "bbb",
          delivered_at: "2026-05-30T00:00:00Z",
          state: "seeding",
          percent_done: 1,
        },
      ],
    });
    render(<DeliveryStatus topicId="t1" />, { wrapper: wrap() });

    // Season header shows done/total (e02 finished, e01 still downloading).
    expect(await screen.findByText("Season 1 · 1/2")).toBeInTheDocument();
    // Episode chips are labelled E01/E02, not the raw sNNeNN form; the live
    // percentage renders in its own span beside the label.
    expect(await screen.findByText("E01")).toBeInTheDocument();
    expect(await screen.findByText("42%")).toBeInTheDocument();
    expect(await screen.findByText("E02")).toBeInTheDocument();
    expect(await screen.findByText("2 delivered")).toBeInTheDocument();
  });

  it("sorts episodes ascending and orders seasons even when delivered out of order", async () => {
    mockApi.topicStatus.mockResolvedValue({
      client_supports_status: false,
      deliveries: [
        { label: "s02e01", infohash: "s2e1", delivered_at: "2026-05-30T00:00:03Z", state: "delivered", percent_done: null },
        { label: "s01e03", infohash: "s1e3", delivered_at: "2026-05-30T00:00:02Z", state: "delivered", percent_done: null },
        { label: "s01e01", infohash: "s1e1", delivered_at: "2026-05-30T00:00:01Z", state: "delivered", percent_done: null },
      ],
    });
    const { container } = render(<DeliveryStatus topicId="t1" />, { wrapper: wrap() });

    await screen.findByText("Season 1 · 2/2");
    // Two season headers (1 then 2), and episode chips in ascending order.
    const text = container.textContent ?? "";
    expect(text.indexOf("Season 1")).toBeLessThan(text.indexOf("Season 2"));
    expect(text.indexOf("E01")).toBeLessThan(text.indexOf("E03"));
    expect(await screen.findByText("Season 2 · 1/1")).toBeInTheDocument();
  });

  it("shows a season pack as its episode range and counts its episodes", async () => {
    const at = "2026-05-30T00:00:00Z";
    mockApi.topicStatus.mockResolvedValue({
      client_supports_status: true,
      deliveries: [
        { label: "s01e01", infohash: "p1", delivered_at: at, state: "seeding", percent_done: 1, episodes: [1, 2, 3] },
        { label: "s02e01", infohash: "p2", delivered_at: at, state: "downloading", percent_done: 0.5, episodes: [1, 2, 4] },
        // E02 came alone too: it counts once.
        { label: "s02e02", infohash: "s2e2", delivered_at: at, state: "seeding", percent_done: 1 },
      ],
    });
    render(<DeliveryStatus topicId="t1" />, { wrapper: wrap() });

    expect(await screen.findByText("Season 1 · 3/3")).toBeInTheDocument();
    expect(screen.getByText("E01–E03")).toBeInTheDocument();
    expect(screen.getByText("Season 2 · 1/3")).toBeInTheDocument();
    expect(screen.getByText("E01–E02, E04")).toBeInTheDocument();
    expect(screen.getByText("6 delivered")).toBeInTheDocument();
  });

  it("counts a delivery without live progress as done unless it is known to be unfinished", async () => {
    const at = "2026-05-30T00:00:00Z";
    mockApi.topicStatus.mockResolvedValue({
      client_supports_status: true,
      deliveries: [
        // The client did not answer: one pack had finished, the other had not.
        { label: "s01e01", infohash: "p1", delivered_at: at, state: "delivered", percent_done: null, unfinished: false, episodes: [1, 2] },
        { label: "s02e01", infohash: "p2", delivered_at: at, state: "delivered", percent_done: null, unfinished: true, episodes: [1, 2] },
      ],
    });
    render(<DeliveryStatus topicId="t1" />, { wrapper: wrap() });

    expect(await screen.findByText("Season 1 · 2/2")).toBeInTheDocument();
    expect(screen.getByText("Season 2 · 0/2")).toBeInTheDocument();
  });

  it("shows delivered-only labels when the client lacks live status", async () => {
    mockApi.topicStatus.mockResolvedValue({
      client_supports_status: false,
      deliveries: [
        {
          label: "Some.Release.1080p",
          infohash: "ccc",
          delivered_at: "2026-05-30T00:00:00Z",
          state: "delivered",
          percent_done: null,
        },
      ],
    });
    render(<DeliveryStatus topicId="t1" />, { wrapper: wrap() });

    expect(await screen.findByText("Some.Release.1080p")).toBeInTheDocument();
  });

  it("explains 2+ single-torrent deliveries as a re-issue and copies the full label", async () => {
    const longLabel =
      "Малахит (1 сезон: 1-4 серии из 8) / 2026 / РУ, СТ / 4K, HEVC, SDR / WEB-DL (2160p)";
    mockApi.topicStatus.mockResolvedValue({
      client_supports_status: true,
      deliveries: [
        { label: longLabel, infohash: "93cd6247", delivered_at: "2026-06-24T12:24:00Z", state: "seeding", percent_done: 1 },
        { label: longLabel, infohash: "ba3353cb", delivered_at: "2026-06-26T08:16:00Z", state: "downloading", percent_done: 0 },
      ],
    });
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.assign(navigator, { clipboard: { writeText } });

    render(<DeliveryStatus topicId="t1" />, { wrapper: wrap() });

    // The re-issue note appears once two distinct torrents were delivered.
    expect(await screen.findByText(/tracker re-issued this torrent/)).toBeInTheDocument();
    // The full (untruncated) label stays in the DOM for both versions.
    expect(screen.getAllByText(longLabel).length).toBe(2);

    // The copy button lifts the full label (not a truncated view) to clipboard.
    const copyButtons = screen.getAllByRole("button", { name: "Copy label" });
    expect(copyButtons.length).toBe(2);
    await userEvent.click(copyButtons[0]);
    expect(writeText).toHaveBeenCalledWith(longLabel);
  });

  it("omits the re-issue note for a single delivery", async () => {
    mockApi.topicStatus.mockResolvedValue({
      client_supports_status: false,
      deliveries: [
        { label: "Some.Release.1080p", infohash: "ccc", delivered_at: "2026-05-30T00:00:00Z", state: "delivered", percent_done: null },
      ],
    });
    render(<DeliveryStatus topicId="t1" />, { wrapper: wrap() });
    await screen.findByText("Some.Release.1080p");
    expect(screen.queryByText(/tracker re-issued/)).not.toBeInTheDocument();
  });
});

describe("pollInterval", () => {
  const downloading = [{ state: "downloading" }];
  const idle = [{ state: "seeding" }];

  it("disables polling while SSE is connected", () => {
    expect(pollInterval(true, downloading)).toBe(false);
    expect(pollInterval(true, idle)).toBe(false);
  });

  it("polls fast when disconnected and a delivery is active", () => {
    expect(pollInterval(false, downloading)).toBe(ACTIVE_POLL_MS);
  });

  it("polls slow when disconnected and nothing is active", () => {
    expect(pollInterval(false, idle)).toBe(IDLE_POLL_MS);
  });
});
