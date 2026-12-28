"use client";

import { useEffect, useRef } from "react";
import * as THREE from "three";
import { OrbitControls } from "three/examples/jsm/controls/OrbitControls.js";
import { eciToScene, gmstRadians, TYPE_COLORS } from "@/lib/coords";
import { buildContinentLinePositions, loadWorldGeo } from "@/lib/geo";
import type { ObjectTypeCode, TickPayload } from "@/lib/types";

const MAX_SATELLITES = 5000;
const HAZARD_COLOR = new THREE.Color("#FF2A2A");
const SELECTED_COLOR = new THREE.Color("#E2E8F0");

interface OrbitCanvasProps {
  latestTickRef: React.RefObject<TickPayload | null>;
  selectedNoradId: number | null;
  orbitPaths: Array<{ points: [number, number, number][]; color: string }>;
  visibleTypes: Record<ObjectTypeCode, boolean>;
  onSelectSatellite: (noradId: number | null) => void;
}

export function OrbitCanvas({
  latestTickRef,
  selectedNoradId,
  orbitPaths,
  visibleTypes,
  onSelectSatellite,
}: OrbitCanvasProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const selectedRef = useRef<number | null>(selectedNoradId);
  const orbitPathsRef = useRef(orbitPaths);
  const visibleTypesRef = useRef<Record<ObjectTypeCode, boolean>>(visibleTypes);
  const onSelectRef = useRef(onSelectSatellite);
  const forceRedrawRef = useRef(false);

  useEffect(() => {
    selectedRef.current = selectedNoradId;
    forceRedrawRef.current = true;
  }, [selectedNoradId]);

  useEffect(() => {
    orbitPathsRef.current = orbitPaths;
    forceRedrawRef.current = true;
  }, [orbitPaths]);

  useEffect(() => {
    visibleTypesRef.current = visibleTypes;
    forceRedrawRef.current = true;
  }, [visibleTypes]);

  useEffect(() => {
    onSelectRef.current = onSelectSatellite;
  }, [onSelectSatellite]);

  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;

    const scene = new THREE.Scene();
    scene.background = new THREE.Color("#05070A");

    const width = container.clientWidth || window.innerWidth;
    const height = container.clientHeight || window.innerHeight;

    const camera = new THREE.PerspectiveCamera(45, width / height, 0.1, 100);
    camera.position.set(2.5, 1.4, 2.9);

    const renderer = new THREE.WebGLRenderer({ antialias: true, powerPreference: "high-performance" });
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
    renderer.setSize(width, height);
    container.appendChild(renderer.domElement);

    const controls = new OrbitControls(camera, renderer.domElement);
    controls.enableDamping = true;
    controls.dampingFactor = 0.06;
    controls.minDistance = 1.35;
    controls.maxDistance = 12;

    // Starfield background for orbital depth.
    const starPositions = new Float32Array(700 * 3);
    for (let i = 0; i < 700; i++) {
      const r = 18 + (i % 7) * 2;
      const theta = i * 2.39996;
      const phi = Math.acos(1 - (2 * (i + 0.5)) / 700);
      starPositions[i * 3] = r * Math.sin(phi) * Math.cos(theta);
      starPositions[i * 3 + 1] = r * Math.cos(phi);
      starPositions[i * 3 + 2] = r * Math.sin(phi) * Math.sin(theta);
    }
    const starsGeo = new THREE.BufferGeometry();
    starsGeo.setAttribute("position", new THREE.BufferAttribute(starPositions, 3));
    const starsMat = new THREE.PointsMaterial({ color: "#475569", size: 0.05 });
    scene.add(new THREE.Points(starsGeo, starsMat));

    // Earth group rotates by GMST under ECI satellite coordinates.
    const earthGroup = new THREE.Group();
    const earthGeo = new THREE.SphereGeometry(1, 64, 48);
    // Smooth, slightly lighter oceanic slate so the globe silhouette clearly separates from #05070A space.
    const earthMat = new THREE.MeshBasicMaterial({ color: "#111B2B" });
    earthGroup.add(new THREE.Mesh(earthGeo, earthMat));

    // Crisp outer horizon ring separating Earth's limb from deep space without surface clutter.
    const limbGeo = new THREE.SphereGeometry(1.012, 48, 36);
    const limbMat = new THREE.MeshBasicMaterial({
      color: "#1E3048",
      transparent: true,
      opacity: 0.35,
      side: THREE.BackSide,
    });
    earthGroup.add(new THREE.Mesh(limbGeo, limbMat));

    const continentsGeo = new THREE.BufferGeometry();
    const continentsMat = new THREE.LineBasicMaterial({
      color: "#00FF66",
      transparent: true,
      opacity: 0.42,
    });
    const continentsLines = new THREE.LineSegments(continentsGeo, continentsMat);
    earthGroup.add(continentsLines);

    let disposed = false;
    loadWorldGeo()
      .then((geo) => {
        if (disposed) return;
        const linePositions = buildContinentLinePositions(geo, 1.004);
        continentsGeo.setAttribute(
          "position",
          new THREE.BufferAttribute(linePositions, 3)
        );
      })
      .catch(() => {
        // Keep wireframe globe if continent outline fails to load.
      });

    const equatorGeo = new THREE.RingGeometry(1.005, 1.008, 64);
    const equatorMat = new THREE.MeshBasicMaterial({
      color: "#00FF66",
      transparent: true,
      opacity: 0.14,
      side: THREE.DoubleSide,
    });
    const equatorRing = new THREE.Mesh(equatorGeo, equatorMat);
    equatorRing.rotation.x = Math.PI / 2;
    earthGroup.add(equatorRing);

    scene.add(earthGroup);

    // Single InstancedMesh renders all satellites/debris in 1 GPU draw call.
    const satGeo = new THREE.SphereGeometry(0.017, 8, 8);
    const satMat = new THREE.MeshBasicMaterial({ color: 0xffffff });
    const satMesh = new THREE.InstancedMesh(satGeo, satMat, MAX_SATELLITES);
    satMesh.count = 0;
    satMesh.instanceMatrix.setUsage(THREE.DynamicDrawUsage);
    satMesh.frustumCulled = false;
    scene.add(satMesh);

    // Line segments highlighting active conjunction pairs.
    const hazardLineGeo = new THREE.BufferGeometry();
    const hazardLineMat = new THREE.LineBasicMaterial({ color: "#FF2A2A" });
    const hazardLines = new THREE.LineSegments(hazardLineGeo, hazardLineMat);
    hazardLines.frustumCulled = false;
    scene.add(hazardLines);

    // Group holding predicted orbital path rings for selected target / conjunction pair.
    const orbitGroup = new THREE.Group();
    scene.add(orbitGroup);
    let lastOrbitRef: typeof orbitPaths | null = null;

    const palette: Record<ObjectTypeCode, THREE.Color> = {
      0: new THREE.Color(TYPE_COLORS[0]),
      1: new THREE.Color(TYPE_COLORS[1]),
      2: new THREE.Color(TYPE_COLORS[2]),
      3: new THREE.Color(TYPE_COLORS[3]),
    };

    const dummy = new THREE.Object3D();
    const raycaster = new THREE.Raycaster();
    const pointer = new THREE.Vector2();
    let pointerDownPos = { x: 0, y: 0 };
    let renderedIds: number[] = [];
    let lastRenderedTs = "";

    const handlePointerDown = (e: PointerEvent) => {
      pointerDownPos = { x: e.clientX, y: e.clientY };
    };

    const handlePointerUp = (e: PointerEvent) => {
      const moved = Math.hypot(e.clientX - pointerDownPos.x, e.clientY - pointerDownPos.y);
      if (moved > 5 || satMesh.count === 0) return;

      const rect = renderer.domElement.getBoundingClientRect();
      pointer.x = ((e.clientX - rect.left) / rect.width) * 2 - 1;
      pointer.y = -((e.clientY - rect.top) / rect.height) * 2 + 1;

      raycaster.setFromCamera(pointer, camera);
      const hits = raycaster.intersectObject(satMesh, false);
      if (hits.length > 0 && hits[0].instanceId !== undefined) {
        const noradId = renderedIds[hits[0].instanceId] ?? null;
        onSelectRef.current(noradId);
      }
    };

    renderer.domElement.addEventListener("pointerdown", handlePointerDown);
    renderer.domElement.addEventListener("pointerup", handlePointerUp);

    const resizeObserver = new ResizeObserver((entries) => {
      const entry = entries[0];
      if (!entry) return;
      const nextW = Math.max(1, entry.contentRect.width);
      const nextH = Math.max(1, entry.contentRect.height);
      camera.aspect = nextW / nextH;
      camera.updateProjectionMatrix();
      renderer.setSize(nextW, nextH);
    });
    resizeObserver.observe(container);

    let rafId = 0;
    const animate = () => {
      rafId = requestAnimationFrame(animate);

      const tick = latestTickRef.current;
      const currentSelected = selectedRef.current;
      const typeMask = visibleTypesRef.current;

      if (tick && (tick.ts !== lastRenderedTs || forceRedrawRef.current)) {
        lastRenderedTs = tick.ts;
        forceRedrawRef.current = false;

        earthGroup.rotation.y = gmstRadians(tick.ts);

        const hazardSet = new Set<number>();
        const posById = new Map<number, [number, number, number]>();
        for (const pair of tick.active_pairs ?? []) {
          hazardSet.add(pair.sat_a);
          hazardSet.add(pair.sat_b);
        }

        const sats = tick.satellites ?? [];
        renderedIds = [];
        let instanceIdx = 0;

        for (let i = 0; i < sats.length && instanceIdx < MAX_SATELLITES; i++) {
          const [noradId, xKm, yKm, zKm, rawCode] = sats[i];
          const code = ((rawCode >= 0 && rawCode <= 3 ? rawCode : 3) as ObjectTypeCode);
          const isHazard = hazardSet.has(noradId);
          const isSelected = noradId === currentSelected;

          // Keep hazard and selected objects visible even if their category filter is off.
          if (!typeMask[code] && !isHazard && !isSelected) {
            continue;
          }

          const [sx, sy, sz] = eciToScene(xKm, yKm, zKm);
          renderedIds.push(noradId);
          posById.set(noradId, [sx, sy, sz]);

          dummy.position.set(sx, sy, sz);
          const scale = isSelected ? 1.85 : isHazard ? 1.55 : 1.0;
          dummy.scale.setScalar(scale);
          dummy.updateMatrix();
          satMesh.setMatrixAt(instanceIdx, dummy.matrix);

          if (isSelected) {
            satMesh.setColorAt(instanceIdx, SELECTED_COLOR);
          } else if (isHazard) {
            satMesh.setColorAt(instanceIdx, HAZARD_COLOR);
          } else {
            satMesh.setColorAt(instanceIdx, palette[code]);
          }
          instanceIdx++;
        }

        satMesh.count = instanceIdx;
        satMesh.instanceMatrix.needsUpdate = true;
        if (satMesh.instanceColor) {
          satMesh.instanceColor.needsUpdate = true;
        }

        const lineCoords: number[] = [];
        for (const pair of tick.active_pairs ?? []) {
          const a = posById.get(pair.sat_a);
          const b = posById.get(pair.sat_b);
          if (a && b) {
            lineCoords.push(a[0], a[1], a[2], b[0], b[1], b[2]);
          }
        }
        hazardLineGeo.setAttribute(
          "position",
          new THREE.Float32BufferAttribute(lineCoords, 3)
        );
      }

      if (orbitPathsRef.current !== lastOrbitRef) {
        lastOrbitRef = orbitPathsRef.current;
        for (const child of orbitGroup.children) {
          const line = child as THREE.Line;
          line.geometry.dispose();
          (line.material as THREE.Material).dispose();
        }
        orbitGroup.clear();

        for (const path of lastOrbitRef) {
          if (path.points.length < 2) continue;
          const verts = new Float32Array(path.points.length * 3);
          for (let i = 0; i < path.points.length; i++) {
            const [sx, sy, sz] = eciToScene(
              path.points[i][0],
              path.points[i][1],
              path.points[i][2]
            );
            verts[i * 3] = sx;
            verts[i * 3 + 1] = sy;
            verts[i * 3 + 2] = sz;
          }
          const geo = new THREE.BufferGeometry();
          geo.setAttribute("position", new THREE.BufferAttribute(verts, 3));
          const mat = new THREE.LineBasicMaterial({
            color: path.color,
            transparent: true,
            opacity: 0.72,
          });
          orbitGroup.add(new THREE.Line(geo, mat));
        }
      }

      controls.update();
      renderer.render(scene, camera);
    };

    animate();

    return () => {
      disposed = true;
      cancelAnimationFrame(rafId);
      resizeObserver.disconnect();
      renderer.domElement.removeEventListener("pointerdown", handlePointerDown);
      renderer.domElement.removeEventListener("pointerup", handlePointerUp);
      controls.dispose();
      starsGeo.dispose();
      starsMat.dispose();
      earthGeo.dispose();
      earthMat.dispose();
      limbGeo.dispose();
      limbMat.dispose();
      continentsGeo.dispose();
      continentsMat.dispose();
      equatorGeo.dispose();
      equatorMat.dispose();
      satGeo.dispose();
      satMat.dispose();
      hazardLineGeo.dispose();
      hazardLineMat.dispose();
      for (const child of orbitGroup.children) {
        const line = child as THREE.Line;
        line.geometry.dispose();
        (line.material as THREE.Material).dispose();
      }
      renderer.dispose();
      if (renderer.domElement.parentNode === container) {
        container.removeChild(renderer.domElement);
      }
    };
  }, [latestTickRef]);

  return (
    <div
      ref={containerRef}
      aria-label="Interactive 3D Earth and satellite orbital radar"
      className="h-full w-full cursor-crosshair bg-[#05070A]"
    />
  );
}
