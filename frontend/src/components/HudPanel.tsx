import type { ReactNode } from "react";

interface HudPanelProps {
  title?: string;
  accent?: "nominal" | "caution" | "critical" | "neutral";
  rightSlot?: ReactNode;
  className?: string;
  children: ReactNode;
}

const ACCENT_BORDER: Record<NonNullable<HudPanelProps["accent"]>, string> = {
  nominal: "border-[#00FF66]/60",
  caution: "border-[#FFB000]/60",
  critical: "border-[#FF2A2A]/70",
  neutral: "border-[#475569]",
};

/**
 * Sharp-cornered translucent aerospace HUD container with tactical corner reticles.
 */
export function HudPanel({
  title,
  accent = "neutral",
  rightSlot,
  className = "",
  children,
}: HudPanelProps) {
  const bracketColor = ACCENT_BORDER[accent];

  return (
    <section
      className={`relative pointer-events-auto rounded-none border border-[#1A2332] bg-[#0A0E14]/80 backdrop-blur-md ${className}`}
    >
      {/* Corner precision reticle brackets */}
      <span
        aria-hidden="true"
        className={`pointer-events-none absolute -top-px -left-px h-2 w-2 border-t border-l ${bracketColor}`}
      />
      <span
        aria-hidden="true"
        className={`pointer-events-none absolute -top-px -right-px h-2 w-2 border-t border-r ${bracketColor}`}
      />
      <span
        aria-hidden="true"
        className={`pointer-events-none absolute -bottom-px -left-px h-2 w-2 border-b border-l ${bracketColor}`}
      />
      <span
        aria-hidden="true"
        className={`pointer-events-none absolute -bottom-px -right-px h-2 w-2 border-b border-r ${bracketColor}`}
      />

      {title && (
        <div className="flex items-center justify-between gap-2 border-b border-[#1A2332] px-3 py-2">
          <h2 className="font-hud text-[11px] font-semibold uppercase tracking-[0.2em] text-[#475569]">
            {title}
          </h2>
          {rightSlot}
        </div>
      )}

      {children}
    </section>
  );
}
