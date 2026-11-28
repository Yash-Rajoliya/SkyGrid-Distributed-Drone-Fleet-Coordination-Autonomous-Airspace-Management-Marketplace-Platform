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
  updatedAt: null,
};

const listeners = new Set<() => void>();
const emit = () => listeners.forEach(listener => listener());

export const fleetActions = {
  setRegion(regionId: string) {
    const normalized = regionId.trim();
    if (state.regionId === normalized) return;
    state = { ...state, regionId: normalized, drones: [], error: null };
    emit();
  },
  setLoading(loading: boolean) {
    state = { ...state, loading };
    emit();
  },
  setDrones(drones: Drone[]) {
    state = { ...state, drones, error: null, updatedAt: new Date().toISOString() };
    emit();
  },
  setDronesForRegion(regionId: string, drones: Drone[]) {
    if (state.regionId !== regionId.trim()) return;
    state = { ...state, drones, error: null, updatedAt: new Date().toISOString() };
    emit();
  },
  setError(error: string) {
    state = { ...state, error, loading: false };
    emit();
  },
  clear() {
    state = { drones: [], loading: false, error: null, regionId: "", updatedAt: null };
    emit();
  },
};

export function useFleetStore() {
  return useSyncExternalStore(
    callback => {
      listeners.add(callback);
      return () => listeners.delete(callback);
    },
    () => state,
    () => state,
  );
}