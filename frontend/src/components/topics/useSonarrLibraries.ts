import { useQuery } from "@tanstack/react-query";

import { api, type SonarrLibrary } from "@/lib/api";
import { QK } from "@/lib/queryKeys";

interface SonarrLibraries {
  // The series of the user's own Sonarr instances. Empty without an instance,
  // so the forms show nothing about Sonarr to a user who has none.
  libraries: SonarrLibrary[];
  // The list could not be read, so an empty one proves nothing.
  failed: boolean;
  retry: () => void;
}

export function useSonarrLibraries(): SonarrLibraries {
  const { data, isError, refetch } = useQuery({
    queryKey: QK.sonarrSeries,
    queryFn: () => api.get<{ instances: SonarrLibrary[] | null }>("/sonarr/series"),
    staleTime: 60_000,
    retry: false,
  });
  return { libraries: data?.instances ?? [], failed: isError, retry: () => void refetch() };
}
