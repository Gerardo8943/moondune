/** Compact SSE satellite tuple: [norad_id, x_km, y_km, z_km, type_code] */
export type SatelliteTuple = [number, number, number, number, number];

export type ObjectTypeCode = 0 | 1 | 2 | 3;

export interface ActivePair {
  alert_id: number;
  sat_a: number;
  sat_b: number;
  distance_km: number;
  rel_velocity_kms: number;
  is_demo: boolean;
}

export interface TickPayload {
  ts: string;
  count: number;
  satellites: SatelliteTuple[];
  active_pairs: ActivePair[];
}

export interface SatelliteCatalogItem {
  norad_id: number;
  name: string;
  object_type: "PAYLOAD" | "DEBRIS" | "ROCKET_BODY" | "UNKNOWN";
  tle_line1: string;
  tle_line2: string;
  epoch_utc: string;
  updated_at: string;
}

export type AlertStatus = "open" | "acked" | "resolved";

export interface ConjunctionAlert {
  id: number;
  sat_a_norad_id: number;
  sat_a_name: string;
  sat_b_norad_id: number;
  sat_b_name: string;
  status: AlertStatus;
  min_distance_km: number;
  threshold_km: number;
  rel_velocity_kms: number;
  is_demo: boolean;
  first_seen_at: string;
  last_seen_at: string;
  acked_at?: string;
  resolved_at?: string;
}

export type StreamConnectionStatus = "connecting" | "connected" | "error";

export interface AuditLogEntry {
  id: number;
  alert_id: number;
  action: string;
  actor: string;
  note: string;
  created_at: string;
}
