import { describe, it, expect, vi, beforeEach } from "vitest";
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

vi.mock("@/lib/api", async () => {
  const actual = await vi.importActual<typeof import("@/lib/api")>("@/lib/api");
  return {
    ...actual,
    api: { get: vi.fn(), updateTopicSonarr: vi.fn(), removeTopicSonarr: vi.fn() },
  };
});

import { api, type SonarrLink, type Topic } from "@/lib/api";
import { QK } from "@/lib/queryKeys";
import { SonarrLinkSection } from "./SonarrLinkSection";

const mockApi = api as unknown as {
  get: ReturnType<typeof vi.fn>;
  updateTopicSonarr: ReturnType<typeof vi.fn>;
  removeTopicSonarr: ReturnType<typeof vi.fn>;
};

const SHOW = { tvdb_id: 700, title: "TEST Show", year: 1970, type: "standard" };
const OTHER = { tvdb_id: 900, title: "TEST Other", year: 0, type: "anime" };
const LINK: SonarrLink = {
  InstanceID: "i-1",
  Series: { ID: 7, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "standard" },
  NormalizeTitle: true,
};
const PROPOSAL = {
  topic_title: "TEST topic title",
  series: SHOW,
  title: "TEST Show S01E01-E03",
  result: "set",
  numbering: "S01E01-E03",
  gaps: false,
  custom_formats: ["TEST studio"],
  lost_formats: [] as string[],
  files_known: true,
};

let instances: unknown[] | null;
let proposal: unknown;

function show(link: SonarrLink | null) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <SonarrLinkSection topic={{ ID: "t-1", SonarrLink: link } as Topic} clientId="" />
    </QueryClientProvider>,
  );
  // What the Topics page does when it reads the list again.
  return (fresh: Partial<Topic>) =>
    act(async () => client.setQueryData(QK.topics, { topics: [{ ID: "t-1", ...fresh }] }));
}

beforeEach(() => {
  vi.resetAllMocks();
  proposal = PROPOSAL;
  instances = [
    { instance_id: "i-1", instance_name: "TEST main", unreachable: false, series: [OTHER, SHOW] },
    { instance_id: "i-2", instance_name: "TEST down", unreachable: true, series: [] },
  ];
  mockApi.get.mockImplementation((path: string) => {
    if (path === "/sonarr/series") return instances ? Promise.resolve({ instances }) : Promise.reject(new Error("down"));
    if (path.includes("/sonarr/preview"))
      return proposal ? Promise.resolve(proposal) : Promise.reject(new Error("down"));
    return Promise.resolve({ clients: [] });
  });
});

