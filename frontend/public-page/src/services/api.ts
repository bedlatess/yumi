/* ── HTTP API Service ── */

import { buildApiUrl } from '../lib/utils';
import type { PublicAgent, PublicSettings } from '../types/api';
import type {
  CompatKomariResponse,
  CompatServerStatusResponse,
  CompatStatusPageResponse,
  CompatUptimeKumaResponse,
  PublicBootstrapResponse,
  PublicGeoResponse,
  PublicGroupSummary,
  PublicNodeMetricsResponse,
  PublicNodeResponse,
  PublicSummary,
  PublicTagSummary,
  PublicThemeResponse,
  PublicTimelineResponse,
} from '../types/theme';

export async function fetchStatus(token: string): Promise<PublicAgent[]> {
  const res = await fetch(buildApiUrl('/status', token), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  const json = await res.json();
  const agents: PublicAgent[] | undefined = json?.status?.agents;
  if (!agents) throw new Error('Unexpected response shape');
  return agents;
}

export async function fetchSettings(token: string): Promise<PublicSettings> {
  const res = await fetch(buildApiUrl('/site-settings', token), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  const json = await res.json();
  const settings: PublicSettings | undefined = json?.settings;
  if (!settings) throw new Error('Unexpected response shape');
  return settings;
}

export async function fetchTheme(token: string): Promise<PublicThemeResponse> {
  const res = await fetch(buildApiUrl('/theme', token), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  return res.json();
}

export async function fetchBootstrap(token: string): Promise<PublicBootstrapResponse> {
  const res = await fetch(buildApiUrl('/bootstrap', token), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  return res.json();
}

export async function fetchSummary(token: string): Promise<PublicSummary> {
  const res = await fetch(buildApiUrl('/summary', token), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  const json = await res.json();
  return json.summary;
}

export async function fetchNodes(token: string, params?: { status?: string; group?: string; tag?: string; search?: string }): Promise<PublicAgent[]> {
  const res = await fetch(buildApiUrl('/nodes', token, params), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  const json = await res.json();
  return json.nodes ?? [];
}

export async function fetchNode(token: string, nodeId: number): Promise<PublicNodeResponse> {
  const res = await fetch(buildApiUrl(`/nodes/${nodeId}`, token), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  return res.json();
}

export async function fetchNodeMetrics(token: string, nodeId: number, limit = 100): Promise<PublicNodeMetricsResponse> {
  const res = await fetch(buildApiUrl(`/nodes/${nodeId}/metrics`, token, { limit }), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  return res.json();
}

export async function fetchGroups(token: string): Promise<PublicGroupSummary[]> {
  const res = await fetch(buildApiUrl('/groups', token), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  const json = await res.json();
  return json.groups ?? [];
}

export async function fetchTags(token: string): Promise<PublicTagSummary[]> {
  const res = await fetch(buildApiUrl('/tags', token), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  const json = await res.json();
  return json.tags ?? [];
}

export async function fetchGeo(token: string): Promise<PublicGeoResponse> {
  const res = await fetch(buildApiUrl('/geo', token), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  return res.json();
}

export async function fetchTimeline(token: string, params?: { limit?: number; nodes?: number }): Promise<PublicTimelineResponse> {
  const res = await fetch(buildApiUrl('/timeline', token, params), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  return res.json();
}

export async function fetchPrometheus(token: string): Promise<string> {
  const res = await fetch(buildApiUrl('/prometheus', token), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  return res.text();
}

export async function fetchCompat(token: string, format: 'komari'): Promise<CompatKomariResponse>;
export async function fetchCompat(token: string, format: 'serverstatus' | 'nezha'): Promise<CompatServerStatusResponse>;
export async function fetchCompat(token: string, format: 'statuspage' | 'upptime'): Promise<CompatStatusPageResponse>;
export async function fetchCompat(token: string, format: 'uptime-kuma' | 'uptimekuma'): Promise<CompatUptimeKumaResponse>;
export async function fetchCompat(token: string, format: 'komari' | 'serverstatus' | 'nezha' | 'statuspage' | 'upptime' | 'uptime-kuma' | 'uptimekuma') {
  const res = await fetch(buildApiUrl(`/compat/${format}`, token), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  return res.json();
}

// ── Ping targets & chart (public, from backend ping service) ──

export interface PublicPingTarget {
  id: number;
  name: string;
  status: string;
  sources: PingChartSource[];
}

export interface NodePingTargetStatus {
  target_id: number;
  name: string;
  success: boolean;
  latency: number;
  error?: string;
  timestamp?: string;
}

export interface PingChartSource {
  id: number;
  name: string;
  region: string;
  status: string;
  latency: number;
}

export interface PingChartPoint {
  timestamp: string;
  values: Record<string, number>;
}

export interface PingChartResponse {
  target: PublicPingTarget | null;
  points: PingChartPoint[];
}

export async function fetchPingTargets(token: string): Promise<PublicPingTarget[]> {
  const res = await fetch(buildApiUrl('/ping/targets', token), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  const json = await res.json();
  return json?.targets ?? [];
}

export async function fetchNodePingStatus(
  token: string,
  agentId: number,
): Promise<NodePingTargetStatus[]> {
  const res = await fetch(buildApiUrl('/ping/node', token, { agent_id: agentId }), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  const json = await res.json();
  return json?.targets ?? [];
}

export async function fetchPingChart(
  token: string,
  targetId: number,
  agentId?: number,
  minutes = 60,
  limit = 300,
): Promise<PingChartResponse> {
  const res = await fetch(buildApiUrl('/ping/chart', token, {
    target_id: targetId,
    agent_id: agentId && agentId > 0 ? agentId : undefined,
    minutes,
    limit,
  }), { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
  return res.json();
}
