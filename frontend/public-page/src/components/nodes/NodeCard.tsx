import { useTranslation } from 'react-i18next';
import type { NodeWithStatus } from '../../types/komari';
import { RegionFlag } from '../ui/RegionFlag';
import { formatUptime } from '../../lib/utils';

interface NodeCardProps {
  node: NodeWithStatus;
  onClick: (node: NodeWithStatus) => void;
}

function formatNetSpeed(bytes: number): string {
  if (bytes < 1024) return `${bytes.toFixed(0)} B/s`;
  if (bytes < 1048576) return `${(bytes / 1024).toFixed(1)} KB/s`;
  if (bytes < 1073741824) return `${(bytes / 1048576).toFixed(1)} MB/s`;
  return `${(bytes / 1073741824).toFixed(2)} GB/s`;
}

function formatRelativeTime(value: string | undefined, language: string): string {
  if (!value) return '--';
  const time = new Date(value).getTime();
  if (Number.isNaN(time)) return '--';

  const diff = Math.max(0, Date.now() - time);
  const seconds = Math.floor(diff / 1000);
  const isZh = language.toLowerCase().startsWith('zh');

  if (seconds < 60) return isZh ? `${seconds}s 前` : `${seconds}s ago`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return isZh ? `${minutes}m 前` : `${minutes}m ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return isZh ? `${hours}h 前` : `${hours}h ago`;
  const days = Math.floor(hours / 24);
  return isZh ? `${days}d 前` : `${days}d ago`;
}

function clampPct(pct: number): number {
  return Math.min(Math.max(pct, 0), 100);
}

function RegionText({ node }: { node: NodeWithStatus }) {
  const label = node.region || node.country;
  if (!label) return null;

  return (
    <span className="absolute right-4 top-4 rounded-full border border-slate-800/50 bg-slate-950/40 px-2 py-1 font-mono text-[10px] font-medium uppercase leading-none tracking-wider text-slate-500 shadow-sm">
      {label}
    </span>
  );
}

function StatusPill({ status, label }: { status: NodeWithStatus['status']; label: string }) {
  const online = status === 'online';

  return (
    <span className={`inline-flex items-center gap-1.5 rounded-full border px-2 py-1 font-mono text-[10px] font-medium uppercase leading-none tracking-wider
      ${online
        ? 'border-success/25 bg-success-bg text-success'
        : 'border-danger/25 bg-danger-bg text-danger'
      }`}
    >
      <span className={`h-1.5 w-1.5 rounded-full ${online ? 'bg-success shadow-[0_0_8px_var(--success)]' : 'bg-danger'}`} />
      {label}
    </span>
  );
}

function MetricBar({ label, pct, color }: { label: string; pct: number; color: string }) {
  const clamped = clampPct(pct);

  return (
    <div>
      <div className="mb-2 flex items-center justify-between gap-4 font-mono text-xs font-medium uppercase leading-none tracking-wider">
        <span className="text-slate-500">{label}</span>
        <span className="tabular-nums" style={{ color }}>{Math.round(clamped)}%</span>
      </div>
      <div className="h-[3px] overflow-hidden rounded-full bg-slate-900/70">
        <div
          className="h-full rounded-full transition-all duration-700 ease-out"
          style={{ width: `${clamped}%`, background: color, boxShadow: `0 0 10px ${color}` }}
        />
      </div>
    </div>
  );
}

function FlowChip({ children }: { children: React.ReactNode }) {
  return (
    <span className="inline-flex min-w-0 flex-1 items-center justify-center rounded-lg border border-slate-800/50 bg-slate-950/40 px-3 py-2 font-mono text-[11px] font-medium leading-none text-slate-400 tabular-nums">
      {children}
    </span>
  );
}

export function NodeCard({ node, onClick }: NodeCardProps) {
  const { t, i18n } = useTranslation();
  const { stats } = node;

  const cpu = stats?.cpu.usage ?? 0;
  const ramPct = stats?.ram.used_percent ?? 0;
  const diskPct = stats?.disk.used_percent ?? 0;
  const netDown = stats ? formatNetSpeed(stats.network.down) : '--';
  const netUp = stats ? formatNetSpeed(stats.network.up) : '--';
  const hasLatency = typeof node.latest_rtt === 'number' && node.latest_rtt > 0;
  const latencyText = hasLatency ? `${Math.round(node.latest_rtt!)} ms` : '';
  const osLine = [node.os, node.arch].filter(Boolean).join(' / ') || node.ipv4 || '--';
  const staleText = formatRelativeTime(stats?.updated_at, i18n.language) !== '--'
    ? formatRelativeTime(stats?.updated_at, i18n.language)
    : formatUptime(node.uptime);
  const platformLabel = node.group || node.tags?.split(',')[0]?.trim() || 'bare metal';

  return (
    <div
      className="card-enter group relative w-full min-w-0 cursor-pointer overflow-hidden rounded-2xl border border-slate-900/70 bg-black/[0.74]
        shadow-[0_18px_44px_rgba(0,0,0,0.20)] transition-all duration-300
        hover:-translate-y-0.5 hover:border-slate-700/70 hover:shadow-[0_22px_52px_rgba(0,0,0,0.32)]"
      onClick={() => onClick(node)}
      role="button"
      tabIndex={0}
      onKeyDown={(e) => { if (e.key === 'Enter' || e.key === ' ') onClick(node); }}
    >
      <div className="pointer-events-none absolute inset-x-6 top-0 h-px bg-accent/35 opacity-70" />
      <div className="relative z-[1] p-5 sm:p-6">
        <RegionText node={node} />

        <div className="mb-8 flex min-w-0 items-start gap-3 pr-14">
          <div className="flex shrink-0 items-center gap-2 pt-0.5">
            <StatusPill status={node.status} label={t(`detail.${node.status}`)} />
            <RegionFlag country={node.country} region={node.region} className="h-6 min-w-7 rounded-full text-sm opacity-90" />
          </div>
          <div className="min-w-0 flex-1">
            <div className="truncate font-mono text-base font-semibold leading-tight tracking-tight text-text-primary">
              {node.name}
            </div>
            <div className="mt-1.5 truncate font-mono text-[11px] leading-none tracking-wider text-slate-500">
              {osLine}
            </div>
          </div>
        </div>

        <div className="mb-6 space-y-5">
          <MetricBar label="CPU" pct={cpu} color="var(--bar-cpu)" />
          <MetricBar label="MEM" pct={ramPct} color="oklch(0.72 0.15 292)" />
          <MetricBar label="DISK" pct={diskPct} color="var(--bar-disk)" />
        </div>

        <div className={`grid gap-2 border-t border-slate-900/70 pt-4 ${hasLatency ? 'grid-cols-3' : 'grid-cols-2'}`}>
          <FlowChip><span className="mr-1.5 text-slate-500">↓</span>{netDown}</FlowChip>
          <FlowChip><span className="mr-1.5 text-slate-500">↑</span>{netUp}</FlowChip>
          {hasLatency && (
            <FlowChip><span className="mr-1.5 text-slate-500">↔</span>{t('card.latency')} {latencyText}</FlowChip>
          )}
        </div>

        <div className="mt-4 flex items-center justify-between gap-3 font-mono text-[10px] font-medium leading-none text-slate-500">
          <span className="truncate rounded-full border border-slate-800/50 bg-slate-950/40 px-2 py-1.5 lowercase">
            {platformLabel}
          </span>
          <span className="shrink-0 rounded-full border border-slate-800/50 bg-slate-950/40 px-2 py-1.5 tabular-nums">
            {staleText}
          </span>
        </div>
      </div>
    </div>
  );
}
