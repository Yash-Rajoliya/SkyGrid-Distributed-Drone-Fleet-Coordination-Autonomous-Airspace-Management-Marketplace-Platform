
const env = (import.meta as ImportMeta & {
  env: Record<string, string | undefined>
}).env;

const API_BASE = (env.VITE_API_BASE_URL || "/api/v1").replace(/\/$/, "");

export class MissionApiError extends Error {
  constructor(
    message: string,
    public readonly status: number,
    public readonly requestId?: string
  ) {
    super(message);
    this.name = "MissionApiError";
  }
}

export async function missionRequest<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  if (!path.startsWith("/") || path.startsWith("//")) {
    throw new Error("API path must be a same-origin absolute path.");
  }

  const response = await fetch(`${API_BASE}${path}`, {
    ...options,
    credentials: "include",
    headers: {
      Accept: "application/json",
      ...(options.body ? { "Content-Type": "application/json" } : {}),
      ...options.headers
    }
  });

  if (!response.ok) {
    const detail = await response.text().catch(() => "");
    throw new MissionApiError(
      detail.slice(0, 500) || `API request failed (${response.status})`,
      response.status,
      response.headers.get("x-request-id") ?? undefined
    );
  }

  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}
