"use client";

import { useState } from "react";
import { triggerDemoConjunction } from "@/lib/api";
import { HUD_COPY, type Lang } from "@/lib/i18n";
import { HudPanel } from "./HudPanel";

interface DemoButtonProps {
  lang: Lang;
  onInjected: () => void;
}

export function DemoButton({ lang, onInjected }: DemoButtonProps) {
  const t = HUD_COPY[lang];
  const [token, setToken] = useState(() => {
    if (typeof window === "undefined") return "";
    return window.sessionStorage.getItem("moondune_demo_token") ?? "";
  });
  const [busy, setBusy] = useState(false);
  const [feedback, setFeedback] = useState<{ kind: "ok" | "err"; text: string } | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = token.trim();
    if (!trimmed) {
      setFeedback({ kind: "err", text: t.demoEnterToken });
      return;
    }

    setBusy(true);
    setFeedback(null);

    try {
      window.sessionStorage.setItem("moondune_demo_token", trimmed);
      const res = await triggerDemoConjunction(trimmed);
      setFeedback({
        kind: "ok",
        text: `#${res.sat_a_norad_id} ↔ #${res.sat_b_norad_id} @ ${res.distance_km.toFixed(1)} KM`,
      });
      window.setTimeout(() => {
        onInjected();
      }, 1150);
    } catch (err) {
      setFeedback({
        kind: "err",
        text: err instanceof Error ? err.message.toUpperCase() : t.demoFailed,
      });
    } finally {
      setBusy(false);
    }
  };

  return (
    <HudPanel title={t.demoTitle} accent="caution">
      <form onSubmit={handleSubmit} className="space-y-2 p-3">
        <div>
          <label
            htmlFor="demo-token"
            className="mb-1 block font-hud text-[10px] font-semibold uppercase tracking-[0.18em] text-[#475569]"
          >
            {t.demoTokenLabel}
          </label>
          <input
            id="demo-token"
            type="password"
            value={token}
            onChange={(e) => setToken(e.target.value)}
            placeholder="dev-secret"
            autoComplete="off"
            className="w-full rounded-none border border-[#1A2332] bg-[#05070A] px-2.5 py-1.5 font-mono text-xs text-[#E2E8F0] placeholder:text-[#475569] focus:border-[#FFB000] focus:outline-none"
          />
        </div>

        <button
          type="submit"
          disabled={busy}
          className="w-full rounded-none border border-[#FFB000]/70 bg-[#FFB000]/10 px-3 py-1.5 font-hud text-[11px] font-semibold uppercase tracking-[0.18em] text-[#FFB000] transition-colors hover:bg-[#FFB000]/20 disabled:opacity-50"
        >
          {busy ? t.demoInjecting : t.demoInjectBtn}
        </button>

        {feedback && (
          <p
            role="status"
            className={`font-mono text-[10px] tabular-nums ${
              feedback.kind === "ok" ? "text-[#00FF66]" : "text-[#FF2A2A]"
            }`}
          >
            {feedback.text}
          </p>
        )}
      </form>
    </HudPanel>
  );
}
