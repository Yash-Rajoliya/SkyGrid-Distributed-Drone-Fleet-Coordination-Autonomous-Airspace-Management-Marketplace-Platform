
import { useSyncExternalStore } from "react";
import type { AutonomyState } from "../services/autonomy";

interface State {
  byDroneId: Record<string, AutonomyState>;
  pendingRequestIds: string[];
}
let state: State = { byDroneId: {}, pendingRequestIds: [] };
const listeners = new Set<() => void>();
const emit = () => listeners.forEach(fn => fn());

export const autonomyActions = {
  setDroneState(value: AutonomyState) {
    state = { ...state, byDroneId: { ...state.byDroneId, [value.droneId]: value } };
    emit();
  },
  addPending(id: string) {
    state = { ...state, pendingRequestIds: [...state.pendingRequestIds, id] };
    emit();
  },
  removePending(id: string) {
    state = { ...state, pendingRequestIds: state.pendingRequestIds.filter(x => x !== id) };
    emit();
  }
};

export function useAutonomyStore() {
  return useSyncExternalStore(
    callback => { listeners.add(callback); return () => listeners.delete(callback); },
    () => state,
    () => state
  );
}
