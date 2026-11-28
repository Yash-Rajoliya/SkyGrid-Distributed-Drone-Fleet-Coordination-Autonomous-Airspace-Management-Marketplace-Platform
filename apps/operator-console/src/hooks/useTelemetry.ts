
import { useEffect } from "react";
import { telemetryService } from "../services/telemetry";
import { telemetryActions, useTelemetryStore } from "../store/telemetryStore";

export function useTelemetry(regionId: string) {
  const state = useTelemetryStore();

  useEffect(() => {
    if (!regionId) return;
    const controller = new AbortController();

    telemetryService.snapshot(regionId, controller.signal)
      .then(telemetryActions.setSnapshot)
      .catch(error => {
        if (!controller.signal.aborted) {
          telemetryActions.setError(error instanceof Error ? error.message : "Telemetry unavailable");
        }
      });

    telemetryService.recent(regionId, 100, controller.signal)
      .then(events => events.forEach(telemetryActions.addEvent))
      .catch(error => {
        if (!controller.signal.aborted) {
          telemetryActions.setError(error instanceof Error ? error.message : "Telemetry events unavailable");
        }
      });

    return () => controller.abort();
  }, [regionId]);

  return state;
}
