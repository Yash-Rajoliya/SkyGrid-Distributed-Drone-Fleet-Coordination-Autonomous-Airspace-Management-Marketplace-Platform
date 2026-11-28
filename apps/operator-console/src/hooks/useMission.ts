
import { useEffect } from "react";
import { missionService } from "../services/missions";
import { missionActions, useMissionStore } from "../store/missionStore";

export function useMission(regionId: string) {
  const state = useMissionStore();

  useEffect(() => {
    if (!regionId) return;
    const controller = new AbortController();
    missionActions.setLoading(true);

    missionService.list(regionId, controller.signal)
      .then(missionActions.setMissions)
      .catch(error => {
        if (!controller.signal.aborted) {
          missionActions.setError(error instanceof Error ? error.message : "Mission request failed");
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) missionActions.setLoading(false);
      });

    return () => controller.abort();
  }, [regionId]);

  return state;
}
