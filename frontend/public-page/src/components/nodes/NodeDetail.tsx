import { useState, useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import {
  AreaChart, Area, XAxis, YAxis, Tooltip, ResponsiveContainer,
  CartesianGrid,
} from 'recharts';
import type { NodeWithStatus } from '../../types/komari';
import { getConfig, formatUptime } from '../../lib/utils';
import { fetchNodePingStatus, fetchPingTargets, fetchPingChart } from '../../services/api';
import type { NodePingTargetStatus, PublicPingTarget, PingChartResponse, PingChartPoint } from '../../services/api';
import type { MetricSnapshot } from '../../hooks/useMetricHistory';

interface NodeDetailProps {
  node: NodeWithStatus;
  history: MetricSnapshot[];
  onClose: () => void;
}

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
  return `${(bytes / Math.pow(1024, i)).toFixed(1)} ${units[i]}`;
}

function formatNetSpeed(bytes: number): string {
  if (bytes < 1024) return `${bytes.toFixed(0)} B/s`;
  if (bytes < 1048576) return `${(bytes / 1024).toFixed(1)} KB/s`;
  if (bytes < 1073741824) return `${(bytes / 1048576).toFixed(1)} MB/s`;
  return `${(bytes / 1073741824).toFixed(2)} GB/s`;
}

function formatProbeTime(value?: string): string {
  if (!value) return '--';
  const time = new Date(value).getTime();
  if (Number.isNaN(time)) return '--';
  return new Date(time).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' });
}

function NodePingStatusCard({ status, selected, onClick }: {
  status: NodePingTargetStatus;
  selected: boolean;
  onClick: () => void;
}) {
  const { t } = useTranslation();
  const hasProbe = !!status.timestamp;
  const isUp = hasProbe && status.success;
  const statusText = hasProbe ? (isUp ? t('detail.operational') : t('detail.lossFull')) : t('detail.probePending');

  return (
    <button
      onClick={onClick}
      className={`group relative min-h-[112px] rounded-2xl border bg-slate-900/40 p-4 text-left transition-all overflow-hidden ${
        selected
          ? 'border-accent/45 shadow-[0_0_22px_var(--accent-glow)]'
          : 'border-neutral-800/60 hover:border-neutral-700/80 hover:bg-slate-900/55'
      }`}
    >
      <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_18%_0%,rgba(255,255,255,0.08),transparent_34%),linear-gradient(135deg,rgba(255,255,255,0.04),transparent_42%)] opacity-70" />
      <div className="relative flex h-full min-h-[80px] flex-col justify-between gap-3">
        <div className="flex items-start justify-between gap-3">
          <span className="min-w-0 truncate text-sm font-mono font-bold text-text-primary">{status.name}</span>
          <span className={`shrink-0 rounded-full px-2 py-0.5 text-[10px] font-mono font-semibold ${
            isUp ? 'bg-success/10 text-success' : hasProbe ? 'bg-danger/10 text-danger' : 'bg-white/[0.05] text-text-tertiary'
          }`}>
            {statusText}
          </span>
        </div>
        <div className="flex items-end justify-between gap-3">
          <div className="flex items-baseline gap-2">
            <span className={`font-mono text-3xl font-black leading-none tabular-nums ${isUp ? 'text-success' : hasProbe ? 'text-danger' : 'text-text-tertiary'}`}>
              {isUp ? Math.round(status.latency) : '--'}
            </span>
            <span className="pb-0.5 text-xs font-mono text-text-tertiary">ms</span>
          </div>
          <span className="pb-0.5 text-[10px] font-mono text-text-tertiary tabular-nums">{hasProbe ? formatProbeTime(status.timestamp) : '--'}</span>
        </div>
      </div>
    </button>
  );
}

