
import { useSyncExternalStore } from "react";
import type { Mission } from "../types/mission";

interface State {
  missions: Mission[];
  loading: boolean;
  error: string | null;
}
let state: State = { missions: [], loading: false, error: null };
const listeners = new Set<() => void>();
const emit = () => listeners.forEach(fn => fn());

export const missionActions = {
  setLoading(loading: boolean) { state = { ...state, loading }; emit(); },
  setMissions(missions: Mission[]) { state = { missions, loading: false, error: null }; emit(); },
  setError(error: string) { state = { ...state, error, loading: false }; emit(); }
};

export function useMissionStore() {
  return useSyncExternalStore(
    callback => { listeners.add(callback); return () => listeners.delete(callback); },
    () => state,
    () => state
  );
}
