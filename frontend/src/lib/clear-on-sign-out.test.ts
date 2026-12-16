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
});
