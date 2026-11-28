

const env = (import.meta as ImportMeta & {
  env: Record<string, string | undefined>
}).env;

const API_BASE = (env.VITE_API_BASE_URL || "/api/v1").replace(/\/$/, "");


export class ApiError extends Error {
  constructor(
    message: string,
    public readonly status: number,
    public readonly requestId?: string
  ) {
    super(message);
    this.name = "ApiError";
  }
}

export interface RequestOptions {
  signal?: AbortSignal;
  headers?: Record<string, string>;
}

export async function request<T>(
  path: string,
  options: RequestInit & RequestOptions = {}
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
    const body = await response.text().catch(() => "");
    throw new ApiError(
      body.slice(0, 500) || `Request failed (${response.status})`,
      response.status,
      response.headers.get("x-request-id") ?? undefined
    );
  }

  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}

export function encodeQuery(values: Record<string, string | number | undefined>): string {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(values)) {
    if (value !== undefined && String(value).length > 0) {
      params.set(key, String(value));
    }
  }
  const query = params.toString();
  return query ? `?${query}` : "";
}
