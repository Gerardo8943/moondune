"use client";

import { altitudeKm, eciToLatLon, orbitRegime, TYPE_LABELS } from "@/lib/coords";
import { resolveGeoLocation, type WorldGeoJSON } from "@/lib/geo";
import { HUD_COPY, type Lang } from "@/lib/i18n";
import type { ObjectTypeCode, SatelliteCatalogItem, SatelliteTuple } from "@/lib/types";
import { HudPanel } from "./HudPanel";

interface SatelliteDrawerProps {
  lang: Lang;
  selectedNoradId: number | null;
  catalog: Record<number, SatelliteCatalogItem>;
  worldGeo: WorldGeoJSON | null;
  lastTickTs: string | null;
  liveTuple: SatelliteTuple | null;
  onClear: () => void;
}

function formatCoord(val: number, posHem: string, negHem: string): string {
  const hem = val >= 0 ? posHem : negHem;
  return `${Math.abs(val).toFixed(2)}° ${hem}`;
}

export function SatelliteDrawer({
  lang,
  selectedNoradId,
  catalog,
  worldGeo,
  lastTickTs,
  liveTuple,
  onClear,
}: SatelliteDrawerProps) {
  const t = HUD_COPY[lang];

  if (!selectedNoradId) {
    return (
      <HudPanel title={t.telemetryTitle}>
        <div className="p-3">
          <p className="font-mono text-[11px] leading-relaxed text-[#475569]">
            {t.telemetryHint}
          </p>
        </div>
      </HudPanel>
    );
  }

  const info = catalog[selectedNoradId];
  const alt = liveTuple ? altitudeKm(liveTuple[1], liveTuple[2], liveTuple[3]) : null;
  const typeKey =
    info?.object_type ??
    (liveTuple ? TYPE_LABELS[(liveTuple[4] as ObjectTypeCode) ?? 3] : "UNKNOWN");
  const typeLabel = t.objectTypes[typeKey];
  const isCaution = typeKey === "DEBRIS" || typeKey === "ROCKET_BODY";
  const classTextColor =
    typeKey === "ROCKET_BODY"
      ? "text-[#FF4DFF]"
      : typeKey === "DEBRIS"
        ? "text-[#FFB000]"
        : typeKey === "PAYLOAD"
          ? "text-[#00FF66]"
          : "text-[#475569]";

  const geoPos =
    liveTuple && lastTickTs
      ? eciToLatLon(liveTuple[1], liveTuple[2], liveTuple[3], lastTickTs)
      : null;
  const ground = geoPos ? resolveGeoLocation(geoPos.lat, geoPos.lon, worldGeo) : null;

  return (
    <HudPanel
      title={t.telemetryLockedTitle}
      accent={isCaution ? "caution" : "nominal"}
      rightSlot={
        <button
          type="button"
          onClick={onClear}
          className="rounded-none border border-[#1A2332] bg-[#05070A] px-2 py-0.5 font-hud text-[10px] font-semibold uppercase tracking-[0.16em] text-[#E2E8F0] hover:border-[#475569]"
        >
          {t.clear}
        </button>
      }
    >
      <div className="space-y-2.5 p-3">
        <div>
          <div className="font-mono text-[11px] tabular-nums text-[#00FF66]">
            NORAD #{selectedNoradId}
          </div>
          <h3 className="font-display text-base font-semibold text-[#E2E8F0]">
            {info?.name ?? `OBJECT ${selectedNoradId}`}
          </h3>
        </div>

        <dl className="grid grid-cols-2 gap-2 font-mono text-xs tabular-nums">
          <div className="border border-[#1A2332] bg-[#05070A]/80 p-2">
            <dt className="font-hud text-[10px] uppercase tracking-[0.18em] text-[#475569]">
              {t.classLabel}
            </dt>
            <dd className={`mt-0.5 ${classTextColor}`}>
              {typeLabel}
            </dd>
          </div>
          <div className="border border-[#1A2332] bg-[#05070A]/80 p-2">
            <dt className="font-hud text-[10px] uppercase tracking-[0.18em] text-[#475569]">
              {t.altLabel}
            </dt>
            <dd className="mt-0.5 text-[#E2E8F0]">
              {alt !== null ? `${alt.toFixed(1)} km · ${orbitRegime(alt)}` : "--"}
            </dd>
          </div>
        </dl>

        {geoPos && ground && (
          <div className="border border-[#1A2332] bg-[#05070A]/80 p-2 font-mono text-[11px] tabular-nums">
            <div className="mb-1 flex items-center justify-between font-hud text-[10px] uppercase tracking-[0.18em] text-[#475569]">
              <span>{t.groundTrackLabel}</span>
              <span className="font-mono text-[#E2E8F0]">
                {formatCoord(geoPos.lat, "N", "S")} · {formatCoord(geoPos.lon, "E", "W")}
              </span>
            </div>
            <div className="text-[#00FF66]">
              {ground.country ? (
                <span>
                  {t.overLabel}: {ground.country}
                </span>
              ) : (
                <span>
                  {t.overLabel}: {ground.ocean ? t.oceans[ground.ocean] : "--"}
                  {ground.nearestCountry && ground.nearestDistanceKm !== null
                    ? ` · ${t.nearLabel} ${ground.nearestCountry} (${ground.nearestDistanceKm} KM)`
                    : ""}
                </span>
              )}
            </div>
          </div>
        )}

        {liveTuple && (
          <div className="border border-[#1A2332] bg-[#05070A]/80 p-2 font-mono text-[11px] tabular-nums">
            <div className="mb-1 font-hud text-[10px] uppercase tracking-[0.18em] text-[#475569]">
              {t.eciLabel}
            </div>
            <div className="grid grid-cols-3 gap-1 text-[#E2E8F0]">
              <span>X {liveTuple[1].toFixed(1)}</span>
              <span>Y {liveTuple[2].toFixed(1)}</span>
              <span>Z {liveTuple[3].toFixed(1)}</span>
            </div>
          </div>
        )}
      </div>
    </HudPanel>
  );
}
