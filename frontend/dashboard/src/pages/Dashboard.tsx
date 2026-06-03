import { useEffect, useState, useCallback, useMemo } from 'react';
import { getAgents } from '../services/api';
import { useServerStore } from '../store/useServerStore';
import { useI18n } from '../i18n/I18nContext';
import AgentCard from '../components/AgentCard';
import { IconSearch, IconX, IconEye, IconEyeOff, IconServer } from '../components/Icons';
import type { Agent } from '../types';
import type { CardLayout as LayoutType } from '../components/AgentCard';

interface MetricToggle {
  cpu: boolean;
  memory: boolean;
  disk: boolean;
  network: boolean;
}

// Persist metric visibility
const METRIC_KEY = 'yumi_card_metrics';
const LAYOUT_KEY = 'yumi_card_layout';

function loadMetricPrefs(): MetricToggle {
  try {
    const s = localStorage.getItem(METRIC_KEY);
    if (s) return JSON.parse(s);
  } catch {}
  return { cpu: true, memory: true, disk: true, network: true };
}

function saveMetricPrefs(prefs: MetricToggle) {
  localStorage.setItem(METRIC_KEY, JSON.stringify(prefs));
}

function loadLayoutPref(): LayoutType {
  return (localStorage.getItem(LAYOUT_KEY) as LayoutType) || 'default';
}

function saveLayoutPref(layout: LayoutType) {
  localStorage.setItem(LAYOUT_KEY, layout);
}

function toVisibleSet(m: MetricToggle): Set<string> {
  const s = new Set<string>();
  if (m.cpu) s.add('cpu');
  if (m.memory) s.add('memory');
  if (m.disk) s.add('disk');
  if (m.network) s.add('network');
  return s;
}

