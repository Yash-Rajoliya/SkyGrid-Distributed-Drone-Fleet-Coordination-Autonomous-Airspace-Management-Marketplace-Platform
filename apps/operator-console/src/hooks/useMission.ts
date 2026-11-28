import { useEffect } from "react";
import { missionService } from "../services/missions";
import { missionActions, useMissionStore } from "../store/missionStore";

export function useMission(regionId: string, limit = 100, offset = 0) {
  const state = useMissionStore();

  useEffect(() => {
    const normalizedRegion = regionId.trim();
    if (!normalizedRegion) {
      missionActions.clear();
      return;
    }

    const controller = new AbortController();
    missionActions.clear();
    missionActions.setLoading(true);

    missionService
      .list(normalizedRegion, controller.signal, { limit, offset })
      .then(missions => {
        if (!controller.signal.aborted) {
          missionActions.setMissions(missions);
        }
      })
      .catch(error => {
        if (!controller.signal.aborted) {
          missionActions.setError(
            error instanceof Error ? error.message : "Mission request failed",
          );
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          missionActions.setLoading(false);
        }
      });

    return () => controller.abort();
  }, [regionId, limit, offset]);

  return state;
}