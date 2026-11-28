import { useEffect, useState } from "react";
import { airspaceService } from "../services/airspace";
import type { Conflict } from "../types/airspace";

export function useConflicts(regionId: string) {
  const [conflicts, setConflicts] = useState<Conflict[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const normalizedRegion = regionId.trim();
    if (!normalizedRegion) {
      setConflicts([]);
      setLoading(false);
      setError(null);
      return;
    }

    const controller = new AbortController();
    setConflicts([]);
    setLoading(true);
    setError(null);

    airspaceService
      .conflicts(normalizedRegion, controller.signal)
      .then(items => {
        if (!controller.signal.aborted) {
          setConflicts(Array.isArray(items) ? items : []);
          setError(null);
        }
      })
      .catch(e => {
        if (!controller.signal.aborted) {
          setConflicts([]);
          setError(e instanceof Error ? e.message : "Conflicts unavailable");
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      });

    return () => controller.abort();
  }, [regionId]);

  return { conflicts, loading, error };
}