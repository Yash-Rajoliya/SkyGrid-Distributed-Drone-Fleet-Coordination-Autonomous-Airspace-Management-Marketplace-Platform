
import { useEffect } from "react";
import { fleetService } from "../services/fleet";
import { fleetActions, useFleetStore } from "../store/fleetStore";

export function useFleet(regionId: string) {
  const state = useFleetStore();

  useEffect(() => {
    if (!regionId) return;
    const controller = new AbortController();
    fleetActions.setRegion(regionId);
    fleetActions.setLoading(true);

    fleetService.list(regionId, controller.signal)
      .then(fleetActions.setDrones)
      .catch(error => {
        if (!controller.signal.aborted) {
          fleetActions.setError(error instanceof Error ? error.message : "Fleet request failed");
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) fleetActions.setLoading(false);
      });

    return () => controller.abort();
  }, [regionId]);

  return state;
}
