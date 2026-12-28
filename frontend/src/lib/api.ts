import type { AlertStatus, AuditLogEntry, ConjunctionAlert, SatelliteCatalogItem } from "./types";

export const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_URL?.replace(/\/$/, "") || "http://localhost:8080";

async function requestJSON<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE_URL}${path}`, {
    ...init,
    cache: "no-store",
  });

  if (!res.ok) {
    let msg = `HTTP ${res.status}`;
    try {
      const data = (await res.json()) as { error?: string };
      if (data.error) msg = data.error;
    } catch {
      // Ignore non-JSON error responses.
    }
    throw new Error(msg);
  }

  return (await res.json()) as T;
}

export async function fetchSatellites(limit = 500, offset = 0) {
  return requestJSON<{ items: SatelliteCatalogItem[]; count: number }>(
    `/api/v1/satellites?limit=${limit}&offset=${offset}`
  );
}

export async function fetchSatelliteOrbit(noradId: number) {
  return requestJSON<{
    norad_id: number;
    period_min: number;
    points: [number, number, number][];
  }>(`/api/v1/satellites/${noradId}/orbit`);
}

export async function fetchAlerts(status: AlertStatus | "" = "") {
  const query = status ? `?status=${status}` : "";
  return requestJSON<{ items: ConjunctionAlert[]; count: number }>(
    `/api/v1/alerts${query}`
  );
}

export async function transitionAlert(
  id: number,
  status: "acked" | "resolved",
  actor = "operator",
  note = ""
) {
  return requestJSON<{ id: number; status: AlertStatus }>(`/api/v1/alerts/${id}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ status, actor, note }),
  });
}

export async function fetchAlertAudit(id: number) {
  return requestJSON<{ items: AuditLogEntry[]; count: number }>(
    `/api/v1/alerts/${id}/audit`
  );
}

export async function triggerDemoConjunction(demoToken: string) {
  return requestJSON<{
    sat_a_norad_id: number;
    sat_b_norad_id: number;
    distance_km: number;
    expires_at: string;
  }>("/api/v1/demo/conjunction", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      "X-Demo-Token": demoToken,
    },
    body: JSON.stringify({ distance_km: 3.5, duration_sec: 45 }),
  });
}
