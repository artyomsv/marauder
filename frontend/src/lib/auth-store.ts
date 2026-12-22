/**
 * Zustand store for auth state.
 *
 * Access and refresh tokens live in localStorage so they survive a page
 * reload. When v1.x lands we'll harden this with a short-lived access
 * token in memory only and a refresh token in an HttpOnly cookie; for
 * v0.1 we're optimising for simplicity.
 */

import { create } from "zustand";
import { persist } from "zustand/middleware";

import type { Me, TokenPair } from "@/lib/api";

type AuthState = {
  accessToken: string | null;
  refreshToken: string | null;
  accessTokenExpiresAt: string | null;
  refreshTokenExpiresAt: string | null;
  user: Me | null;
  /**
   * Changes on every sign-in and sign-out, and stays the same over a token
   * refresh. A request compares it to know that its user is still the one
   * signed in; the tokens cannot tell, because every refresh replaces them.
   */
  session: number;

  /** A sign-in, also one that replaces a user who did not sign out. */
  setTokens: (t: TokenPair) => void;
  /** New tokens for the user who is signed in already. */
  refreshTokens: (t: TokenPair) => void;
  setUser: (u: Me | null) => void;
  logout: () => void;
  isAuthed: () => boolean;
};

const tokenFields = (t: TokenPair) => ({
  accessToken: t.access_token,
  refreshToken: t.refresh_token,
  accessTokenExpiresAt: t.access_token_expires_at,
  refreshTokenExpiresAt: t.refresh_token_expires_at,
});

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      accessToken: null,
      refreshToken: null,
      accessTokenExpiresAt: null,
      refreshTokenExpiresAt: null,
      user: null,
      session: 0,

      setTokens: (t) => set((s) => ({ ...tokenFields(t), session: s.session + 1 })),
      refreshTokens: (t) => set(tokenFields(t)),
      setUser: (u) => set({ user: u }),
      logout: () =>
        set((s) => ({
          accessToken: null,
          refreshToken: null,
          accessTokenExpiresAt: null,
          refreshTokenExpiresAt: null,
          user: null,
          session: s.session + 1,
        })),
      isAuthed: () => !!get().accessToken,
    }),
    {
      name: "marauder-auth",
    },
  ),
);
