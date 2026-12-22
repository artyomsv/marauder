import { type QueryClient } from "@tanstack/react-query";

import { useAuthStore } from "@/lib/auth-store";

// Drops every cached answer when the user signs out, or when another sign-in
// replaces them without a sign-out. Query keys carry no user
// id, so without this the next user of the same browser would see the answers
// of the last one while they are fresh.
export function clearOnSignOut(client: QueryClient): () => void {
  return useAuthStore.subscribe((state, previous) => {
    if (!previous.accessToken) return;
    if (!state.accessToken || state.session !== previous.session) client.clear();
  });
}
