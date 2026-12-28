import { EARTH_RADIUS_KM } from "./coords";

export interface GeoFeature {
  type: "Feature";
  name: string;
  geometry: {
    type: "Polygon" | "MultiPolygon";
    coordinates: number[][][] | number[][][][];
  };
}

export interface WorldGeoJSON {
  type: "FeatureCollection";
  features: GeoFeature[];
}

interface IndexedCountry {
  name: string;
  rings: number[][][];
  minLon: number;
  maxLon: number;
  minLat: number;
  maxLat: number;
}

let cachedGeoPromise: Promise<WorldGeoJSON> | null = null;
let cachedIndex: IndexedCountry[] | null = null;

/** Fetches and caches the static 110m world country boundaries once per session. */
export function loadWorldGeo(): Promise<WorldGeoJSON> {
  if (!cachedGeoPromise) {
    cachedGeoPromise = fetch("/world-countries.json").then((res) => {
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      return res.json() as Promise<WorldGeoJSON>;
    });
  }
  return cachedGeoPromise;
}

function extractRings(feature: GeoFeature): number[][][] {
  if (feature.geometry.type === "Polygon") {
    return feature.geometry.coordinates as number[][][];
  }
  const multi = feature.geometry.coordinates as number[][][][];
  const rings: number[][][] = [];
  for (const poly of multi) {
    for (const ring of poly) {
      rings.push(ring);
    }
  }
  return rings;
}

function buildIndex(geo: WorldGeoJSON): IndexedCountry[] {
  if (cachedIndex) return cachedIndex;
  cachedIndex = geo.features.map((f) => {
    const rings = extractRings(f);
    let minLon = 180;
    let maxLon = -180;
    let minLat = 90;
    let maxLat = -90;
    for (const ring of rings) {
      for (const [lon, lat] of ring) {
        if (lon < minLon) minLon = lon;
        if (lon > maxLon) maxLon = lon;
        if (lat < minLat) minLat = lat;
        if (lat > maxLat) maxLat = lat;
      }
    }
    return { name: f.name, rings, minLon, maxLon, minLat, maxLat };
  });
  return cachedIndex;
}

/**
 * Converts geographic (lat, lon) into Three.js ECEF coordinates matching ECI-GMST Earth rotation.
 */
export function latLonToSphere(latDeg: number, lonDeg: number, radius: number): [number, number, number] {
  const lat = (latDeg * Math.PI) / 180;
  const lon = (lonDeg * Math.PI) / 180;
  const cosLat = Math.cos(lat);
  return [
    radius * cosLat * Math.cos(lon),
    radius * Math.sin(lat),
    -radius * cosLat * Math.sin(lon),
  ];
}

/** Builds a Float32Array of line segments for THREE.LineSegments covering all country/continent outlines. */
export function buildContinentLinePositions(geo: WorldGeoJSON, radius = 1.004): Float32Array {
  const coords: number[] = [];
  for (const feature of geo.features) {
    const rings = extractRings(feature);
    for (const ring of rings) {
      for (let i = 0; i < ring.length - 1; i++) {
        const [lon1, lat1] = ring[i];
        const [lon2, lat2] = ring[i + 1];
        const [x1, y1, z1] = latLonToSphere(lat1, lon1, radius);
        const [x2, y2, z2] = latLonToSphere(lat2, lon2, radius);
        coords.push(x1, y1, z1, x2, y2, z2);
      }
    }
  }
  return new Float32Array(coords);
}

function pointInRing(lon: number, lat: number, ring: number[][]): boolean {
  let inside = false;
  for (let i = 0, j = ring.length - 1; i < ring.length; j = i++) {
    const xi = ring[i][0];
    const yi = ring[i][1];
    const xj = ring[j][0];
    const yj = ring[j][1];
    const intersect =
      yi > lat !== yj > lat && lon < ((xj - xi) * (lat - yi)) / (yj - yi + 1e-12) + xi;
    if (intersect) inside = !inside;
  }
  return inside;
}

function haversineKm(lat1: number, lon1: number, lat2: number, lon2: number): number {
  const toRad = Math.PI / 180;
  const dLat = (lat2 - lat1) * toRad;
  const dLon = (lon2 - lon1) * toRad;
  const a =
    Math.sin(dLat / 2) ** 2 +
    Math.cos(lat1 * toRad) * Math.cos(lat2 * toRad) * Math.sin(dLon / 2) ** 2;
  return 2 * EARTH_RADIUS_KM * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
}

function oceanName(lat: number, lon: number): "ARCTIC" | "SOUTHERN" | "INDIAN" | "ATLANTIC" | "PACIFIC" {
  if (lat >= 66.5) return "ARCTIC";
  if (lat <= -60) return "SOUTHERN";
  if (lon >= 20 && lon <= 146 && lat < 30) return "INDIAN";
  if (lon >= -70 && lon <= 20) return "ATLANTIC";
  return "PACIFIC";
}

export interface GroundLocation {
  country: string | null;
  ocean: "ARCTIC" | "SOUTHERN" | "INDIAN" | "ATLANTIC" | "PACIFIC" | null;
  nearestCountry: string | null;
  nearestDistanceKm: number | null;
}

/**
 * Resolves a sub-satellite (lat, lon) offline against 110m country polygons,
 * returning the overflown country or the ocean + nearest country.
 */
export function resolveGeoLocation(
  lat: number,
  lon: number,
  geo: WorldGeoJSON | null
): GroundLocation {
  if (!geo) {
    return {
      country: null,
      ocean: oceanName(lat, lon),
      nearestCountry: null,
      nearestDistanceKm: null,
    };
  }

  const index = buildIndex(geo);

  for (const country of index) {
    if (
      lon < country.minLon ||
      lon > country.maxLon ||
      lat < country.minLat ||
      lat > country.maxLat
    ) {
      continue;
    }
    for (const ring of country.rings) {
      if (pointInRing(lon, lat, ring)) {
        return {
          country: country.name.toUpperCase(),
          ocean: null,
          nearestCountry: null,
          nearestDistanceKm: 0,
        };
      }
    }
  }

  let bestCountry: string | null = null;
  let bestDist = Infinity;
  for (const country of index) {
    for (const ring of country.rings) {
      for (let i = 0; i < ring.length; i++) {
        const d = haversineKm(lat, lon, ring[i][1], ring[i][0]);
        if (d < bestDist) {
          bestDist = d;
          bestCountry = country.name.toUpperCase();
        }
      }
    }
  }

  return {
    country: null,
    ocean: oceanName(lat, lon),
    nearestCountry: bestCountry,
    nearestDistanceKm: Number.isFinite(bestDist) ? Math.round(bestDist) : null,
  };
}