describe("SonarrLinkSection", () => {
  it("is absent without a link and without a Sonarr instance", async () => {
    instances = [];
    show(null);
    await waitFor(() => expect(mockApi.get).toHaveBeenCalledWith("/sonarr/series"));
    expect(screen.queryByRole("region", { name: "Sonarr" })).not.toBeInTheDocument();
  });

  it("warns about the cleanup until the link is removed", async () => {
    mockApi.removeTopicSonarr.mockResolvedValue(undefined);
    show({ ...LINK, CleanupAfter: "1970-01-08T12:00:00Z", CleanupAction: "delete" });
    expect(screen.getByText(/will be deleted after .*remove the link/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Remove the link" }));
    await waitFor(() => expect(screen.queryByText(/will be deleted after/)).not.toBeInTheDocument());
  });

  it("keeps the cleanup notice up to date while the card is open", async () => {
    const refetched = show(LINK);
    const missing = { ...LINK, CleanupAfter: "1970-01-08T12:00:00Z", CleanupAction: "pause" as const };
    const gone = () =>
      waitFor(() => expect(screen.queryByText(/will be paused after/)).not.toBeInTheDocument());
    await gone();
    await refetched({ SonarrLink: missing });
    expect(await screen.findByText(/will be paused after/)).toBeInTheDocument();
    // The list names another series than the card: its date is not about this one.
    await refetched({ SonarrLink: { ...missing, Series: { ...LINK.Series, TVDBID: 900 } } });
    await gone();
    await refetched({ SonarrLink: missing });
    expect(await screen.findByText(/will be paused after/)).toBeInTheDocument();
    await refetched({ SonarrLink: LINK });
    await gone();
  });

  it("links a topic added by hand after showing the preview", async () => {
    mockApi.updateTopicSonarr.mockResolvedValue(undefined);
    show(null);
    await userEvent.click(await screen.findByRole("button", { name: "Choose a series" }));
    expect(screen.getByText(/TEST down did not answer/)).toBeInTheDocument();

    await userEvent.type(screen.getByLabelText("Find a series"), "show{Enter}");
    expect(screen.queryByRole("option", { name: "TEST Other" })).not.toBeInTheDocument();
    await userEvent.selectOptions(screen.getByLabelText("Sonarr series"), "TEST Show (1970)");
    expect(await screen.findByText("TEST Show S01E01-E03")).toBeInTheDocument();
    expect(mockApi.get).toHaveBeenCalledWith(
      "/topics/t-1/sonarr/preview?instance_id=i-1&tvdb_id=700",
    );
    expect(mockApi.updateTopicSonarr).not.toHaveBeenCalled();

    await userEvent.click(screen.getByRole("button", { name: "Save the series" }));
    expect(mockApi.updateTopicSonarr).toHaveBeenCalledWith("t-1", {
      instance_id: "i-1",
      tvdb_id: 700,
      normalize_title: false,
    });
    expect(await screen.findByRole("button", { name: "Change" })).toBeInTheDocument();
    expect(screen.getByRole("checkbox", { name: /TEST Show/ })).not.toBeChecked();
  });

  it("keeps the title setting when the series is corrected", async () => {
    mockApi.updateTopicSonarr.mockResolvedValue(undefined);
    show(LINK);
    await userEvent.click(await screen.findByRole("button", { name: "Change" }));
    await userEvent.selectOptions(screen.getByLabelText("Sonarr series"), "TEST Other");
    await userEvent.click(screen.getByRole("button", { name: "Save the series" }));
    expect(mockApi.updateTopicSonarr).toHaveBeenCalledWith("t-1", {
      instance_id: "i-1",
      tvdb_id: 900,
      normalize_title: true,
    });
    expect(await screen.findByRole("checkbox", { name: /TEST Other/ })).toBeChecked();
  });

  it("removes the link, and keeps it on screen when that fails", async () => {
    mockApi.removeTopicSonarr
      .mockRejectedValueOnce(new Error("down"))
      .mockResolvedValueOnce(undefined);
    show(LINK);
    const remove = screen.getByRole("button", { name: "Remove the link" });
    await userEvent.click(remove);
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(screen.getByRole("checkbox", { name: /TEST Show/ })).toBeInTheDocument();

    await userEvent.click(remove);
    expect(await screen.findByText("Not linked")).toBeInTheDocument();
    expect(mockApi.removeTopicSonarr).toHaveBeenCalledTimes(2);
  });

  it("shows the custom formats, and warns about those the name lost", async () => {
    proposal = { ...PROPOSAL, lost_formats: ["TEST lost"] };
    show(LINK);
    expect(await screen.findByText("TEST studio")).toBeInTheDocument();
    expect(screen.getByText(/not to the new name: TEST lost/)).toBeInTheDocument();
  });

  it("says why a torrent keeps its name", async () => {
    proposal = {
      ...PROPOSAL,
      title: "",
      result: "no_episodes",
      numbering: "",
      files_known: false,
    };
    show(LINK);
    expect(await screen.findByText("The torrent keeps its own name")).toBeInTheDocument();
    expect(screen.getByText("The seasons and episodes are not clear.")).toBeInTheDocument();
    expect(screen.getByText(/The files are not known yet/)).toBeInTheDocument();
  });

  it("shows a failed preview as a failure", async () => {
    proposal = null;
    show(LINK);
    expect(await screen.findByText(/No preview/)).toBeInTheDocument();
  });

  it("says that the series could not be read, and tries again", async () => {
    const list = instances;
    instances = null;
    show(null);
    const retry = await screen.findByRole("button", { name: "Try again" });
    instances = list;
    await userEvent.click(retry);
    expect(await screen.findByRole("button", { name: "Choose a series" })).toBeInTheDocument();
  });

  it("does not bring a removed link back when a title save ends late", async () => {
    let finish = () => {};
    mockApi.updateTopicSonarr.mockReturnValue(new Promise<void>((resolve) => (finish = resolve)));
    mockApi.removeTopicSonarr.mockResolvedValue(undefined);
    show(LINK);
    await userEvent.click(screen.getByRole("checkbox", { name: /TEST Show/ }));
    await userEvent.click(screen.getByRole("button", { name: "Remove the link" }));
    expect(await screen.findByText("Not linked")).toBeInTheDocument();
    await act(async () => finish());
    expect(screen.getByText("Not linked")).toBeInTheDocument();
  });

  it("names the category that Sonarr must watch", () => {
    show(LINK);
    expect(screen.getByText(/set the same category/)).toBeInTheDocument();
  });
});
