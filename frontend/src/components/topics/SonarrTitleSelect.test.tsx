import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

vi.mock("@/lib/api", async () => {
  const actual = await vi.importActual<typeof import("@/lib/api")>("@/lib/api");
  return { ...actual, api: { updateTopicSonarr: vi.fn() } };
});

import { api, type SonarrLink } from "@/lib/api";
import { SonarrTitleSelect } from "./SonarrTitleSelect";

const updateTopicSonarr = api.updateTopicSonarr as unknown as ReturnType<typeof vi.fn>;

const link = (NormalizeTitle: boolean | null): SonarrLink => ({
  InstanceID: "TEST-1",
  Series: { ID: 7, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "standard" },
  NormalizeTitle,
});

function show(value: boolean | null) {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <SonarrTitleSelect topicId="t-1" link={link(value)} />
    </QueryClientProvider>,
  );
  return screen.getByLabelText(/TEST Show/) as HTMLSelectElement;
}

describe("SonarrTitleSelect", () => {
  beforeEach(() => vi.clearAllMocks());

  it.each([
    [null, "inherit"],
    [true, "true"],
    [false, "false"],
  ])("shows the stored choice %s", (stored, shown) => {
    expect(show(stored).value).toBe(shown);
  });

  it("saves on change, and null to follow the instance again", async () => {
    updateTopicSonarr.mockResolvedValue(undefined);
    const select = show(null);
    await userEvent.selectOptions(select, "true");
    expect(updateTopicSonarr).toHaveBeenLastCalledWith("t-1", { normalize_title: true });
    await waitFor(() => expect(select).toBeEnabled());
    expect(select.value).toBe("true");
    await userEvent.selectOptions(select, "inherit");
    expect(updateTopicSonarr).toHaveBeenLastCalledWith("t-1", { normalize_title: null });
  });

  it("falls back to the last saved choice, not to the first one", async () => {
    updateTopicSonarr.mockResolvedValueOnce(undefined).mockRejectedValueOnce(new Error("down"));
    const select = show(null);
    await userEvent.selectOptions(select, "true");
    await waitFor(() => expect(select).toBeEnabled());
    await userEvent.selectOptions(select, "false");
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(select.value).toBe("true");
  });

  it("shows the stored choice again when saving fails", async () => {
    updateTopicSonarr.mockRejectedValue(new Error("down"));
    const select = show(false);
    await userEvent.selectOptions(select, "true");
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(select.value).toBe("false");
  });
});
