import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";

import { SonarrBadge } from "./SonarrBadge";
import type { Topic } from "@/lib/api";

const topicWith = (extra: Topic["Extra"]) => ({ Extra: extra }) as Topic;

describe("SonarrBadge", () => {
  it("renders for topics auto-imported from Sonarr", () => {
    render(<SonarrBadge topic={topicWith({ source: "sonarr" })} />);
    expect(screen.getByText("Sonarr")).toBeInTheDocument();
  });

  it("names the linked series", () => {
    const series = { ID: 7, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "standard" };
    render(<SonarrBadge topic={{ Extra: null, SonarrLink: { InstanceID: "TEST-1", Series: series, NormalizeTitle: false } } as Topic} />);
    expect(screen.getByText("Sonarr: TEST Show")).toBeInTheDocument();
    expect(screen.getByTitle(/TEST Show/)).toBeInTheDocument();
  });

  it.each([
    ["active", { CleanupAfter: "1970-01-08T12:00:00Z", CleanupAction: "delete" }, /will be deleted after/],
    ["active", { CleanupAfter: "1970-01-08T12:00:00Z", CleanupAction: "pause" }, /will be paused after/],
    ["paused", { MissingHandledAt: "1970-01-08T12:00:00Z" }, /Marauder paused this topic/],
    // The user resumed it.
    ["active", { MissingHandledAt: "1970-01-08T12:00:00Z" }, /Linked to the Sonarr series/],
  ])("explains the cleanup of an %s topic with %o", (status, cleanup, title) => {
    const series = { ID: 7, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "standard" };
    const link = { InstanceID: "TEST-1", Series: series, NormalizeTitle: false, ...cleanup };
    render(<SonarrBadge topic={{ Extra: null, Status: status, SonarrLink: link } as Topic} />);
    expect(screen.getByTitle(title)).toBeInTheDocument();
  });

  it("renders nothing for a manually-added topic", () => {
    const { container } = render(<SonarrBadge topic={topicWith({ quality: "1080p" })} />);
    expect(container).toBeEmptyDOMElement();
  });

  it("renders nothing when Extra is null", () => {
    const { container } = render(<SonarrBadge topic={topicWith(null)} />);
    expect(container).toBeEmptyDOMElement();
  });
});
