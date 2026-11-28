import { useEffect, useRef, useState } from "react";
import type { TelemetryEvent } from "../types/telemetry";
import { telemetryActions } from "../store/telemetryStore";

function isTelemetryEvent(value: unknown): value is TelemetryEvent {
  if (!value || typeof value !== "object") return false;
  const v = value as Partial<TelemetryEvent>;
  return (
    typeof v.eventId === "string" &&
    v.eventId.trim().length > 0 &&
    typeof v.droneId === "string" &&
    v.droneId.trim().length > 0 &&
    typeof v.regionId === "string" &&
    typeof v.timestamp === "string" &&
    !Number.isNaN(Date.parse(v.timestamp)) &&
    ["position", "health", "battery", "command_ack", "emergency"].includes(v.eventType ?? "")
  );
}

export function useWebSocket(regionId: string) {
  const [connected, setConnected] = useState(false);
  const [lastMessageAt, setLastMessageAt] = useState<string | null>(null);
  const socketRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    const normalizedRegion = regionId.trim();
    const configured = (
      import.meta as ImportMeta & {
        env: Record<string, string | undefined>;
      }
    ).env.VITE_WS_URL;

    if (socketRef.current) {
      socketRef.current.close(1000, "Replacing active subscription");
      socketRef.current = null;
    }

    if (!configured || !normalizedRegion) {
      setConnected(false);
      telemetryActions.setConnected(false);
      return;
    }

    const url = new URL(configured, window.location.href);
    if (url.protocol !== "wss:" && url.protocol !== "ws:") {
      setConnected(false);
      telemetryActions.setConnected(false);
      return;
    }
    url.searchParams.set("regionId", normalizedRegion);

    let disposed = false;
    const socket = new WebSocket(url);
    socketRef.current = socket;

    socket.onopen = () => {
      if (disposed || socketRef.current !== socket) return;
      setConnected(true);
      telemetryActions.setConnected(true);
    };

    socket.onmessage = event => {
      if (disposed || socketRef.current !== socket) return;
      try {
        const payload: unknown = JSON.parse(String(event.data));
        if (isTelemetryEvent(payload) && payload.regionId.trim() === normalizedRegion) {
          const accepted = telemetryActions.addEventForRegion(normalizedRegion, payload);
          if (accepted) {
            setLastMessageAt(new Date().toISOString());
          }
        }
      } catch {
        // Malformed events are discarded; never execute or trust message content.
      }
    };

    socket.onerror = () => {
      if (disposed || socketRef.current !== socket) return;
      setConnected(false);
      telemetryActions.setConnected(false);
    };

    socket.onclose = () => {
      if (disposed) return;
      if (socketRef.current === socket) {
        socketRef.current = null;
      }
      setConnected(false);
      telemetryActions.setConnected(false);
    };

    return () => {
      disposed = true;
      if (socketRef.current === socket) {
        socketRef.current = null;
      }
      setConnected(false);
      telemetryActions.setConnected(false);
      socket.close(1000, "Region changed or component unmounted");
    };
  }, [regionId]);

  return { connected, lastMessageAt };
}