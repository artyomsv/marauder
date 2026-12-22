import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { api, type TokenPair } from "@/lib/api";
import { useAuthStore } from "@/lib/auth-store";

const tokens = (name: string): TokenPair => ({
  access_token: `TEST-access-${name}`,
  refresh_token: `TEST-refresh-${name}`,
  access_token_expires_at: "1970-01-01T00:00:00Z",
  refresh_token_expires_at: "1970-01-01T00:00:00Z",
  token_type: "Bearer",
});
const answer = (status: number, body: unknown = null) =>
  new Response(body === null ? null : JSON.stringify(body), { status });
const unauthorized = () => answer(401, { title: "Unauthorized", status: 401 });

const fetchMock = vi.fn<typeof fetch>();
const paths = () => fetchMock.mock.calls.map(([url]) => String(url));

/** A fetch whose answer the test gives later. */
function pendingFetch(): (response: Response) => void {
  let give: (response: Response) => void = () => {};
  fetchMock.mockReturnValueOnce(new Promise((resolve) => (give = resolve)));
  return (response) => give(response);
}

const SWITCHES: [string, () => void][] = [
  ["a sign-out and a sign-in", () => {
    useAuthStore.getState().logout();
    useAuthStore.getState().setTokens(tokens("B"));
  }],
  ["a sign-in over the open session", () => useAuthStore.getState().setTokens(tokens("B"))],
];

beforeEach(() => {
  fetchMock.mockReset();
  vi.stubGlobal("fetch", fetchMock);
  useAuthStore.getState().setTokens(tokens("A"));
});

afterEach(() => {
  useAuthStore.getState().logout();
  vi.unstubAllGlobals();
});

it("refreshes once and repeats the request in the same session", async () => {
  fetchMock
    .mockResolvedValueOnce(unauthorized())
    .mockResolvedValueOnce(answer(200, tokens("A2")))
    .mockResolvedValueOnce(answer(204));
  await api.put("/x", {});
  expect(paths()).toEqual(["/api/v1/x", "/api/v1/auth/refresh", "/api/v1/x"]);
  expect(useAuthStore.getState().accessToken).toBe("TEST-access-A2");
});

it("signs out when the refresh fails in the same session", async () => {
  fetchMock.mockResolvedValueOnce(unauthorized()).mockResolvedValueOnce(unauthorized());
  await expect(api.get("/x")).rejects.toThrow("Unauthorized");
  expect(useAuthStore.getState().accessToken).toBeNull();
});

it.each(SWITCHES)("does not act on the next user's session when a 401 arrives after %s", async (_, switchUser) => {
  const give = pendingFetch();
  const call = api.put("/x", {});
  switchUser();
  give(unauthorized());
  await expect(call).rejects.toThrow("Unauthorized");
  expect(paths()).toEqual(["/api/v1/x"]);
  expect(useAuthStore.getState().accessToken).toBe("TEST-access-B");
});

it.each(SWITCHES)("drops a refresh that ends after %s", async (_, switchUser) => {
  fetchMock.mockResolvedValueOnce(unauthorized());
  const give = pendingFetch();
  const call = api.put("/x", {});
  await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2));
  switchUser();
  give(answer(200, tokens("A2")));
  await expect(call).rejects.toThrow("Unauthorized");
  expect(paths()).toEqual(["/api/v1/x", "/api/v1/auth/refresh"]);
  expect(useAuthStore.getState().accessToken).toBe("TEST-access-B");
});
