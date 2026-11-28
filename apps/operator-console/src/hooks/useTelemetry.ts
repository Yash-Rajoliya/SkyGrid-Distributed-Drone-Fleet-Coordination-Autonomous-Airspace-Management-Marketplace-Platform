import { useEffect } from "react";
import { telemetryService } from "../services/telemetry";
import { telemetryActions, useTelemetryStore } from "../store/telemetryStore";

export function useTelemetry(regionId: string) {
  const state = useTelemetryStore();

  useEffect(() => {
    const normalizedRegion = regionId.trim();
    if (!normalizedRegion) {
      return;
    }

    const controller = new AbortController();
    telemetryActions.setRegion(normalizedRegion);

    telemetryService
      .snapshot(normalizedRegion, controller.signal)
      .then(snapshot => {
        if (!controller.signal.aborted) {
          telemetryActions.setSnapshotForRegion(normalizedRegion, snapshot);
        }
      })
      .catch(error => {
        if (!controller.signal.aborted) {
          telemetryActions.setError(error instanceof Error ? error.message : "Telemetry unavailable");
        }
      });

    telemetryService
      .recent(normalizedRegion, 100, controller.signal)
      .then(events => {
        if (!controller.signal.aborted) {
          telemetryActions.addEventsForRegion(normalizedRegion, events);
        }
      })
      .catch(error => {
        if (!controller.signal.aborted) {
          telemetryActions.setError(
            error instanceof Error ? error.message : "Telemetry events unavailable",
          );
        }
      });

    return () => controller.abort();
  }, [regionId]);

  return state;
}