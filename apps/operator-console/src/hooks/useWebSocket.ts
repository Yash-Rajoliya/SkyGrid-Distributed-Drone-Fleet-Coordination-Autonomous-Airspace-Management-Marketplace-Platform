
import { useEffect, useRef, useState } from "react";
import type { TelemetryEvent } from "../types/telemetry";
import { telemetryActions } from "../store/telemetryStore";

function isTelemetryEvent(value: unknown): value is TelemetryEvent {
  if (!value || typeof value !== "object") return false;
  const v = value as Partial<TelemetryEvent>;
  return typeof v.eventId === "string"
    && typeof v.droneId === "string"
    && typeof v.regionId === "string"
    && typeof v.timestamp === "string"
    && ["position", "health", "battery", "command_ack", "emergency"].includes(v.eventType ?? "");
}

export function useWebSocket(regionId: string) {
  const [connected, setConnected] = useState(false);
  const [lastMessageAt, setLastMessageAt] = useState<string | null>(null);
  const socketRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    const configured = (import.meta as ImportMeta & {
      env: Record<string, string | undefined>
    }).env.VITE_WS_URL;

    if (!configured || !regionId) {
      setConnected(false);
      telemetryActions.setConnected(false);
      return;
    }

    const url = new URL(configured, window.location.href);
    if (url.protocol !== "wss:" && url.protocol !== "ws:") return;
    url.searchParams.set("regionId", regionId);

    const socket = new WebSocket(url);
    socketRef.current = socket;

    socket.onopen = () => {
      setConnected(true);
      telemetryActions.setConnected(true);
    };
    socket.onmessage = event => {
      try {
        const payload: unknown = JSON.parse(String(event.data));
        if (isTelemetryEvent(payload) && payload.regionId === regionId) {
          telemetryActions.addEvent(payload);
          setLastMessageAt(new Date().toISOString());
        }
      } catch {
        // Malformed events are discarded; never execute or trust message content.
      }
    };
    socket.onerror = () => {
      setConnected(false);
      telemetryActions.setConnected(false);
    };
    socket.onclose = () => {
      setConnected(false);
      telemetryActions.setConnected(false);
    };

    return () => {
      socket.close(1000, "Region changed or component unmounted");
      socketRef.current = null;
    };
  }, [regionId]);

  return { connected, lastMessageAt };
}
