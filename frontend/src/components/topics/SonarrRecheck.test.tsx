import { describe, it, expect, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

vi.mock("@/lib/api", async () => {
  const actual = await vi.importActual<typeof import("@/lib/api")>("@/lib/api");
  return { ...actual, api: { recheckTopicSonarr: vi.fn() } };
});

import { api, ApiError } from "@/lib/api";
import { SonarrRecheck } from "./SonarrRecheck";

const recheck = api.recheckTopicSonarr as unknown as ReturnType<typeof vi.fn>;

describe("SonarrRecheck", () => {
  it.each([
    ["asks again", () => recheck.mockResolvedValue(undefined), /Marauder asks Sonarr/],
    [
      "says that there is nothing to ask about",
      () => recheck.mockRejectedValue(new ApiError({ title: "Not Found", status: 404 })),
      /no finished download/,
    ],
    ["shows a failure", () => recheck.mockRejectedValue(new Error("down")), /Could not ask/],
  ])("%s", async (_, setup, text) => {
    setup();
    render(
      <QueryClientProvider client={new QueryClient()}>
        <SonarrRecheck topicId="t-1" />
      </QueryClientProvider>,
    );
    await userEvent.click(screen.getByRole("button"));
    expect(recheck).toHaveBeenCalledWith("t-1");
    expect(await screen.findByText(text)).toBeInTheDocument();
  });
});
