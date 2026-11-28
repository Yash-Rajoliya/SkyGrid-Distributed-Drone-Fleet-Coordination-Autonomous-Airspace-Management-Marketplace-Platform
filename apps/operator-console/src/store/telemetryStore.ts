
import { useSyncExternalStore } from "react";
import type { TelemetryEvent, TelemetrySnapshot } from "../types/telemetry";

interface State {
  snapshot: TelemetrySnapshot | null;
  events: TelemetryEvent[];
  connected: boolean;
  error: string | null;
}
let state: State = { snapshot: null, events: [], connected: false, error: null };
const listeners = new Set<() => void>();
const emit = () => listeners.forEach(fn => fn());

export const telemetryActions = {
  setSnapshot(snapshot: TelemetrySnapshot) { state = { ...state, snapshot, error: null }; emit(); },
  addEvent(event: TelemetryEvent) {
    const events = [event, ...state.events.filter(e => e.eventId !== event.eventId)].slice(0, 500);
    state = { ...state, events };
    emit();
  },
  setConnected(connected: boolean) { state = { ...state, connected }; emit(); },
  setError(error: string) { state = { ...state, error, connected: false }; emit(); }
};

export function useTelemetryStore() {
  return useSyncExternalStore(
    callback => { listeners.add(callback); return () => listeners.delete(callback); },
    () => state,
    () => state
  );
}
