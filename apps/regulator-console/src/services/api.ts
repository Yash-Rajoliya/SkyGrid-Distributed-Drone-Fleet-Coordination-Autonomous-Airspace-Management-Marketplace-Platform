const API_BASE = (import.meta.env.VITE_REGULATOR_API_URL ?? "/api/regulator")
  .replace(/\/$/, "");

export interface ApiErrorBody {
  code?: string;
  message?: string;
  requestId?: string;
}

export interface AirspaceSummary {
  regionId: string;
  activeReservations: number;
  restrictedZones: number;
  activeFlights: number;
  conflictAlerts: number;
  updatedAt: string;
}

export interface ComplianceRecord {
  id: string;
  category: string;
  subjectId: string;
  status: "compliant" | "review" | "non_compliant" | "unknown";
  regionId: string;
  observedAt: string;
  summary: string;
}

export interface FlightAuditRecord {
  id: string;
  missionId: string;
  droneId: string;
  regionId: string;
  startedAt: string;
  endedAt?: string;
  outcome: string;
  auditReference: string;
}

export interface SafetyIncident {
  id: string;
  severity: "low" | "medium" | "high" | "critical";
  status: "open" | "investigating" | "mitigated" | "closed";
  regionId: string;
  category: string;
  occurredAt: string;
  summary: string;
}

export interface RegulatoryReport {
  id: string;
  title: string;
  periodStart: string;
  periodEnd: string;
  status: "available" | "generating" | "failed";
  createdAt: string;
  downloadUrl?: string;
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    ...init,
    credentials: "include",
    headers: {
      Accept: "application/json",
      ...(init.body ? { "Content-Type": "application/json" } : {}),
      ...init.headers
    }
  });

  if (!response.ok) {
    let body: ApiErrorBody = {};
    try {
      body = (await response.json()) as ApiErrorBody;
    } catch {
      // The response may not contain JSON.
    }
    throw new Error(
      `${body.message ?? response.statusText} (HTTP ${response.status})`
    );
  }

  if (response.status === 204) return undefined as T;
  return (await response.json()) as T;
}

export const regulatorApi = {
  airspace: (regionId?: string) =>
    request<AirspaceSummary[]>(
      `/airspace${regionId ? `?regionId=${encodeURIComponent(regionId)}` : ""}`
    ),
  compliance: () => request<ComplianceRecord[]>("/compliance"),
  flightAudits: () => request<FlightAuditRecord[]>("/flight-audits"),
  incidents: () => request<SafetyIncident[]>("/safety-incidents"),
  reports: () => request<RegulatoryReport[]>("/reports"),
  createReport: (periodStart: string, periodEnd: string) =>
    request<RegulatoryReport>("/reports", {
      method: "POST",
      body: JSON.stringify({ periodStart, periodEnd })
    })
};