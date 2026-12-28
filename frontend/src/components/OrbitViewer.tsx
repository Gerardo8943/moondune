"use client";

import dynamic from "next/dynamic";
import type { ObjectTypeCode, TickPayload } from "@/lib/types";

const OrbitCanvas = dynamic(
  () => import("./OrbitCanvas").then((mod) => mod.OrbitCanvas),
  {
    ssr: false,
    loading: () => (
      <div className="flex h-full w-full items-center justify-center bg-[#05070A] font-mono text-xs uppercase tracking-[0.2em] text-[#475569]">
        INIT WEBGL RADAR VIEWPORT...
      </div>
    ),
  }
);

interface OrbitViewerProps {
  latestTickRef: React.RefObject<TickPayload | null>;
  selectedNoradId: number | null;
  orbitPaths: Array<{ points: [number, number, number][]; color: string }>;
  visibleTypes: Record<ObjectTypeCode, boolean>;
  onSelectSatellite: (noradId: number | null) => void;
}

export function OrbitViewer(props: OrbitViewerProps) {
  return <OrbitCanvas {...props} />;
}
