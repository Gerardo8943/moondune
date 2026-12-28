"use client";

import { useCallback, useEffect, useState } from "react";
import { fetchAlertAudit, fetchAlerts, transitionAlert } from "@/lib/api";
import { HUD_COPY, type Lang } from "@/lib/i18n";
import type { ActivePair, AlertStatus, AuditLogEntry, ConjunctionAlert } from "@/lib/types";
import { HudPanel } from "./HudPanel";

interface AlertsPanelProps {
  lang: Lang;
  activePairs: ActivePair[];
  refreshSignal: number;
  onSelectAlertPair: (satA: number, satB: number) => void;
}

type StatusFilter = "" | AlertStatus;

export function AlertsPanel({
  lang,
  activePairs,
  refreshSignal,
  onSelectAlertPair,
}: AlertsPanelProps) {
  const t = HUD_COPY[lang];
  const [statusFilter, setStatusFilter] = useState<StatusFilter>("");
  const [alerts, setAlerts] = useState<ConjunctionAlert[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [busyId, setBusyId] = useState<number | null>(null);
  const [expandedAuditId, setExpandedAuditId] = useState<number | null>(null);
  const [auditLogs, setAuditLogs] = useState<Record<number, AuditLogEntry[]>>({});

  const liveKey = activePairs.map((p) => `${p.alert_id}:${p.sat_a}-${p.sat_b}`).join(",");

  const filterTabs: Array<{ value: StatusFilter; label: string }> = [
    { value: "", label: t.filterAll },
    { value: "open", label: t.filterOpen },
    { value: "acked", label: t.filterAcked },
    { value: "resolved", label: t.filterResolved },
  ];

  const reloadAlerts = useCallback(async (filter: StatusFilter) => {
    try {
      const res = await fetchAlerts(filter);
      setAlerts(res.items ?? []);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "FAILED TO LOAD ALERTS");
    }
  }, []);

  useEffect(() => {
    let active = true;
    fetchAlerts(statusFilter)
      .then((res) => {
        if (!active) return;
        setAlerts(res.items ?? []);
        setError(null);
      })
      .catch((err) => {
        if (!active) return;
        setError(err instanceof Error ? err.message : "FAILED TO LOAD ALERTS");
      });
    return () => {
      active = false;
    };
  }, [statusFilter, liveKey, refreshSignal]);

  const handleTransition = async (id: number, nextStatus: "acked" | "resolved") => {
    setBusyId(id);
    try {
      await transitionAlert(id, nextStatus, "operator", `HUD ${nextStatus}`);
      await reloadAlerts(statusFilter);
      if (expandedAuditId === id) {
        const audit = await fetchAlertAudit(id);
        setAuditLogs((prev) => ({ ...prev, [id]: audit.items ?? [] }));
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "TRANSITION FAILED");
    } finally {
      setBusyId(null);
    }
  };

  const toggleAudit = async (id: number) => {
    if (expandedAuditId === id) {
      setExpandedAuditId(null);
      return;
    }
    setExpandedAuditId(id);
    try {
      const audit = await fetchAlertAudit(id);
      setAuditLogs((prev) => ({ ...prev, [id]: audit.items ?? [] }));
    } catch {
      // Keep UI responsive if audit fetch fails transiently.
    }
  };

  const hasOpenOrLive =
    activePairs.length > 0 || alerts.some((a) => a.status === "open");

  return (
    <HudPanel
      title={t.alertsTitle}
      accent={hasOpenOrLive ? "critical" : "neutral"}
      rightSlot={
        <span
          className={`font-mono text-[11px] font-semibold tabular-nums ${
            hasOpenOrLive ? "text-[#FF2A2A]" : "text-[#475569]"
          }`}
        >
          {activePairs.length > 0 ? `${t.livePrefix}:${activePairs.length}` : t.nominal}
        </span>
      }
      className="flex min-h-0 flex-1 flex-col"
    >
      <div className="flex border-b border-[#1A2332] bg-[#05070A]/60">
        {filterTabs.map((tab) => {
          const active = statusFilter === tab.value;
          return (
            <button
              key={tab.value || "all"}
              type="button"
              aria-pressed={active}
              onClick={() => setStatusFilter(tab.value)}
              className={`flex-1 border-r border-[#1A2332] py-1.5 font-hud text-[10px] font-semibold uppercase tracking-[0.14em] last:border-r-0 ${
                active
                  ? "bg-[#1A2332]/70 text-[#E2E8F0]"
                  : "text-[#475569] hover:text-[#E2E8F0]"
              }`}
            >
              {tab.label}
            </button>
          );
        })}
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto p-3">
        {error && (
          <p role="alert" className="mb-2 border border-[#FF2A2A]/60 bg-[#FF2A2A]/10 p-2 font-mono text-[10px] text-[#FF2A2A]">
            {error.toUpperCase()}
          </p>
        )}

        {alerts.length === 0 ? (
          <p className="font-mono text-[11px] leading-relaxed text-[#475569]">
            {t.noAlerts}
          </p>
        ) : (
          <ul className="space-y-2 font-mono text-xs tabular-nums">
            {alerts.map((alert) => {
              const statusColor =
                alert.status === "open"
                  ? "border-[#FF2A2A]/70 text-[#FF2A2A]"
                  : alert.status === "acked"
                    ? "border-[#FFB000]/70 text-[#FFB000]"
                    : "border-[#00FF66]/50 text-[#00FF66]";

              const logs = auditLogs[alert.id];
              const isExpanded = expandedAuditId === alert.id;
              const isLiveNow = activePairs.some(
                (p) => p.sat_a === alert.sat_a_norad_id && p.sat_b === alert.sat_b_norad_id
              );

              return (
                <li
                  key={alert.id}
                  className={`border p-2.5 ${
                    isLiveNow
                      ? "border-[#FF2A2A] bg-[#FF2A2A]/15"
                      : alert.status === "open"
                        ? "border-[#FF2A2A]/60 bg-[#FF2A2A]/10"
                        : "border-[#1A2332] bg-[#05070A]/75"
                  }`}
                >
                  <div className="flex items-start justify-between gap-2">
                    <button
                      type="button"
                      onClick={() => onSelectAlertPair(alert.sat_a_norad_id, alert.sat_b_norad_id)}
                      className="font-display truncate text-left text-xs font-semibold text-[#E2E8F0] hover:text-[#00FF66]"
                    >
                      {alert.sat_a_name} ↔ {alert.sat_b_name}
                    </button>
                    <div className="flex shrink-0 items-center gap-1">
                      <span
                        className={`border px-1 py-0.5 font-hud text-[9px] font-semibold tracking-[0.12em] ${
                          isLiveNow
                            ? "border-[#FF2A2A] bg-[#FF2A2A]/20 text-[#FF2A2A]"
                            : "border-[#475569]/60 text-[#475569]"
                        }`}
                      >
                        {isLiveNow ? t.liveBadge : t.historyBadge}
                      </span>
                      {alert.is_demo && (
                        <span className="border border-[#FFB000] px-1 py-0.5 font-hud text-[9px] font-semibold tracking-[0.12em] text-[#FFB000]">
                          DEMO
                        </span>
                      )}
                      <span
                        className={`border px-1 py-0.5 font-hud text-[9px] font-semibold uppercase tracking-[0.12em] ${statusColor}`}
                      >
                        {t.statusLabels[alert.status]}
                      </span>
                    </div>
                  </div>

                  <div className="mt-1.5 flex items-center justify-between text-[11px] text-[#E2E8F0]">
                    <span>
                      {t.missLabel} {alert.min_distance_km.toFixed(2)} KM
                    </span>
                    <span className="text-[#475569]">
                      {t.vrelLabel} {alert.rel_velocity_kms.toFixed(2)} KM/S
                    </span>
                  </div>

                  <div className="mt-2 flex flex-wrap items-center gap-1.5">
                    {alert.status === "open" && (
                      <button
                        type="button"
                        disabled={busyId === alert.id}
                        onClick={() => handleTransition(alert.id, "acked")}
                        className="border border-[#FFB000]/70 bg-[#FFB000]/10 px-2 py-0.5 font-hud text-[10px] font-semibold uppercase tracking-[0.16em] text-[#FFB000] hover:bg-[#FFB000]/20 disabled:opacity-50"
                      >
                        {t.ackBtn}
                      </button>
                    )}

                    {alert.status !== "resolved" && (
                      <button
                        type="button"
                        disabled={busyId === alert.id}
                        onClick={() => handleTransition(alert.id, "resolved")}
                        className="border border-[#00FF66]/60 bg-[#00FF66]/10 px-2 py-0.5 font-hud text-[10px] font-semibold uppercase tracking-[0.16em] text-[#00FF66] hover:bg-[#00FF66]/20 disabled:opacity-50"
                      >
                        {t.resolveBtn}
                      </button>
                    )}

                    <button
                      type="button"
                      onClick={() => toggleAudit(alert.id)}
                      className="ml-auto border border-[#1A2332] px-2 py-0.5 font-hud text-[10px] font-semibold uppercase tracking-[0.16em] text-[#475569] hover:border-[#475569] hover:text-[#E2E8F0]"
                    >
                      {isExpanded ? t.hideAuditBtn : t.auditBtn}
                    </button>
                  </div>

                  {isExpanded && (
                    <div className="mt-2 border-t border-[#1A2332] pt-2 text-[10px] text-[#475569]">
                      {!logs ? (
                        <span>{t.loadingAudit}</span>
                      ) : logs.length === 0 ? (
                        <span>{t.noAudit}</span>
                      ) : (
                        <ul className="space-y-1">
                          {logs.map((entry) => (
                            <li key={entry.id} className="flex justify-between gap-2">
                              <span className="text-[#E2E8F0]">
                                {entry.action.toUpperCase()} ({entry.actor})
                              </span>
                              <span>
                                {new Date(entry.created_at).toISOString().slice(11, 19)}Z
                              </span>
                            </li>
                          ))}
                        </ul>
                      )}
                    </div>
                  )}
                </li>
              );
            })}
          </ul>
        )}
      </div>
    </HudPanel>
  );
}
