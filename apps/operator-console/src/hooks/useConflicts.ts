
import { useEffect, useState } from "react";
import { airspaceService } from "../services/airspace";
import type { Conflict } from "../types/airspace";

export function useConflicts(regionId: string) {
  const [conflicts, setConflicts] = useState<Conflict[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!regionId) return;
    const controller = new AbortController();
    setLoading(true);
    setError(null);

    airspaceService.conflicts(regionId, controller.signal)
      .then(setConflicts)
      .catch(e => {
        if (!controller.signal.aborted) setError(e instanceof Error ? e.message : "Conflicts unavailable");
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });

    return () => controller.abort();
  }, [regionId]);

  return { conflicts, loading, error };
}
