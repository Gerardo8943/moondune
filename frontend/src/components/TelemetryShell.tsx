"use client";

import { useEffect, useState } from "react";
import { useOrbitalStream } from "@/hooks/useOrbitalStream";
import { fetchSatellites } from "@/lib/api";
import { HUD_COPY, type Lang } from "@/lib/i18n";
import type { ObjectTypeCode, SatelliteCatalogItem } from "@/lib/types";
import { AlertsPanel } from "./AlertsPanel";
import { DemoButton } from "./DemoButton";
import { HudPanel } from "./HudPanel";
import { OrbitViewer } from "./OrbitViewer";
import { SatelliteDrawer } from "./SatelliteDrawer";
import { StatusBar } from "./StatusBar";

export function TelemetryShell() {
  const [lang, setLang] = useState<Lang>("en");
  const [catalog, setCatalog] = useState<Record<number, SatelliteCatalogItem>>({});
  const [refreshSignal, setRefreshSignal] = useState(0);
  const [visibleTypes, setVisibleTypes] = useState<Record<ObjectTypeCode, boolean>>({
    0: true,
    1: true,
    2: true,
    3: true,
  });

  const t = HUD_COPY[lang];

  const filterItems: Array<{ code: ObjectTypeCode; label: string; dotClass: string }> = [
    { code: 0, label: t.payloadLabel, dotClass: "bg-[#00FF66]" },
    { code: 1, label: t.debrisLabel, dotClass: "bg-[#FFB000]" },
    { code: 2, label: t.rocketLabel, dotClass: "bg-[#FFB000]" },
  ];

  const {
    status,
    lastTickTs,
    objectCount,
    activePairs,
    selectedNoradId,
    selectedTuple,
    selectSatellite,
    latestTickRef,
  } = useOrbitalStream();

  useEffect(() => {
    let active = true;
    fetchSatellites(500, 0)
      .then((res) => {
        if (!active) return;
        const map: Record<number, SatelliteCatalogItem> = {};
        for (const sat of res.items) {
          map[sat.norad_id] = sat;
        }
        setCatalog(map);
      })
      .catch(() => {
        // Catalog names are optional enrichment; live stream still renders by NORAD ID.
      });
    return () => {
      active = false;
    };
  }, []);

  const toggleType = (code: ObjectTypeCode) => {
    setVisibleTypes((prev) => ({ ...prev, [code]: !prev[code] }));
  };

  return (
    <div className="relative h-screen w-screen overflow-hidden bg-[#05070A] text-[#E2E8F0]">
      {/* Full-viewport 3D orbital radar layer */}
      <main className="absolute inset-0 h-full w-full">
        <OrbitViewer
          latestTickRef={latestTickRef}
          selectedNoradId={selectedNoradId}
          visibleTypes={visibleTypes}
          onSelectSatellite={selectSatellite}
        />
      </main>

      {/* Top HUD bar */}
      <div className="pointer-events-none absolute top-3 right-3 left-3 z-10">
        <StatusBar
          lang={lang}
          onToggleLang={() => setLang((prev) => (prev === "en" ? "es" : "en"))}
          status={status}
          objectCount={objectCount}
          activeCount={activePairs.length}
          lastTickTs={lastTickTs}
        />
      </div>

      {/* Left floating HUD column: Radar Filters + Protected Demo Injection */}
      <aside
        aria-label={t.filtersTitle}
        className="pointer-events-none absolute bottom-3 left-3 z-10 hidden w-64 flex-col gap-3 md:flex"
      >
        <HudPanel title={t.filtersTitle}>
          <div className="space-y-1.5 p-3">
            {filterItems.map((item) => {
              const enabled = visibleTypes[item.code];
              return (
                <button
                  key={item.code}
                  type="button"
                  aria-pressed={enabled}
                  onClick={() => toggleType(item.code)}
                  className={`flex w-full items-center justify-between border px-2.5 py-1.5 text-left transition-colors ${
                    enabled
                      ? "border-[#1A2332] bg-[#05070A]/80 text-[#E2E8F0]"
                      : "border-[#1A2332]/60 bg-[#05070A]/40 text-[#475569]"
                  }`}
                >
                  <span className="flex items-center gap-2 font-hud text-[11px] font-semibold uppercase tracking-[0.16em]">
                    <span
                      aria-hidden="true"
                      className={`h-2 w-2 ${enabled ? item.dotClass : "bg-[#475569]/40"}`}
                    />
                    {item.label}
                  </span>
                  <span className="font-mono text-[10px] tabular-nums text-[#475569]">
                    {enabled ? t.on : t.off}
                  </span>
                </button>
              );
            })}

            <div className="mt-2 flex items-center justify-between border-t border-[#1A2332] pt-2 font-hud text-[10px] uppercase tracking-[0.16em] text-[#FF2A2A]">
              <span className="flex items-center gap-2">
                <span aria-hidden="true" className="h-2 w-2 bg-[#FF2A2A]" />
                {t.conjVectorLabel}
              </span>
              <span className="font-mono tabular-nums">{t.lock}</span>
            </div>
          </div>
        </HudPanel>

        <DemoButton lang={lang} onInjected={() => setRefreshSignal((n) => n + 1)} />
      </aside>

      {/* Right floating HUD column: Target Telemetry + Persisted & Live Alerts */}
      <aside
        aria-label={t.alertsTitle}
        className="pointer-events-none absolute top-20 right-3 bottom-3 z-10 flex w-80 max-w-[calc(100vw-1.5rem)] flex-col gap-3"
      >
        <SatelliteDrawer
          lang={lang}
          selectedNoradId={selectedNoradId}
          catalog={catalog}
          liveTuple={selectedTuple}
          onClear={() => selectSatellite(null)}
        />

        <AlertsPanel
          lang={lang}
          activePairs={activePairs}
          refreshSignal={refreshSignal}
          onSelectSatellite={selectSatellite}
        />
      </aside>
    </div>
  );
}
