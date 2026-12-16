import { useQuery } from "@tanstack/react-query";

import { api, type SonarrLibrary } from "@/lib/api";
import { QK } from "@/lib/queryKeys";

// The series of the user's own Sonarr instances. Empty without an instance,
// so the forms show nothing about Sonarr to a user who has none.
export function useSonarrLibraries(): SonarrLibrary[] {
  const { data } = useQuery({
    queryKey: QK.sonarrSeries,
    queryFn: () => api.get<{ instances: SonarrLibrary[] | null }>("/sonarr/series"),
    staleTime: 60_000,
    retry: false,
  });
  return data?.instances ?? [];
}