export default function Dashboard() {
  const { t } = useI18n();
  const [agents, setAgents] = useState<Agent[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [search, setSearch] = useState('');
  const [groupFilter, setGroupFilter] = useState('');
  const [statusFilter, setStatusFilter] = useState<'all' | 'online' | 'offline'>('all');
  const [tagFilter, setTagFilter] = useState('');
  const [lastUpdate, setLastUpdate] = useState<Date | null>(null);
  const [layout, setLayout] = useState<LayoutType>(loadLayoutPref);
  const [metricsPref, setMetricsPref] = useState<MetricToggle>(loadMetricPrefs);
  const [showSettings, setShowSettings] = useState(false);
  const current = useServerStore((s) => s.current);

  const fetchAgents = useCallback(async () => {
    try {
      const data = await getAgents();
      setAgents(data);
      setError('');
      setLastUpdate(new Date());
    } catch {
      setError(t('dashboard.server_unresponsive'));
    } finally {
      setLoading(false);
    }
  }, [t]);

  // Initial fetch when server changes
  useEffect(() => {
    setLoading(true);
    setAgents([]);
    fetchAgents();
  }, [current?.url, fetchAgents]);

  // Force-refresh agent data every 5 seconds.
  useEffect(() => {
    const interval = setInterval(fetchAgents, 5000);
    return () => clearInterval(interval);
  }, [fetchAgents]);

  const toggleMetric = (key: keyof MetricToggle) => {
    const next = { ...metricsPref, [key]: !metricsPref[key] };
    setMetricsPref(next);
    saveMetricPrefs(next);
  };

  const handleLayoutChange = (l: LayoutType) => {
    setLayout(l);
    saveLayoutPref(l);
  };

  const groups = useMemo(
    () => [...new Set(agents.map((a) => a.group_name).filter(Boolean))].sort(),
    [agents]
  );

  const allTags = useMemo(
    () => [...new Set(agents.flatMap((a) => (a.tags || '').split(',').map((t) => t.trim()).filter(Boolean)))].sort(),
    [agents]
  );

  const filtered = agents.filter((a) => {
    if (statusFilter !== 'all' && a.status !== statusFilter) return false;
    if (groupFilter && a.group_name !== groupFilter) return false;
    if (tagFilter) {
      const agentTags = (a.tags || '').split(',').map((t) => t.trim());
      if (!agentTags.includes(tagFilter)) return false;
    }
    if (search) {
      const q = search.toLowerCase();
      if (
        !(a.name || '').toLowerCase().includes(q) &&
        !(a.hostname || '').toLowerCase().includes(q) &&
        !(a.tags || '').toLowerCase().includes(q) &&
        !(a.uuid || '').toLowerCase().includes(q) &&
        !(a.country || '').toLowerCase().includes(q) &&
        !(a.region || '').toLowerCase().includes(q) &&
        !(a.os || '').toLowerCase().includes(q)
      ) {
        return false;
      }
    }
    return true;
  });

  const onlineCount = agents.filter((a) => a.status === 'online').length;
  const offlineCount = agents.length - onlineCount;

  const visibleSet = toVisibleSet(metricsPref);

  return (
    <div className="p-3 sm:p-4 lg:p-6">
      <div className="flex flex-col sm:flex-row sm:flex-wrap sm:items-center justify-between gap-3 mb-4 lg:mb-6">
        <div className="min-w-0">
          <h2 className="text-xl lg:text-2xl font-bold text-white">{t('dashboard.title')}</h2>
          <p className="text-gray-500 text-xs lg:text-sm mt-1 break-words">
            {current ? `${current.name} (${current.url})` : t('dashboard.no_server')}
            {lastUpdate && (
              <span className="ml-3 text-gray-600">
                &middot; {lastUpdate.toLocaleTimeString()}
              </span>
            )}
          </p>
        </div>
        <div className="flex w-full flex-wrap items-center gap-2 sm:w-auto">

          {/* Layout selector */}
          <div className="grid w-full grid-cols-4 overflow-hidden rounded-lg border border-gray-700 sm:flex sm:w-auto">
            {(['default', 'compact', 'detailed', 'minimal'] as LayoutType[]).map((l) => (
              <button
                key={l}
                onClick={() => handleLayoutChange(l)}
                className={`px-2.5 py-1.5 text-xs transition-colors ${layout === l ? 'bg-primary-500/20 text-primary-400' : 'text-gray-500 hover:text-gray-300'}`}
              >
                {t(`dashboard.layout_short_${l}`)}
              </button>
            ))}
          </div>

          {/* Metric visibility toggle */}
          <div className="relative">
            <button
              onClick={() => setShowSettings(!showSettings)}
              className={`flex items-center gap-1.5 px-2.5 py-1.5 text-xs rounded-lg transition-colors ${showSettings ? 'bg-gray-700 text-white' : 'bg-gray-800 text-gray-400 hover:text-gray-300'}`}
            >
              {visibleSet.size > 0 ? <IconEye size={14} /> : <IconEyeOff size={14} />}
            </button>
            {showSettings && (
              <div className="absolute right-0 top-full mt-1 bg-gray-900 border border-gray-700 rounded-lg p-3 shadow-xl z-20 min-w-[160px]">
                <div className="text-xs text-gray-400 mb-2">{t('dashboard.metric_visibility')}</div>
                {(['cpu', 'memory', 'disk', 'network'] as (keyof MetricToggle)[]).map((k) => (
                  <label key={k} className="flex items-center gap-2 py-1 text-xs text-gray-300 cursor-pointer">
                    <input type="checkbox" checked={metricsPref[k]} onChange={() => toggleMetric(k)} className="rounded bg-gray-800 border-gray-700" />
                    {t(`agent.${k}`)}
                  </label>
                ))}
                <button onClick={() => setShowSettings(false)} className="mt-2 w-full text-center text-xs text-gray-500 hover:text-white">
                  {t('detail.cancel')}
                </button>
              </div>
            )}
          </div>
        </div>
      </div>

      {/* Filters */}
      {agents.length > 0 && (
        <div className="flex flex-col gap-2 mb-4 sm:flex-row sm:flex-wrap">
          <div className="relative min-w-0 flex-1 sm:max-w-xs">
            <IconSearch size={12} className="absolute left-2.5 top-1/2 -translate-y-1/2 text-gray-600" />
            <input
              className="input-field text-xs pl-7 pr-7 w-full"
              placeholder={t('dashboard.search')}
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
            {search && (
              <button onClick={() => setSearch('')} className="absolute right-2 top-1/2 -translate-y-1/2 text-gray-600 hover:text-gray-400">
                <IconX size={12} />
              </button>
            )}
          </div>
          <select className="input-field w-full text-xs sm:w-28" value={statusFilter} onChange={(e) => setStatusFilter(e.target.value as any)}>
            <option value="all">{t('dashboard.all_status')}</option>
            <option value="online">{t('dashboard.online')}</option>
            <option value="offline">{t('dashboard.offline')}</option>
          </select>
          {groups.length > 0 && (
            <select className="input-field w-full text-xs sm:w-36" value={groupFilter} onChange={(e) => setGroupFilter(e.target.value)}>
              <option value="">{t('dashboard.all_groups')}</option>
              {groups.map((g) => (
                <option key={g} value={g}>{g}</option>
              ))}
            </select>
          )}
          {allTags.length > 0 && (
            <div className="flex flex-wrap gap-1 items-center">
              <button
                onClick={() => setTagFilter('')}
                className={`px-2 py-1 text-xs rounded-full border transition-colors ${tagFilter === '' ? 'bg-primary-500/20 text-primary-400 border-primary-500/30' : 'border-gray-700 text-gray-500 hover:text-gray-300'}`}
              >
                {t('dashboard.all_tags')}
              </button>
              {allTags.slice(0, 12).map((tag) => (
                <button
                  key={tag}
                  onClick={() => setTagFilter(tagFilter === tag ? '' : tag)}
                  className={`px-2 py-1 text-xs rounded-full border transition-colors ${tagFilter === tag ? 'bg-primary-500/20 text-primary-400 border-primary-500/30' : 'border-gray-700 text-gray-500 hover:text-gray-300'}`}
                >
                  {tag}
                </button>
              ))}
            </div>
          )}
          {(search || groupFilter || statusFilter !== 'all' || tagFilter) && (
            <button onClick={() => { setSearch(''); setGroupFilter(''); setStatusFilter('all'); setTagFilter(''); }} className="text-xs text-gray-500 hover:text-white px-2">
              {t('dashboard.clear_filters')}
            </button>
          )}
        </div>
      )}

      {loading ? (
        <div className="flex items-center justify-center h-64">
          <div className="animate-spin w-8 h-8 border-2 border-primary-500 border-t-transparent rounded-full" />
        </div>
      ) : error ? (
        <div className="card text-center">
          <p className="text-red-400 mb-4">{error}</p>
          <button onClick={fetchAgents} className="btn-primary">{t('dashboard.retry')}</button>
        </div>
      ) : filtered.length === 0 && agents.length > 0 ? (
        <div className="card text-center py-12">
          <p className="text-gray-500">{t('dashboard.no_match')}</p>
        </div>
      ) : agents.length === 0 ? (
        <div className="card text-center py-12">
          <div className="text-4xl mb-4">
            <IconServer size={48} className="mx-auto text-gray-700" />
          </div>
          <h3 className="text-lg font-semibold text-white mb-2">{t('dashboard.empty_title')}</h3>
          <p className="text-gray-500 text-sm">{t('dashboard.empty_desc')}</p>
        </div>
      ) : (
        <div className={
          layout === 'minimal' ? 'space-y-1' :
          layout === 'compact' ? 'space-y-2' :
          layout === 'detailed' ? 'grid grid-cols-1 md:grid-cols-2 gap-4' :
          'grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4'
        }>
          {filtered.map((agent) => (
            <AgentCard key={agent.id} agent={agent} layout={layout} visibleMetrics={visibleSet} />
          ))}
        </div>
      )}

      {/* Stats summary */}
      {agents.length > 0 && (
        <div className="mt-6 grid grid-cols-2 lg:grid-cols-4 gap-3 lg:gap-4">
          <div className="card">
            <div className="text-xs text-gray-500">{t('dashboard.total')}</div>
            <div className="text-xl lg:text-2xl font-bold text-white mt-1">{agents.length}</div>
          </div>
          <div className="card">
            <div className="text-xs text-gray-500">{t('dashboard.online_count')}</div>
            <div className="text-xl lg:text-2xl font-bold text-emerald-400 mt-1">{onlineCount}</div>
          </div>
          <div className="card">
            <div className="text-xs text-gray-500">{t('dashboard.offline_count')}</div>
            <div className="text-xl lg:text-2xl font-bold text-gray-400 mt-1">{offlineCount}</div>
          </div>
          <div className="card">
            <div className="text-xs text-gray-500">{t('dashboard.groups')}</div>
            <div className="text-xl lg:text-2xl font-bold text-violet-400 mt-1">{groups.length}</div>
          </div>
        </div>
      )}
    </div>
  );
}
