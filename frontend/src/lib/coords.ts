import type { ObjectTypeCode, SatelliteCatalogItem } from "./types";

export const EARTH_RADIUS_KM = 6371;

export const TYPE_LABELS: Record<ObjectTypeCode, SatelliteCatalogItem["object_type"]> = {
  0: "PAYLOAD",
  1: "DEBRIS",
  2: "ROCKET_BODY",
  3: "UNKNOWN",
};

export const TYPE_COLORS: Record<ObjectTypeCode, string> = {
  0: "#00FF66", // Nominal / active payload phosphor green
  1: "#FFB000", // Debris caution amber
  2: "#FF4DFF", // Rocket body tactical magenta/fuchsia
  3: "#475569", // Unknown muted slate
};

/**
 * Converts ECI coordinates (km, +Z = North Pole) into Three.js scene units
 * where Earth radius = 1.0 and +Y = North Pole.
 */
export function eciToScene(xKm: number, yKm: number, zKm: number): [number, number, number] {
  return [xKm / EARTH_RADIUS_KM, zKm / EARTH_RADIUS_KM, -yKm / EARTH_RADIUS_KM];
}

/** Computes approximate spherical altitude above Earth's mean radius in km. */
export function altitudeKm(xKm: number, yKm: number, zKm: number): number {
  return Math.max(0, Math.sqrt(xKm * xKm + yKm * yKm + zKm * zKm) - EARTH_RADIUS_KM);
}

/** Classifies orbit altitude into LEO, MEO, or GEO regimes. */
export function orbitRegime(altKm: number): "LEO" | "MEO" | "GEO" {
  if (altKm < 2000) return "LEO";
  if (altKm < 35000) return "MEO";
  return "GEO";
}

/**
 * Computes Greenwich Mean Sidereal Time (radians) for an ISO UTC timestamp
 * so the 3D globe orientation matches ECI coordinates.
 */
export function gmstRadians(isoTs: string): number {
  const ms = Date.parse(isoTs);
  if (Number.isNaN(ms)) return 0;

  const jd = ms / 86400000 + 2440587.5;
  const d = jd - 2451545.0;
  const gmstDeg = (280.46061837 + 360.98564736629 * d) % 360;
  const normalized = gmstDeg < 0 ? gmstDeg + 360 : gmstDeg;
  return (normalized * Math.PI) / 180;
}

/**
 * Converts ECI coordinates (km) at timestamp isoTs to geographic latitude/longitude (degrees).
 */
export function eciToLatLon(
  xKm: number,
  yKm: number,
  zKm: number,
  isoTs: string
): { lat: number; lon: number } {
  const rXY = Math.hypot(xKm, yKm);
  const lat = (Math.atan2(zKm, rXY) * 180) / Math.PI;
  const raRad = Math.atan2(yKm, xKm);
  const lonRad = raRad - gmstRadians(isoTs);
  const lonDeg = (((lonRad * 180) / Math.PI) % 360 + 540) % 360 - 180;
  return { lat, lon: lonDeg };
}
