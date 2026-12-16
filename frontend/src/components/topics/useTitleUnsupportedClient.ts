import { useQuery } from "@tanstack/react-query";

import { api } from "@/lib/api";
import { QK } from "@/lib/queryKeys";
import { useUnsupportedClient } from "./useUnsupportedClient";

interface ClientRow {
  id: string;
  display_name: string;
  client_name: string;
  is_default: boolean;
}

// Name of the client that receives the torrents when it cannot name them for
// Sonarr, else null. An empty clientId means the user's default client.
export function useTitleUnsupportedClient(clientId: string | null): string | null {
  const { data } = useQuery({
    queryKey: QK.clients,
    queryFn: () => api.get<{ clients: ClientRow[] | null }>("/clients"),
    staleTime: 60_000,
  });
  const clients = data?.clients ?? [];
  const effectiveId = clientId || clients.find((c) => c.is_default)?.id || "";
  return useUnsupportedClient(clients, effectiveId, "supports_title");
}
