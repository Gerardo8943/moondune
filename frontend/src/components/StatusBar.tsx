"use client";

import { HUD_COPY, type Lang } from "@/lib/i18n";
import type { StreamConnectionStatus } from "@/lib/types";

interface StatusBarProps {
  lang: Lang;
  onToggleLang: () => void;
  status: StreamConnectionStatus;
  objectCount: number;
  activeCount: number;
  lastTickTs: string | null;
}

export function StatusBar({
  lang,
  onToggleLang,
  status,
  objectCount,
  activeCount,
  lastTickTs,
}: StatusBarProps) {
  const t = HUD_COPY[lang];

  const statusStyles: Record<
    StreamConnectionStatus,
    { square: string; text: string; label: string }
  > = {
    connected: { square: "bg-[#00FF66]", text: "text-[#00FF66]", label: t.linkConnected },
    connecting: { square: "bg-[#FFB000]", text: "text-[#FFB000]", label: t.linkConnecting },
    error: { square: "bg-[#FF2A2A]", text: "text-[#FF2A2A]", label: t.linkError },
  };

  const badge = statusStyles[status];
  const utcFormatted = lastTickTs
    ? new Date(lastTickTs).toISOString().replace("T", " ").slice(0, 19) + " UTC"
    : "-- -- -- UTC";

  return (
    <header className="pointer-events-auto relative flex flex-wrap items-center justify-between gap-3 rounded-none border border-[#1A2332] bg-[#0A0E14]/85 px-4 py-2.5 backdrop-blur-md">
      {/* Corner reticle marks */}
      <span aria-hidden="true" className="pointer-events-none absolute -top-px -left-px h-2 w-2 border-t border-l border-[#00FF66]/60" />
      <span aria-hidden="true" className="pointer-events-none absolute -top-px -right-px h-2 w-2 border-t border-r border-[#00FF66]/60" />
      <span aria-hidden="true" className="pointer-events-none absolute -bottom-px -left-px h-2 w-2 border-b border-l border-[#00FF66]/60" />
      <span aria-hidden="true" className="pointer-events-none absolute -bottom-px -right-px h-2 w-2 border-b border-r border-[#00FF66]/60" />

      <div className="flex items-center gap-4">
        <div className="flex items-center gap-2.5">
          <span aria-hidden="true" className="h-2.5 w-2.5 bg-[#00FF66]" />
          <h1 className="font-display text-sm font-bold tracking-[0.16em] text-[#E2E8F0]">
            MOONDUNE
          </h1>
        </div>
        <span className="hidden h-3.5 w-px bg-[#1A2332] sm:inline-block" aria-hidden="true" />
        <span className="hidden font-hud text-[11px] font-medium uppercase tracking-[0.2em] text-[#475569] sm:inline-block">
          {t.subtitle}
        </span>
      </div>

      <div className="flex flex-wrap items-center gap-2.5 font-mono text-xs tabular-nums">
        <div className="flex items-center gap-2 border border-[#1A2332] bg-[#05070A]/80 px-2.5 py-1">
          <span aria-hidden="true" className={`h-1.5 w-1.5 ${badge.square}`} />
          <span className={`font-hud text-[11px] font-semibold tracking-[0.14em] ${badge.text}`}>
            {badge.label}
          </span>
        </div>

        <div className="border border-[#1A2332] bg-[#05070A]/80 px-2.5 py-1 text-[#475569]">
          <span className="font-hud text-[10px] uppercase tracking-[0.18em]">{t.tracked} </span>
          <span className="font-semibold text-[#00FF66]">{String(objectCount).padStart(4, "0")}</span>
        </div>

        <div
          className={`border px-2.5 py-1 ${
            activeCount > 0
              ? "border-[#FF2A2A] bg-[#FF2A2A]/15 text-[#FF2A2A]"
              : "border-[#1A2332] bg-[#05070A]/80 text-[#475569]"
          }`}
        >
          <span className="font-hud text-[10px] uppercase tracking-[0.18em]">{t.conjunctions} </span>
          <span className={`font-semibold ${activeCount > 0 ? "text-[#FF2A2A]" : "text-[#E2E8F0]"}`}>
            {String(activeCount).padStart(2, "0")}
          </span>
        </div>

        <time
          dateTime={lastTickTs ?? undefined}
          aria-live="off"
          className="border border-[#1A2332] bg-[#05070A]/80 px-2.5 py-1 text-[11px] text-[#E2E8F0]"
        >
          {utcFormatted}
        </time>

        <button
          type="button"
          onClick={onToggleLang}
          aria-label={lang === "en" ? "Cambiar interfaz a español" : "Switch interface to English"}
          className="border border-[#1A2332] bg-[#05070A] px-2.5 py-1 font-hud text-[11px] font-semibold uppercase tracking-[0.16em] text-[#E2E8F0] transition-colors hover:border-[#00FF66]/60 hover:text-[#00FF66]"
        >
          {lang === "en" ? "ES" : "EN"}
        </button>
      </div>
    </header>
  );
}
