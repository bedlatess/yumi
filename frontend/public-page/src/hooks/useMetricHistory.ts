import { useRef } from 'react';
import type { NodeWithStatus } from '../types/komari';

export interface MetricSnapshot {
  ts: number;
  cpu: number;
  ram: number;
  disk: number;
  netUp: number;
  netDown: number;
  load1: number;
}

const MAX_POINTS = 60;

export function useMetricHistory() {
  const historyRef = useRef<Map<string, MetricSnapshot[]>>(new Map());

  const feed = (nodes: NodeWithStatus[]) => {
    const now = Date.now();
    const map = historyRef.current;
    for (const node of nodes) {
      if (!node.stats) continue;
      const snap: MetricSnapshot = {
        ts: now,
        cpu: node.stats.cpu.usage,
        ram: node.stats.ram.used_percent,
        disk: node.stats.disk.used_percent,
        netUp: node.stats.network.up,
        netDown: node.stats.network.down,
        load1: node.stats.load.load1,
      };
      let arr = map.get(node.uuid);
      if (!arr) {
        arr = [];
        map.set(node.uuid, arr);
      }
      arr.push(snap);
      if (arr.length > MAX_POINTS) arr.shift();
    }
  };

  const getHistory = (uuid: string): MetricSnapshot[] => {
    return historyRef.current.get(uuid) ?? [];
  };

  return { feed, getHistory };
}