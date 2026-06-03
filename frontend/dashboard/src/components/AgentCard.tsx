import type { MouseEvent, ReactNode } from 'react';
import { useNavigate } from 'react-router-dom';
import StatusBadge from './StatusBadge';
import CountryFlag from './CountryFlag';
import { IconCPU, IconMemory, IconDisk, IconNetwork, IconClock } from './Icons';
import { useI18n } from '../i18n/I18nContext';
import { formatBytes, formatUptime } from '../utils/format';
import type { Agent } from '../types';

export type CardLayout = 'default' | 'compact' | 'detailed' | 'minimal';

interface Props {
  agent: Agent;
  layout?: CardLayout;
  visibleMetrics?: Set<string>;
}

const DEFAULT_VISIBLE = new Set(['cpu', 'memory', 'disk', 'network']);

export default function AgentCard({ agent, layout = 'default', visibleMetrics = DEFAULT_VISIBLE }: Props) {
  const navigate = useNavigate();
  const { t } = useI18n();
  const tags = (agent.tags || '').split(',').filter(Boolean);
  const groupName = agent.group_name || t('agent.uncategorized');

  const showMetric = (key: string) => visibleMetrics.has(key);
  const showResourceMetric = showMetric('cpu') || showMetric('memory') || showMetric('disk');

  const handleClick = () => navigate(`/agent/${agent.id}`);
  const handleViewClick = (event: MouseEvent<HTMLButtonElement>) => {
    event.stopPropagation();
    handleClick();
  };

  if (layout === 'minimal') {
    return (
      <div onClick={handleClick} className="flex items-center gap-3 px-4 py-3 bg-gray-900 border border-gray-800 rounded-lg hover:border-gray-700 cursor-pointer transition-all group">
        <div className={`w-2 h-2 rounded-full shrink-0 ${agent.status === 'online' ? 'bg-emerald-400 animate-pulse' : agent.status === 'error' ? 'bg-red-400' : 'bg-gray-600'}`} />
        <div className="flex-1 min-w-0">
          <div className="text-sm font-medium text-white truncate">{agent.name}</div>
          <div className="text-xs text-gray-500 truncate">{agent.hostname}</div>
        </div>
        <StatusBadge status={agent.status} />
      </div>
    );
  }

  if (layout === 'compact') {
    return (
      <div onClick={handleClick} className="card hover:border-gray-700 cursor-pointer transition-all hover:shadow-lg group py-3 px-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex min-w-0 items-center gap-3">
            <div className={`w-2.5 h-2.5 rounded-full shrink-0 ${agent.status === 'online' ? 'bg-emerald-400 animate-pulse' : agent.status === 'error' ? 'bg-red-400' : 'bg-gray-600'}`} />
            <div className="min-w-0">
              <div className="text-sm font-semibold text-white truncate">{agent.name}</div>
              <div className="flex items-center gap-2 text-xs text-gray-500">
                <span className="truncate">{agent.hostname}</span>
                {agent.country && <CountryFlag country={agent.country} size={14} />}
              </div>
            </div>
          </div>
          <div className="flex shrink-0 items-center justify-between gap-3 sm:justify-start">
            {showResourceMetric && (
              <div className="w-28 space-y-1.5">
                {showMetric('cpu') && <NeonMetricLine label={t('agent.cpu')} value={agent.cpu_percent} dense />}
                {showMetric('memory') && <NeonMetricLine label={t('agent.ram_short')} value={agent.memory_percent} dense />}
                {showMetric('disk') && <NeonMetricLine label={t('agent.disk')} value={agent.disk_percent} dense />}
                {showMetric('network') && <LatencyBeacon latency={agent.network?.latency_ms} dense />}
              </div>
            )}
            <StatusBadge status={agent.status} />
          </div>
        </div>
      </div>
    );
  }

  if (layout === 'detailed') {
    return (
      <div onClick={handleClick} className="card min-w-0 hover:border-gray-700 cursor-pointer transition-all hover:shadow-lg hover:shadow-primary-500/5 group">
        {/* Header */}
        <div className="flex items-start justify-between mb-3">
          <div className="flex-1 min-w-0">
            <div className="flex items-center gap-2">
              <h3 className="font-semibold text-white group-hover:text-primary-400 transition-colors truncate">
                {agent.name}
              </h3>
              {agent.country && <CountryFlag country={agent.country} size={16} />}
            </div>
            <p className="text-xs text-gray-500 mt-0.5">{agent.hostname}</p>
            <p className="text-xs text-gray-600 mt-0.5">{agent.ip || '-'} · {agent.os} {agent.arch}</p>
          </div>
          <StatusBadge status={agent.status} />
        </div>

        {/* Tags */}
        <div className="flex flex-wrap gap-1 mb-3">
          <span className="px-1.5 py-0.5 text-xs rounded bg-primary-500/20 text-primary-400">
            {groupName}
          </span>
          {tags.slice(0, 4).map((t) => (
            <span key={t} className="px-1.5 py-0.5 text-xs rounded bg-gray-700/50 text-gray-400">
              {t.trim()}
            </span>
          ))}
        </div>

        {/* Resource bars */}
        <div className="space-y-2">
          {showMetric('cpu') && <NeonMetricLine label={t('agent.cpu')} value={agent.cpu_percent} icon={<IconCPU size={13} />} />}
          {showMetric('memory') && <NeonMetricLine label={t('agent.memory')} value={agent.memory_percent} icon={<IconMemory size={13} />} />}
          {showMetric('disk') && <NeonMetricLine label={t('agent.disk')} value={agent.disk_percent} icon={<IconDisk size={13} />} />}
          {showMetric('network') && (
            <div className="rounded-lg border border-white/[0.04] bg-black/10 px-3 py-2">
              <div className="mb-1.5 flex items-center justify-between gap-3">
                <div className="flex items-center gap-2 text-[10px] font-semibold uppercase tracking-[0.22em] text-violet-300">
                  <IconNetwork size={13} />
                  {t('agent.network')}
                </div>
                <LatencyBeacon latency={agent.network?.latency_ms} />
              </div>
              <div className="grid grid-cols-2 gap-2 text-xs text-gray-500">
                <span className="truncate">{t('agent.network_rx')}: {formatBytes(agent.network_rx)}/s</span>
                <span className="truncate">{t('agent.network_tx')}: {formatBytes(agent.network_tx)}/s</span>
              </div>
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="mt-3 flex flex-col gap-2 border-t border-gray-800 pt-3 text-xs text-gray-500 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-1.5">
            <IconClock size={12} />
            <span>{t('agent.uptime')}: {formatUptime(agent.uptime)}</span>
          </div>
          <div className="flex flex-wrap items-center gap-3">
            <span>{t('agent.load')}: {agent.load_1.toFixed(2)}</span>
            {agent.region && <span>{agent.region}</span>}
            <button onClick={handleViewClick} className="text-primary-400 hover:text-primary-300 transition-colors">
              {t('agent.view_details')}
            </button>
          </div>
        </div>
      </div>
    );
  }

  // Default layout
  return (
    <div onClick={handleClick} className="card min-w-0 hover:border-gray-700 cursor-pointer transition-all hover:shadow-lg hover:shadow-primary-500/5 group">
      <div className="flex items-start justify-between mb-3">
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-2">
            <h3 className="font-semibold text-white group-hover:text-primary-400 transition-colors truncate">
              {agent.name}
            </h3>
            {agent.country && <CountryFlag country={agent.country} size={14} />}
          </div>
          <p className="text-xs text-gray-500 mt-0.5 truncate">{agent.hostname}</p>
        </div>
        <StatusBadge status={agent.status} />
      </div>

      {/* Tags & Group */}
      <div className="flex flex-wrap gap-1 mb-3">
        <span className="px-1.5 py-0.5 text-xs rounded bg-primary-500/20 text-primary-400">
          {groupName}
        </span>
        {tags.slice(0, 3).map((t) => (
          <span key={t} className="px-1.5 py-0.5 text-xs rounded bg-gray-700/50 text-gray-400">
            {t.trim()}
          </span>
        ))}
        {tags.length > 3 && (
          <span className="px-1.5 py-0.5 text-xs text-gray-600">+{tags.length - 3}</span>
        )}
      </div>

      <div className="space-y-2">
        {showMetric('cpu') && <NeonMetricLine label={t('agent.cpu')} value={agent.cpu_percent} icon={<IconCPU size={13} />} />}
        {showMetric('memory') && <NeonMetricLine label={t('agent.memory')} value={agent.memory_percent} icon={<IconMemory size={13} />} />}
        {showMetric('disk') && <NeonMetricLine label={t('agent.disk')} value={agent.disk_percent} icon={<IconDisk size={13} />} />}
        {showMetric('network') && (
          <div className={`${showResourceMetric ? 'pt-1' : ''} text-xs text-gray-500`}>
            <div className="mb-1 flex items-center justify-between gap-3 uppercase tracking-[0.22em] text-[10px] text-gray-600">
              <span>{t('agent.network')}</span>
              <LatencyBeacon latency={agent.network?.latency_ms} />
            </div>
            <div className="grid grid-cols-2 gap-2 text-gray-400">
              <div className="truncate">{t('agent.network_rx')}: {formatBytes(agent.network_rx)}/s</div>
              <div className="truncate">{t('agent.network_tx')}: {formatBytes(agent.network_tx)}/s</div>
            </div>
          </div>
        )}
      </div>

      <div className="mt-3 flex flex-col gap-1 border-t border-gray-800 pt-3 text-xs text-gray-500 sm:flex-row sm:justify-between">
        <span>{agent.os} / {agent.arch}</span>
        <span>{t('agent.uptime')}: {formatUptime(agent.uptime)}</span>
      </div>
      <div className="mt-2 flex items-center justify-between text-xs text-gray-500">
        <span>{t('agent.load')}: {agent.load_1.toFixed(2)}</span>
        <button onClick={handleViewClick} className="text-primary-400 hover:text-primary-300 transition-colors">
          {t('agent.view_details')}
        </button>
      </div>
    </div>
  );
}

function LatencyBeacon({ latency, dense = false }: { latency?: number; dense?: boolean }) {
  if (latency == null) {
    return (
      <span className={`flex items-center gap-1.5 font-mono ${dense ? 'text-[9px]' : 'text-[10px]'} uppercase tracking-[0.18em] text-gray-600`}>
        <span className="h-1.5 w-1.5 rounded-full bg-gray-700 shadow-[0_0_8px_rgba(75,85,99,0.55)]" />
        LAT: --ms
      </span>
    );
  }

  const tone = getLatencyTone(latency);

  return (
    <span className={`flex items-center gap-1.5 font-mono ${dense ? 'text-[9px]' : 'text-[10px]'} uppercase tracking-[0.18em] text-gray-300 tabular-nums`}>
      <span
        className="h-1.5 w-1.5 shrink-0 rounded-full"
        style={{ background: tone.color, boxShadow: `0 0 8px ${tone.color}` }}
      />
      LAT: {latency.toFixed(0)}ms
    </span>
  );
}

function getLatencyTone(latency: number) {
  if (latency < 30) {
    return { color: '#00f2ff' };
  }
  if (latency < 100) {
    return { color: '#ffb300' };
  }
  return { color: '#ff0077' };
}

function NeonMetricLine({ label, value, icon, dense = false }: { label: string; value: number; icon?: ReactNode; dense?: boolean }) {
  const pct = Math.max(0, Math.min(value, 100));
  const tone = getNeonTone(pct);

  return (
    <div className="group/metric">
      <div className={`${dense ? 'mb-0.5 text-[9px] tracking-[0.16em]' : 'mb-1 text-[10px] tracking-[0.22em]'} flex items-center justify-between gap-3 uppercase`}>
        <span className={`flex items-center gap-1.5 font-semibold ${tone.text}`}>
          {icon}
          {label}
        </span>
        <span className={`font-mono ${dense ? 'text-[10px]' : 'text-[11px]'} text-gray-300 tabular-nums`}>{value.toFixed(1)}%</span>
      </div>
      <div className={`${dense ? 'h-[2px]' : 'h-[3px]'} overflow-hidden rounded-full bg-gray-950/80 shadow-[inset_0_0_8px_rgba(15,23,42,0.95)] ring-1 ring-white/5`}>
        <div
          className="h-full rounded-full transition-all duration-700 ease-out group-hover/metric:brightness-125"
          style={{
            width: `${pct}%`,
            background: tone.background,
            boxShadow: tone.shadow,
          }}
        />
      </div>
    </div>
  );
}

function getNeonTone(value: number) {
  if (value >= 85) {
    return {
      text: 'text-fuchsia-300',
      background: 'linear-gradient(90deg, #ef4444 0%, #ff2bd6 100%)',
      shadow: '0 0 5px rgba(244,63,94,0.95), 0 0 14px rgba(217,70,239,0.75)',
    };
  }

  if (value >= 65) {
    return {
      text: 'text-amber-300',
      background: 'linear-gradient(90deg, #f59e0b 0%, #f97316 100%)',
      shadow: '0 0 5px rgba(245,158,11,0.9), 0 0 12px rgba(249,115,22,0.65)',
    };
  }

  return {
    text: 'text-cyan-300',
    background: 'linear-gradient(90deg, #22d3ee 0%, #34d399 100%)',
    shadow: '0 0 5px rgba(34,211,238,0.85), 0 0 12px rgba(16,185,129,0.65)',
  };
}

