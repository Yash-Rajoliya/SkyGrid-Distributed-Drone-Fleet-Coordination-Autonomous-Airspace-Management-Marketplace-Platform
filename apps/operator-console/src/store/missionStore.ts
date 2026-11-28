import { useSyncExternalStore } from "react";
import type { Mission } from "../types/mission";

interface State {
  missions: Mission[];
  loading: boolean;
  error: string | null;
  updatedAt: string | null;
}

let state: State = {
  missions: [],
  loading: false,
  error: null,
  updatedAt: null,
};

const listeners = new Set<() => void>();
const emit = () => listeners.forEach(fn => fn());

export const missionActions = {
  setLoading(loading: boolean) {
    state = { ...state, loading };
    emit();
  },
  setMissions(missions: Mission[]) {
    state = { ...state, missions, loading: false, error: null, updatedAt: new Date().toISOString() };
    emit();
  },
  setError(error: string) {
    state = { ...state, error, loading: false };
    emit();
  },
  clear() {
    state = { missions: [], loading: false, error: null, updatedAt: null };
    emit();
  },
};

export function useMissionStore() {
  return useSyncExternalStore(
    callback => {
      listeners.add(callback);
      return () => listeners.delete(callback);
    },
    () => state,
    () => state,
  );
}