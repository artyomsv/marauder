import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

vi.mock("@/lib/api", async () => {
  const actual = await vi.importActual<typeof import("@/lib/api")>("@/lib/api");
  return { ...actual, api: { get: vi.fn(), updateTopicSonarr: vi.fn() } };
});

import { api } from "@/lib/api";
import { SonarrTitleToggle } from "./SonarrTitleToggle";

const mockApi = api as unknown as {
  get: ReturnType<typeof vi.fn>;
  updateTopicSonarr: ReturnType<typeof vi.fn>;
};

function show(normalizeTitle: boolean, clientId: string | null = "c1") {
  const link = {
    InstanceID: "TEST-1",
    Series: { ID: 7, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "standard" },
    NormalizeTitle: normalizeTitle,
  };
  render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
      <SonarrTitleToggle topicId="t-1" clientId={clientId} link={link} />
    </QueryClientProvider>,
  );
  return screen.getByRole("checkbox", { name: /TEST Show/ });
}

describe("SonarrTitleToggle", () => {
  beforeEach(() => {
    vi.resetAllMocks();
    mockApi.get.mockImplementation((path: string) =>
      Promise.resolve(
        path === "/clients"
          ? {
              clients: [
                { id: "c1", display_name: "Box A", client_name: "qbittorrent", is_default: false },
                { id: "c2", display_name: "Box B", client_name: "transmission", is_default: true },
              ],
            }
          : {
              clients: [
                { name: "qbittorrent", supports_title: true },
                { name: "transmission", supports_title: false },
              ],
            },
      ),
    );
  });

  it("saves on change", async () => {
    mockApi.updateTopicSonarr.mockResolvedValue(undefined);
    const box = show(false);
    await userEvent.click(box);
    expect(mockApi.updateTopicSonarr).toHaveBeenCalledWith("t-1", { normalize_title: true });
    await waitFor(() => expect(box).toBeEnabled());
    expect(box).toBeChecked();
  });

  it("falls back to the last saved choice, not to the first one", async () => {
    mockApi.updateTopicSonarr
      .mockResolvedValueOnce(undefined)
      .mockRejectedValueOnce(new Error("down"));
    const box = show(false);
    await userEvent.click(box);
    await waitFor(() => expect(box).toBeEnabled());
    await userEvent.click(box);
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(box).toBeChecked();
  });

  it("is disabled when the default client cannot name torrents", async () => {
    const box = show(false, null);
    expect(await screen.findByText(/Box B/)).toBeInTheDocument();
    expect(box).toBeDisabled();
  });

  it("can still be turned off on such a client", async () => {
    const box = show(true, "c2");
    expect(await screen.findByText(/Box B/)).toBeInTheDocument();
    expect(box).toBeEnabled();
  });
});
