import type { ReactNode } from "react";
import { expect, it, vi } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

import { api } from "@/lib/api";
import { QK } from "@/lib/queryKeys";
import { useMarkChangelogSeen } from "./useChangelog";

vi.mock("@/lib/api", async () => {
  const actual = await vi.importActual<typeof import("@/lib/api")>("@/lib/api");
  return { ...actual, api: { put: vi.fn() } };
});

it("does not put the marker back into the cache after a sign-out cleared it", async () => {
  let answer: (value: unknown) => void = () => {};
  vi.mocked(api.put).mockReturnValue(new Promise((resolve) => (answer = resolve)));
  const client = new QueryClient();
  const { result } = renderHook(() => useMarkChangelogSeen(), {
    wrapper: ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    ),
  });

  const marking = result.current("1.38.0");
  expect(client.getQueryData(QK.changelogSeen)).toEqual({ version: "1.38.0" });

  client.clear(); // what clearOnSignOut does
  await act(async () => {
    answer(undefined);
    await marking;
  });
  expect(client.getQueryData(QK.changelogSeen)).toBeUndefined();
});
