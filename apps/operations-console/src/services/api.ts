const API_BASE = (import.meta.env.VITE_OPERATIONS_API_URL ?? "/api/operations")
  .replace(/\/$/, "");

export type HealthStatus = "healthy" | "degraded" | "unhealthy" | "unknown";

export interface RegionalHealthRecord {
  regionId: string;
  status: HealthStatus;
  activeMissions: number;
  activeDrones: number;
  apiLatencyP95Ms: number;
  observedAt: string;
  summary?: string;
}

export interface ServiceHealthRecord {
  serviceName: string;
  regionId: string;
  status: HealthStatus;
  version: string;
  uptimeSeconds: number;
  observedAt: string;
  detail?: string;
}

export interface KafkaHealthRecord {
  clusterId: string;
  regionId: string;
  status: HealthStatus;
  brokerCount: number;
  consumerLag: number;
  underReplicatedPartitions: number;
  observedAt: string;
}

export interface DatabaseHealthRecord {
  clusterId: string;
  regionId: string;
  status: HealthStatus;
  connectionUtilizationPercent: number;
  replicationLagMs: number;
  observedAt: string;
}

export interface ShardHealthRecord {
  shardId: string;
  regionId: string;
  status: HealthStatus;
  activeLeases: number;
  leaseConflicts: number;
  queueDepth: number;
  observedAt: string;
}

export interface MissionWorkerRecord {
  workerId: string;
  regionId: string;
  status: HealthStatus;
  activeJobs: number;
  capacity: number;
  lastHeartbeatAt: string;
}

export interface IncidentRecord {
  id: string;
  severity: "low" | "medium" | "high" | "critical";
  status: "open" | "investigating" | "mitigated" | "closed";
  regionId: string;
  title: string;
  startedAt: string;
  updatedAt: string;
  owner?: string;
  summary: string;
}

export interface RunbookRecord {
  id: string;
  title: string;
  category: string;
  url: string;
  reviewedAt: string;
}

async function request<T>(path: string): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    credentials: "include",
    headers: { Accept: "application/json" }
  });

  if (!response.ok) {
    let message = response.statusText;
    try {
      const body = (await response.json()) as { message?: string };
      message = body.message ?? message;
    } catch {
      // Ignore non-JSON error bodies.
    }
    throw new Error(`${message} (HTTP ${response.status})`);
  }
  return (await response.json()) as T;
}

export const operationsApi = {
  regions: () => request<RegionalHealthRecord[]>("/regions/health"),
  services: () => request<ServiceHealthRecord[]>("/services/health"),
  kafka: () => request<KafkaHealthRecord[]>("/infrastructure/kafka"),
  databases: () => request<DatabaseHealthRecord[]>("/infrastructure/databases"),
  shards: () => request<ShardHealthRecord[]>("/shards/health"),
  workers: () => request<MissionWorkerRecord[]>("/mission-workers"),
  incidents: () => request<IncidentRecord[]>("/incidents"),
  runbooks: () => request<RunbookRecord[]>("/runbooks")
};