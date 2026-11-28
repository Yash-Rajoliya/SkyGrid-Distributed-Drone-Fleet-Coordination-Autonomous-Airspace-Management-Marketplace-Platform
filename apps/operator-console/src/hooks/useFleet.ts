import { useEffect } from "react";
import { fleetService } from "../services/fleet";
import { fleetActions, useFleetStore } from "../store/fleetStore";

export function useFleet(regionId: string) {
  const state = useFleetStore();

  useEffect(() => {
    const normalizedRegion = regionId.trim();
    if (!normalizedRegion) {
      fleetActions.clear();
      return;
    }

    const controller = new AbortController();
    fleetActions.setRegion(normalizedRegion);
    fleetActions.setLoading(true);

    fleetService
      .list(normalizedRegion, controller.signal)
      .then(drones => {
        if (!controller.signal.aborted) {
          fleetActions.setDronesForRegion(normalizedRegion, drones);
        }
      })
      .catch(error => {
        if (!controller.signal.aborted) {
          fleetActions.setError(error instanceof Error ? error.message : "Fleet request failed");
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          fleetActions.setLoading(false);
        }
      });

    return () => controller.abort();
  }, [regionId]);

  return state;
}