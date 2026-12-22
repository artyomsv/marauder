import { describe, expect, it } from "vitest";

import {
  compareVersions,
  decideWhatsNew,
  groupEntries,
  loadReleases,
  type ChangelogEntryType,
  type ChangelogRelease,
} from "./whats-new";

function release(version: string, ...entries: [ChangelogEntryType, string][]): ChangelogRelease {
  return {
    version,
    date: "1970-01-01",
    entries: entries.map(([type, headline]) => ({ type, headline, refs: [] })),
  };
}

describe("compareVersions", () => {
  it("compares the parts as numbers", () => {
    expect(compareVersions("1.10.0", "1.9.0")).toBeGreaterThan(0);
    expect(compareVersions("1.9.9", "2.0.0")).toBeLessThan(0);
    expect(compareVersions("1.2.3", "1.2.3")).toBe(0);
  });

  it("answers null for anything that is not X.Y.Z", () => {
    expect(compareVersions("dev", "1.0.0")).toBeNull();
    expect(compareVersions("1.0.0", "v1.0.0")).toBeNull();
  });
});

describe("groupEntries", () => {
  it("orders the groups and folds deprecated and removed into changed", () => {
    const groups = groupEntries([
      release("1.0.0", ["fixed", "F"], ["removed", "R"], ["security", "S"], ["deprecated", "D"], ["added", "A"]),
    ]);
    expect(groups.map((g) => [g.key, g.entries.map((e) => e.headline)])).toEqual([
      ["added", ["A"]],
      ["changed", ["R", "D"]],
      ["security", ["S"]],
      ["fixed", ["F"]],
    ]);
  });

  it("shows a headline repeated in two releases once", () => {
    const groups = groupEntries([release("1.0.1", ["fixed", "F"]), release("1.0.0", ["fixed", "F"])]);
    expect(groups[0].entries).toHaveLength(1);
  });

  it("keeps the refs of every entry with the same headline, each once", () => {
    const entry = (...refs: string[]) => ({ type: "fixed" as const, headline: "F", refs });
    const groups = groupEntries([
      { version: "1.0.0", date: "1970-01-01", entries: [entry("a/b#1", "a/b#2"), entry("a/b#2", "a/b#3")] },
    ]);
    expect(groups[0].entries).toEqual([entry("a/b#1", "a/b#2", "a/b#3")]);
  });
});

describe("decideWhatsNew", () => {
  const releases = [
    release("1.10.0", ["added", "ten"]),
    release("1.9.1"),
    release("1.9.0", ["added", "nine"]),
  ];

  it("records the newest release for a user with no marker, and shows nothing", () => {
    expect(decideWhatsNew({ seen: "", releases })).toEqual({ kind: "mark", version: "1.10.0" });
  });

  it("shows the releases after the marker that have entries", () => {
    expect(decideWhatsNew({ seen: "1.8.0", releases })).toEqual({
      kind: "show",
      version: "1.10.0",
      from: "1.8.0",
      releases: [releases[0], releases[2]],
    });
    expect(decideWhatsNew({ seen: "1.9.0", releases })).toMatchObject({ releases: [releases[0]] });
  });

  it("records a release that has nothing to show", () => {
    expect(decideWhatsNew({ seen: "1.9.0", releases: releases.slice(1) })).toEqual({
      kind: "mark",
      version: "1.9.1",
    });
  });

  it("does nothing when the marker is current, newer or unreadable, or nothing is recorded", () => {
    for (const seen of ["1.10.0", "2.0.0", "dev"]) {
      expect(decideWhatsNew({ seen, releases })).toEqual({ kind: "none" });
    }
    expect(decideWhatsNew({ seen: "", releases: [] })).toEqual({ kind: "none" });
  });
});

// The real file: the release step writes it and nobody reviews that commit.
describe("releases.json", () => {
  it("is well-formed and newest first", async () => {
    const releases = await loadReleases();
    for (const r of releases) {
      expect(r.version).toMatch(/^\d+\.\d+\.\d+$/);
      expect(r.date).toMatch(/^\d{4}-\d{2}-\d{2}$/);
      for (const e of r.entries) {
        expect(["added", "changed", "deprecated", "removed", "fixed", "security"]).toContain(e.type);
        expect(e.headline).not.toBe("");
        for (const ref of e.refs) expect(ref).toMatch(/^[\w.-]+\/[\w.-]+#\d+$/);
      }
    }
    for (let i = 1; i < releases.length; i++) {
      expect(compareVersions(releases[i - 1].version, releases[i].version)).toBeGreaterThan(0);
    }
  });
});