// ── Mini Circular Progress ──
function MiniRing({ pct, color, size = 48, stroke = 4 }: { pct: number; color: string; size?: number; stroke?: number }) {
  const r = (size - stroke) / 2;
  const circ = 2 * Math.PI * r;
  const off = circ * (1 - Math.min(Math.max(pct, 0), 100) / 100);
  const [animOff, setAnimOff] = useState(circ);
  useEffect(() => { const t = setTimeout(() => setAnimOff(off), 80); return () => clearTimeout(t); }, [off]);

  return (
    <svg width={size} height={size} className="transform -rotate-90 flex-shrink-0">
      <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke="oklch(0.22 0.015 255 / 35%)" strokeWidth={stroke} />
      <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke={color} strokeWidth={stroke} strokeLinecap="round"
        strokeDasharray={circ} strokeDashoffset={animOff}
        style={{ transition: 'stroke-dashoffset 0.7s cubic-bezier(0.16, 1, 0.3, 1)' }} />
    </svg>
  );
}

// ── Small Area Chart ──
function MiniChart({ data, dataKey, color, title, unit, height }: {
  data: { ts: number; value: number }[];
  dataKey: string;
  color: string;
  title: string;
  unit: string;
  height?: number;
}) {
  const { t } = useTranslation();
  if (data.length < 2) {
    return (
      <div className="glass rounded-2xl p-4 flex flex-col items-center justify-center h-[180px] text-text-tertiary text-xs font-mono">
        <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="mb-1.5 opacity-40">
          <path d="M3 3v18h18" /><path d="M7 16l4-8 4 4 4-6" />
        </svg>
        {t('detail.collecting')}
      </div>
    );
  }
  const gid = `grad-${dataKey}`;
  return (
    <div className="glass rounded-2xl p-4">
      <div className="flex items-center justify-between mb-2">
        <span className="text-[11px] font-mono font-semibold text-text-secondary uppercase tracking-[0.06em]">{title}</span>
        <span className="text-[10px] font-mono text-text-tertiary">{unit}</span>
      </div>
      <ResponsiveContainer width="100%" height={height ?? 160}>
        <AreaChart data={data} margin={{ top: 4, right: 4, left: -18, bottom: 0 }}>
          <defs>
            <linearGradient id={gid} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor={color} stopOpacity={0.3} />
              <stop offset="100%" stopColor={color} stopOpacity={0.02} />
            </linearGradient>
          </defs>
          <CartesianGrid strokeDasharray="3 3" stroke="oklch(0.28 0.018 255 / 22%)" />
          <XAxis dataKey="ts" tick={{ fontSize: 9, fill: 'oklch(0.50 0.018 255)' }}
            tickFormatter={(v) => new Date(v).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
            axisLine={false} tickLine={false} interval="preserveStartEnd" />
          <YAxis tick={{ fontSize: 9, fill: 'oklch(0.50 0.018 255)' }} axisLine={false} tickLine={false} width={36} />
          <Tooltip contentStyle={{
            background: 'oklch(0.14 0.018 255 / 94%)', border: '1px solid oklch(0.35 0.02 255 / 40%)',
            borderRadius: '10px', backdropFilter: 'blur(12px)', fontSize: '11px', fontFamily: 'var(--font-mono)',
          }} labelFormatter={(v) => new Date(v).toLocaleTimeString()} />
          <Area type="monotone" dataKey="value" stroke={color} strokeWidth={2} fill={`url(#${gid})`} dot={false} activeDot={{ r: 3, fill: color }} />
        </AreaChart>
      </ResponsiveContainer>
    </div>
  );
}

// ── Glass Target Selector ──
function TargetSelector({ targets, selectedId, nodeStatuses, onChange }: {
  targets: PublicPingTarget[];
  selectedId: number | null;
  nodeStatuses: NodePingTargetStatus[];
  onChange: (id: number) => void;
}) {
  if (targets.length === 0) return null;

  return (
    <div className="flex flex-wrap gap-2">
      {targets.map((t) => {
        const active = t.id === selectedId;
        const nodeStatus = nodeStatuses.find((s) => s.target_id === t.id);
        const hasProbe = !!nodeStatus?.timestamp;
        const isUp = !!nodeStatus?.success;
        return (
          <button
            key={t.id}
            onClick={() => onChange(t.id)}
            className={`flex items-center gap-2 px-4 py-2.5 rounded-xl border transition-all ${
              active
                ? 'border-accent/50 bg-accent/10 shadow-[0_0_16px_var(--accent-glow)]'
                : 'border-white/[0.06] bg-white/[0.03] hover:border-white/[0.12] hover:bg-white/[0.06]'
            }`}
          >
            <span className={`w-1.5 h-1.5 rounded-full ${hasProbe && isUp ? 'bg-success shadow-[0_0_6px_var(--success)]' : hasProbe ? 'bg-danger' : 'bg-text-tertiary'}`} />
            <span className={`text-xs font-mono font-semibold ${active ? 'text-accent' : 'text-text-primary'}`}>
              {t.name}
            </span>
            {hasProbe && isUp && (
              <span className="text-[10px] font-mono text-success tabular-nums">{Math.round(nodeStatus.latency)}ms</span>
            )}
          </button>
        );
      })}
    </div>
  );
}

// ── Ping Tab ──
function PingTab({
  targets, nodeStatuses, selectedId, points, sources, loading, onSelectTarget,
}: {
  targets: PublicPingTarget[];
  nodeStatuses: NodePingTargetStatus[];
  selectedId: number | null;
  points: PingChartPoint[];
  sources: string[];
  loading: boolean;
  onSelectTarget: (id: number) => void;
}) {
  const { t } = useTranslation();
  const COLORS = ['oklch(0.65 0.15 230)', 'oklch(0.74 0.15 152)', 'oklch(0.78 0.12 80)', 'oklch(0.68 0.16 320)', 'oklch(0.82 0.14 82)'];

  if (targets.length === 0) {
    return (
      <div className="glass rounded-2xl p-6 flex flex-col items-center justify-center h-[200px] text-text-tertiary text-sm font-mono">
        <svg width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="mb-3 opacity-40">
          <circle cx="12" cy="12" r="10" /><polyline points="12 6 12 12 16 14" />
        </svg>
        <p>{t('detail.noPingTargets')}</p>
        <p className="text-xs mt-1 opacity-60">{t('detail.noPingTargetsHint')}</p>
      </div>
    );
  }

  if (loading) {
    return (
      <div className="space-y-4">
        <TargetSelector targets={targets} selectedId={selectedId} nodeStatuses={nodeStatuses} onChange={onSelectTarget} />
        <div className="glass rounded-2xl p-6 flex items-center justify-center h-[280px]">
          <div className="w-8 h-8 rounded-full border-2 border-border-subtle animate-spin" style={{ borderTopColor: 'var(--accent)' }} />
        </div>
      </div>
    );
  }

  const selectedTarget = targets.find((t) => t.id === selectedId);
  const selectedStatus = nodeStatuses.find((status) => status.target_id === selectedId);
  const selectedHasProbe = !!selectedStatus?.timestamp;

  if (!points || points.length === 0) {
    return (
      <div className="space-y-4">
        <TargetSelector targets={targets} selectedId={selectedId} nodeStatuses={nodeStatuses} onChange={onSelectTarget} />
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2.5">
          {nodeStatuses.map((status) => (
            <NodePingStatusCard
              key={status.target_id}
              status={status}
              selected={selectedId === status.target_id}
              onClick={() => onSelectTarget(status.target_id)}
            />
          ))}
        </div>
        {!selectedHasProbe && (
          <div className="glass rounded-2xl p-5 text-center text-xs font-mono text-text-tertiary">
            {t('detail.noPingDataHint')}
          </div>
        )}
      </div>
    );
  }

  const chartData = points.map((p) => ({ ts: p.timestamp, ...p.values }));

  // Per-source stats
  const stats = sources.map((src) => {
    const vals = points.map((p) => p.values[src]).filter((v) => v != null && v > 0);
    if (vals.length === 0) return { src, median: 0, min: 0, max: 0, loss: 100 };
    const sorted = [...vals].sort((a, b) => a - b);
    const median = sorted[Math.floor(sorted.length / 2)];
    const totalAttempts = points.length;
    const lost = totalAttempts - vals.length;
    return {
      src, median, min: sorted[0], max: sorted[sorted.length - 1],
      loss: Math.round((lost / totalAttempts) * 100),
    };
  });

  return (
    <div className="space-y-4">
      <TargetSelector targets={targets} selectedId={selectedId} nodeStatuses={nodeStatuses} onChange={onSelectTarget} />

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2.5">
        {nodeStatuses.map((status) => (
          <NodePingStatusCard
            key={status.target_id}
            status={status}
            selected={selectedId === status.target_id}
            onClick={() => onSelectTarget(status.target_id)}
          />
        ))}
      </div>

      {/* Selected target context */}
      {selectedTarget && (
        <div className="flex items-center gap-3 text-xs font-mono text-text-secondary">
          <span className={`flex items-center gap-1.5 ${selectedTarget.status === 'up' ? 'text-success' : 'text-danger'}`}>
            <span className={`w-1.5 h-1.5 rounded-full ${selectedTarget.status === 'up' ? 'bg-success' : 'bg-danger'}`} />
            {selectedTarget.status === 'up' ? t('detail.operational') : t('detail.unreachableStatus')}
          </span>
          <span className="text-text-tertiary">{t('detail.sourceCount', { count: selectedTarget.sources.length })}</span>
        </div>
      )}

      {/* Stats cards */}
      <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3">
        {stats.map((s) => (
          <div key={s.src} className="glass rounded-xl p-3.5">
            <div className="text-[10px] font-mono font-semibold text-text-secondary uppercase tracking-wider mb-2">{s.src}</div>
            <div className="flex items-end gap-3">
              <span className="text-xl font-bold font-mono tabular-nums text-text-primary">{s.median.toFixed(1)}</span>
              <span className="text-[10px] text-text-tertiary mb-0.5">{t('detail.medLatency')}</span>
            </div>
            <div className="flex gap-3 mt-1.5 text-[10px] font-mono text-text-tertiary">
              <span>{t('detail.min')} {s.min.toFixed(0)}</span>
              <span>{t('detail.max')} {s.max.toFixed(0)}</span>
              <span className={s.loss > 0 ? 'text-danger' : 'text-success'}>{t('detail.packetLoss')} {s.loss}%</span>
            </div>
          </div>
        ))}
      </div>

      {/* Chart */}
      <div className="glass rounded-2xl p-5">
        <div className="flex items-center justify-between mb-3">
          <span className="text-[11px] font-mono font-semibold text-text-secondary uppercase tracking-[0.06em]">{t('detail.latencyHistory')}</span>
          <span className="text-[10px] font-mono text-text-tertiary">ms</span>
        </div>
        <ResponsiveContainer width="100%" height={260}>
          <AreaChart data={chartData} margin={{ top: 5, right: 5, left: -18, bottom: 0 }}>
            <CartesianGrid strokeDasharray="3 3" stroke="oklch(0.28 0.018 255 / 22%)" />
            <XAxis dataKey="ts" tick={{ fontSize: 10, fill: 'oklch(0.50 0.018 255)' }}
              axisLine={false} tickLine={false} interval="preserveStartEnd" />
            <YAxis tick={{ fontSize: 10, fill: 'oklch(0.50 0.018 255)' }} axisLine={false} tickLine={false} width={42} unit="ms" />
            <Tooltip contentStyle={{
              background: 'oklch(0.14 0.018 255 / 94%)', border: '1px solid oklch(0.35 0.02 255 / 40%)',
              borderRadius: '10px', backdropFilter: 'blur(12px)', fontSize: '11px', fontFamily: 'var(--font-mono)',
            }} />
            {sources.map((src, i) => (
              <Area key={src} type="monotone" dataKey={src} stroke={COLORS[i % COLORS.length]} strokeWidth={2}
                fill="none" dot={false} connectNulls />
            ))}
          </AreaChart>
        </ResponsiveContainer>
        <div className="flex flex-wrap items-center gap-3 mt-2">
          {sources.map((src, i) => (
            <span key={src} className="flex items-center gap-1.5 text-[10px] font-mono text-text-tertiary">
              <span className="w-2 h-2 rounded-full" style={{ background: COLORS[i % COLORS.length] }} /> {src}
            </span>
          ))}
        </div>
      </div>
    </div>
  );
}

// ── Load Charts Tab ──
function LoadChartsTab({ history }: { history: MetricSnapshot[] }) {
  const { t } = useTranslation();
  const cpuData = history.map((s) => ({ ts: s.ts, value: s.cpu }));
  const ramData = history.map((s) => ({ ts: s.ts, value: s.ram }));
  const netData = history.map((s) => ({ ts: s.ts, down: s.netDown, up: s.netUp }));

  return (
    <div className="space-y-4">
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <MiniChart data={cpuData} dataKey="cpu" color="var(--accent)" title={t('detail.cpuUsage')} unit="%" />
        <MiniChart data={ramData} dataKey="ram" color="oklch(0.74 0.15 152)" title={t('detail.memoryUsage')} unit="%" />
      </div>
      <NetworkMiniChart data={netData} />
    </div>
  );
}

function NetworkMiniChart({ data }: { data: { ts: number; down: number; up: number }[] }) {
  const { t } = useTranslation();
  if (data.length < 2) {
    return <div className="glass rounded-2xl p-4 flex flex-col items-center justify-center h-[180px] text-text-tertiary text-xs font-mono"><p className="text-sm text-text-tertiary font-mono">{t('detail.collecting')}</p>
    </div>;
  }
  return (
    <div className="glass rounded-2xl p-4">
      <div className="flex items-center justify-between mb-2">
        <span className="text-[11px] font-mono font-semibold text-text-secondary uppercase tracking-[0.06em]">{t('detail.networkTraffic')}</span>
        <span className="text-[10px] font-mono text-text-tertiary">bytes/s</span>
      </div>
      <ResponsiveContainer width="100%" height={160}>
        <AreaChart data={data} margin={{ top: 4, right: 4, left: -18, bottom: 0 }}>
          <defs>
            <linearGradient id="grad-down2" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="oklch(0.74 0.15 152)" stopOpacity={0.3} />
              <stop offset="100%" stopColor="oklch(0.74 0.15 152)" stopOpacity={0.02} />
            </linearGradient>
            <linearGradient id="grad-up2" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="var(--accent)" stopOpacity={0.3} />
              <stop offset="100%" stopColor="var(--accent)" stopOpacity={0.02} />
            </linearGradient>
          </defs>
          <CartesianGrid strokeDasharray="3 3" stroke="oklch(0.28 0.018 255 / 22%)" />
          <XAxis dataKey="ts" tick={{ fontSize: 9, fill: 'oklch(0.50 0.018 255)' }}
            tickFormatter={(v) => new Date(v).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
            axisLine={false} tickLine={false} interval="preserveStartEnd" />
          <YAxis tick={{ fontSize: 9, fill: 'oklch(0.50 0.018 255)' }} axisLine={false} tickLine={false} width={36} />
          <Tooltip contentStyle={{
            background: 'oklch(0.14 0.018 255 / 94%)', border: '1px solid oklch(0.35 0.02 255 / 40%)',
            borderRadius: '10px', backdropFilter: 'blur(12px)', fontSize: '11px', fontFamily: 'var(--font-mono)',
          }} labelFormatter={(v) => new Date(v).toLocaleTimeString()} />
          <Area type="monotone" dataKey="down" stroke="oklch(0.74 0.15 152)" strokeWidth={2} fill="url(#grad-down2)" dot={false} />
          <Area type="monotone" dataKey="up" stroke="var(--accent)" strokeWidth={2} fill="url(#grad-up2)" dot={false} />
        </AreaChart>
      </ResponsiveContainer>
      <div className="flex items-center gap-4 mt-1.5">
        <span className="flex items-center gap-1.5 text-[10px] font-mono text-text-tertiary">
          <span className="w-2 h-2 rounded-full bg-[oklch(0.74_0.15_152)]" /> {t('detail.download')}
        </span>
        <span className="flex items-center gap-1.5 text-[10px] font-mono text-text-tertiary">
          <span className="w-2 h-2 rounded-full bg-accent" /> {t('detail.upload')}
        </span>
      </div>
    </div>
  );
}

// ===================== MAIN COMPONENT =====================

export function NodeDetail({ node, history, onClose }: NodeDetailProps) {
  const { t } = useTranslation();
  const { token } = getConfig();
  const { stats } = node;
  const [tab, setTab] = useState<'load' | 'ping'>('load');
  const overlayRef = useRef<HTMLDivElement>(null);

  // Ping state
  const [pingTargets, setPingTargets] = useState<PublicPingTarget[]>([]);
  const [nodePingStatuses, setNodePingStatuses] = useState<NodePingTargetStatus[]>([]);
  const [selectedPingId, setSelectedPingId] = useState<number | null>(null);
  const [pingData, setPingData] = useState<PingChartResponse | null>(null);
  const [pingLoading, setPingLoading] = useState(false);

  // Lock body scroll
  useEffect(() => {
    document.body.style.overflow = 'hidden';
    return () => { document.body.style.overflow = ''; };
  }, []);

  // Fetch available ping targets
  useEffect(() => {
    if (!token) return;
    fetchPingTargets(token)
      .then((targets) => {
        setPingTargets(targets);
        if (targets.length > 0 && selectedPingId === null) {
          setSelectedPingId(targets[0].id);
        }
      })
      .catch(() => {});
  }, [token]);

  // Fetch ping chart when target changes
  useEffect(() => {
    if (!token || selectedPingId === null) return;
    setPingLoading(true);
    fetchPingChart(token, selectedPingId, node.id)
      .then(setPingData)
      .catch(() => {})
      .finally(() => setPingLoading(false));
  }, [token, selectedPingId, node.id]);

  useEffect(() => {
    if (!token || !node.id) return;
    let cancelled = false;

    const load = () => {
      fetchNodePingStatus(token, node.id)
        .then((statuses) => {
          if (!cancelled) setNodePingStatuses(statuses);
        })
        .catch(() => {
          if (!cancelled) setNodePingStatuses([]);
        });
    };

    load();
    const timer = window.setInterval(load, 5000);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [token, node.id]);

  // Escape key
  useEffect(() => {
    const handler = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose(); };
    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
  }, [onClose]);

  const handleOverlayClick = (e: React.MouseEvent) => {
    if (e.target === overlayRef.current) onClose();
  };

  const pingSources = pingData?.points?.[0]
    ? Object.keys(pingData.points[0].values ?? {})
    : [];

  const netDownSpeed = stats ? formatNetSpeed(stats.network.down) : '--';
  const netUpSpeed = stats ? formatNetSpeed(stats.network.up) : '--';

  return (
    <div ref={overlayRef} onClick={handleOverlayClick}
      className="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto py-6 sm:py-10 px-3 sm:px-4"
      style={{ background: 'oklch(0 0 0 / 65%)', backdropFilter: 'blur(6px)', WebkitBackdropFilter: 'blur(6px)' }}>
      <div className="glass-strong rounded-3xl w-full max-w-[960px] animate-scaleIn" onClick={(e) => e.stopPropagation()}>
        {/* Close + Title bar */}
        <div className="flex items-center justify-between px-5 sm:px-8 py-4 border-b border-white/[0.06]">
          <div className="flex items-center gap-3 min-w-0">
            <div className={`w-2.5 h-2.5 rounded-full flex-shrink-0 ${node.status === 'online' ? 'bg-success shadow-[0_0_8px_var(--success)]' : 'bg-danger'}`} />
            <h2 className="text-lg sm:text-xl font-bold font-mono text-text-primary truncate">{node.name}</h2>
            <span className="text-xs text-text-tertiary font-mono hidden sm:inline truncate">{node.ipv4}</span>
          </div>
          <button onClick={onClose}
            className="w-8 h-8 flex items-center justify-center rounded-xl bg-white/[0.06] border border-white/[0.08] text-text-tertiary hover:text-text-primary hover:bg-white/[0.12] transition-all flex-shrink-0 ml-3">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
              <line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" />
            </svg>
          </button>
        </div>

        <div className="p-5 sm:p-8 space-y-6">
          {/* ── TOP 3-COLUMN GRID ── */}
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4 sm:gap-5">
            {/* Left: System / Instance Info */}
            <div className="glass rounded-2xl p-4 sm:p-5 space-y-4">
              <h3 className="text-xs font-display font-semibold text-accent/70 uppercase tracking-[0.12em]">{t('detail.systemInfo')}</h3>
              <div className="space-y-2.5">
                <InfoRow label="Status" value={node.status} mono>
                  <span className={`inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-mono font-semibold ${node.status === 'online' ? 'bg-success/10 text-success' : 'bg-danger/10 text-danger'}`}>
                    <span className={`w-1.5 h-1.5 rounded-full ${node.status === 'online' ? 'bg-success' : 'bg-danger'}`} />
                    {node.status === 'online' ? t('detail.online') : t('detail.offline')}
                  </span>
                </InfoRow>
                <InfoRow label="Hostname" value={node.ipv4 || '--'} />
                <InfoRow label="OS" value={node.os || '--'} />
                <InfoRow label="Architecture" value={node.arch || '--'} />
                <InfoRow label="Region" value={[node.country, node.region].filter(Boolean).join(' / ') || '--'} />
                <InfoRow label="Group" value={node.group || '--'} />
                {node.tags && <InfoRow label="Tags" value={node.tags} />}
              </div>
            </div>

            {/* Center: Resources */}
            <div className="glass rounded-2xl p-4 sm:p-5 space-y-4">
              <h3 className="text-xs font-display font-semibold text-accent/70 uppercase tracking-[0.12em]">{t('detail.resources')}</h3>
              {stats ? (
                <div className="space-y-3.5">
                  <ResourceRow label="CPU" pct={stats.cpu.usage} color="var(--accent)" detail={`${stats.cpu.usage.toFixed(1)}%`} />
                  <ResourceRow label="Memory" pct={stats.ram.used_percent} color="oklch(0.74 0.15 152)"
                    detail={stats.ram.total > 0 ? `${formatBytes(stats.ram.used)} / ${formatBytes(stats.ram.total)}` : `${stats.ram.used_percent.toFixed(1)}%`} />
                  <ResourceRow label="Disk" pct={stats.disk.used_percent} color="oklch(0.78 0.12 80)"
                    detail={stats.disk.total > 0 ? `${formatBytes(stats.disk.used)} / ${formatBytes(stats.disk.total)}` : `${stats.disk.used_percent.toFixed(1)}%`} />
                  <div className="space-y-1">
                    <span className="text-[11px] font-mono font-semibold text-text-secondary uppercase tracking-[0.06em]">{t('detail.loadAvg')}</span>
                    <div className="grid grid-cols-3 gap-2 text-center">
                      <LoadChip label="1m" value={stats.load.load1} />
                      <LoadChip label="5m" value={stats.load.load5} />
                      <LoadChip label="15m" value={stats.load.load15} />
                    </div>
                  </div>
                  <InfoRow label="Uptime" value={formatUptime(node.uptime)} />
                </div>
              ) : (
                <p className="text-sm text-text-tertiary font-mono">{t('detail.noMetrics')}</p>
              )}
            </div>

            {/* Right: Network */}
            <div className="glass rounded-2xl p-4 sm:p-5 space-y-4">
              <h3 className="text-xs font-display font-semibold text-accent/70 uppercase tracking-[0.12em]">{t('detail.network')}</h3>
              {stats ? (
                <div className="space-y-4">
                  <div className="space-y-3">
                    <div className="flex items-center gap-3">
                      <div className="w-10 h-10 rounded-full bg-success/10 flex items-center justify-center flex-shrink-0">
                        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--success)" strokeWidth="2" strokeLinecap="round"><path d="M12 19V5" /><polyline points="5 12 12 5 19 12" /></svg>
                      </div>
                      <div>
                        <div className="text-xs text-text-tertiary uppercase tracking-wider font-mono">{t('detail.download')}</div>
                        <div className="text-sm font-bold font-mono tabular-nums text-text-primary">{netDownSpeed}</div>
                      </div>
                    </div>
                    <div className="flex items-center gap-3">
                      <div className="w-10 h-10 rounded-full bg-accent/10 flex items-center justify-center flex-shrink-0">
                        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" strokeWidth="2" strokeLinecap="round"><path d="M12 5v14" /><polyline points="19 12 12 19 5 12" /></svg>
                      </div>
                      <div>
                        <div className="text-xs text-text-tertiary uppercase tracking-wider font-mono">{t('detail.upload')}</div>
                        <div className="text-sm font-bold font-mono tabular-nums text-text-primary">{netUpSpeed}</div>
                      </div>
                    </div>
                  </div>
                  <div className="pt-3 border-t border-white/[0.06]">
                    <InfoRow label="Total Down" value={`${formatBytes(stats.network.down)} (latest)`} />
                    <InfoRow label="Total Up" value={`${formatBytes(stats.network.up)} (latest)`} />
                    <InfoRow label="Last Updated" value={stats.updated_at ? new Date(stats.updated_at).toLocaleString() : '--'} />
                  </div>
                </div>
              ) : (
                <p className="text-sm text-text-tertiary font-mono">{t('detail.noNetwork')}</p>
              )}
            </div>
          </div>

          {/* ── TABS ── */}
          <div>
            <div className="flex gap-1 mb-4 p-1 rounded-xl bg-white/[0.03] border border-white/[0.06] w-fit">
              {(['load', 'ping'] as const).map((t) => (
                <button key={t} onClick={() => setTab(t)}
                  className={`px-4 py-1.5 rounded-lg text-xs font-mono font-semibold uppercase tracking-[0.08em] transition-all ${
                    tab === t ? 'bg-accent/20 text-accent shadow-[0_0_10px_var(--accent-glow)]' : 'text-text-tertiary hover:text-text-secondary'
                  }`}>
                  {t === 'load' ? 'Load' : 'Ping'}
                </button>
              ))}
            </div>

            {tab === 'load' && <LoadChartsTab history={history} />}
            {tab === 'ping' && (
              <PingTab
                targets={pingTargets}
                nodeStatuses={nodePingStatuses}
                selectedId={selectedPingId}
                points={pingData?.points ?? []}
                sources={pingSources}
                loading={pingLoading}
                onSelectTarget={setSelectedPingId}
              />
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

// ── Helpers ──

function InfoRow({ label, value, mono, children }: { label: string; value?: string; mono?: boolean; children?: React.ReactNode }) {
  return (
    <div className="flex items-center justify-between gap-2">
      <span className="text-[11px] text-text-tertiary font-mono uppercase tracking-[0.06em] flex-shrink-0">{label}</span>
      {children ?? <span className={`text-xs text-text-primary truncate text-right ${mono ? 'font-mono' : ''}`}>{value}</span>}
    </div>
  );
}

function ResourceRow({ label, pct, color, detail }: { label: string; pct: number; color: string; detail: string }) {
  const barColor = pct > 90 ? 'var(--danger)' : pct > 75 ? 'var(--warning)' : color;
  return (
    <div className="space-y-1.5">
      <div className="flex items-center justify-between">
        <span className="text-[11px] font-mono font-semibold text-text-secondary uppercase tracking-[0.06em]">{label}</span>
        <span className="text-[11px] font-mono text-text-primary tabular-nums">{detail}</span>
      </div>
      <div className="flex items-center gap-3">
        <div className="flex-1 h-1.5 rounded-full bg-white/[0.06] border border-white/[0.05] overflow-hidden">
          <div className="h-full rounded-full transition-all duration-500 ease-out"
            style={{ width: `${Math.min(pct, 100)}%`, background: barColor }} />
        </div>
        <span className="text-[10px] font-mono font-bold tabular-nums w-8 text-right" style={{ color: barColor }}>
          {Math.round(pct)}%
        </span>
      </div>
    </div>
  );
}

function LoadChip({ label, value }: { label: string; value: number }) {
  const pct = Math.min((value / 8) * 100, 100);
  return (
    <div className="flex flex-col items-center gap-1 p-2 rounded-xl bg-white/[0.03] border border-white/[0.05]">
      <span className="text-[9px] text-text-tertiary uppercase font-mono font-semibold">{label}</span>
      <div className="w-full h-1 rounded-full bg-white/[0.06] overflow-hidden">
        <div className="h-full rounded-full bg-accent/50 transition-all duration-500" style={{ width: `${pct}%` }} />
      </div>
      <span className="text-xs font-mono font-bold text-text-primary tabular-nums">{value.toFixed(2)}</span>
    </div>
  );
}