"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { API_BASE_URL } from "@/lib/api";
import type {
  ActivePair,
  SatelliteTuple,
  StreamConnectionStatus,
  TickPayload,
} from "@/lib/types";

export interface OrbitalStreamState {
  status: StreamConnectionStatus;
  lastTickTs: string | null;
  objectCount: number;
  activePairs: ActivePair[];
  selectedNoradId: number | null;
  selectedTuple: SatelliteTuple | null;
  selectSatellite: (noradId: number | null) => void;
  /** Ref holding the latest full 1Hz frame so WebGL renders at 60fps without React re-renders. */
  latestTickRef: React.RefObject<TickPayload | null>;
}

/**
 * Subscribes to Go's 1Hz SSE stream (/api/v1/stream), buffering full frames in a ref
 * while updating lightweight React state for status indicators, active alerts, and the selected satellite.
 */
export function useOrbitalStream(): OrbitalStreamState {
  const latestTickRef = useRef<TickPayload | null>(null);
  const selectedIdRef = useRef<number | null>(null);

  const [status, setStatus] = useState<StreamConnectionStatus>("connecting");
  const [lastTickTs, setLastTickTs] = useState<string | null>(null);
  const [objectCount, setObjectCount] = useState<number>(0);
  const [activePairs, setActivePairs] = useState<ActivePair[]>([]);
  const [selectedNoradId, setSelectedNoradId] = useState<number | null>(null);
  const [selectedTuple, setSelectedTuple] = useState<SatelliteTuple | null>(null);

  const selectSatellite = useCallback((noradId: number | null) => {
    selectedIdRef.current = noradId;
    setSelectedNoradId(noradId);
    if (noradId === null) {
      setSelectedTuple(null);
      return;
    }
    const found =
      latestTickRef.current?.satellites.find((s) => s[0] === noradId) ?? null;
    setSelectedTuple(found);
  }, []);

  useEffect(() => {
    const source = new EventSource(`${API_BASE_URL}/api/v1/stream`);

    source.onopen = () => {
      setStatus("connected");
    };

    const handleTick = (event: MessageEvent<string>) => {
      try {
        const parsed = JSON.parse(event.data) as TickPayload;
        latestTickRef.current = parsed;
        setStatus("connected");
        setLastTickTs(parsed.ts);
        setObjectCount(parsed.count);
        setActivePairs(parsed.active_pairs ?? []);

        if (selectedIdRef.current !== null) {
          setSelectedTuple(
            parsed.satellites.find((s) => s[0] === selectedIdRef.current) ?? null
          );
        }
      } catch {
        // Ignore malformed SSE payload frames.
      }
    };

    source.addEventListener("tick", handleTick as EventListener);

    source.onerror = () => {
      setStatus("error");
    };

    return () => {
      source.removeEventListener("tick", handleTick as EventListener);
      source.close();
    };
  }, []);

  return {
    status,
    lastTickTs,
    objectCount,
    activePairs,
    selectedNoradId,
    selectedTuple,
    selectSatellite,
    latestTickRef,
  };
}
