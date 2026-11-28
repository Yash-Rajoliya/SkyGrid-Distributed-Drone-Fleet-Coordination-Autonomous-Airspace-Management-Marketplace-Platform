
import { useSyncExternalStore } from "react";
import type { Drone } from "../types/drone";

interface State {
  drones: Drone[];
  loading: boolean;
  error: string | null;
  regionId: string;
  updatedAt: string | null;
}

let state: State = {
  drones: [],
  loading: false,
  error: null,
  regionId: "",
  updatedAt: null
};

const listeners = new Set<() => void>();
const emit = () => listeners.forEach(listener => listener());
export const fleetActions = {
  setRegion(regionId: string) { state = { ...state, regionId }; emit(); },
  setLoading(loading: boolean) { state = { ...state, loading }; emit(); },
  setDrones(drones: Drone[]) {
    state = { ...state, drones, error: null, updatedAt: new Date().toISOString() };
    emit();
  },
  setError(error: string) { state = { ...state, error, loading: false }; emit(); },
  clear() { state = { ...state, drones: [], updatedAt: null }; emit(); }
};

export function useFleetStore() {
  return useSyncExternalStore(
    callback => { listeners.add(callback); return () => listeners.delete(callback); },
    () => state,
    () => state
  );
}
