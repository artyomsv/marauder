import { describe, it, expect } from "vitest";
import { QueryClient } from "@tanstack/react-query";

import { useAuthStore } from "@/lib/auth-store";
import { clearOnSignOut } from "./clear-on-sign-out";

describe("clearOnSignOut", () => {
  it("drops cached answers on sign-out, not on a token refresh", () => {
    const client = new QueryClient();
    const stop = clearOnSignOut(client);
    useAuthStore.setState({ accessToken: "TEST-1" });
    client.setQueryData(["TEST"], "private");

    useAuthStore.setState({ accessToken: "TEST-2" });
    expect(client.getQueryData(["TEST"])).toBe("private");

    useAuthStore.getState().logout();
    expect(client.getQueryData(["TEST"])).toBeUndefined();
    stop();
  });

  it("drops them when a sign-in replaces the open session", () => {
    const tokens = {
      access_token: "TEST",
      refresh_token: "TEST",
      access_token_expires_at: "1970-01-01T00:00:00Z",
      refresh_token_expires_at: "1970-01-01T00:00:00Z",
      token_type: "Bearer",
    };
    const client = new QueryClient();
    useAuthStore.getState().setTokens(tokens);
    const stop = clearOnSignOut(client);
    client.setQueryData(["TEST"], "private");

    useAuthStore.getState().refreshTokens(tokens);
    expect(client.getQueryData(["TEST"])).toBe("private");

    useAuthStore.getState().setTokens(tokens);
    expect(client.getQueryData(["TEST"])).toBeUndefined();
    stop();
    useAuthStore.getState().logout();
  });
});
