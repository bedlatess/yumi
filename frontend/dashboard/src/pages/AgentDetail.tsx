import { useEffect, useState, useCallback, type ReactNode } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { getAgent, getMetricsHistory, updateAgent, deleteAgent } from '../services/api';
import { useI18n } from '../i18n/I18nContext';
import StatusBadge from '../components/StatusBadge';
import CountryFlag from '../components/CountryFlag';
import { AreaChart, Area, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts';
import { IconCPU, IconMemory, IconDisk, IconNetwork, IconServer, IconClock, IconChevronLeft, IconEdit, IconTrash } from '../components/Icons';
import { formatBytes, formatUptime } from '../utils/format';
import type { Agent, Metric } from '../types';

export default function AgentDetail() {
  const { t } = useI18n();
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [agent, setAgent] = useState<Agent | null>(null);
  const [metrics, setMetrics] = useState<Metric[]>([]);
  const [loading, setLoading] = useState(true);
  const [editing, setEditing] = useState(false);
  const [editName, setEditName] = useState('');
  const [editTags, setEditTags] = useState('');
  const [editGroup, setEditGroup] = useState('');
  const [editNotes, setEditNotes] = useState('');
  const [editCountry, setEditCountry] = useState('');
  const [editRegion, setEditRegion] = useState('');
  const [saving, setSaving] = useState(false);
  const [deleting, setDeleting] = useState(false);

  const fetchData = useCallback(() => {
    if (!id) return;
    Promise.all([
      getAgent(parseInt(id)),
      getMetricsHistory(parseInt(id), 30),
    ])
      .then(([a, m]) => {
        setAgent(a);
        setMetrics(m);
      })
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [id]);

  useEffect(() => { fetchData(); }, [fetchData]);

  useEffect(() => {
    if (!id) return;
    const interval = setInterval(() => {
      getMetricsHistory(parseInt(id), 30).then(setMetrics).catch(() => {});
      getAgent(parseInt(id)).then(setAgent).catch(() => {});
    }, 5000);
    return () => clearInterval(interval);
  }, [id]);

  const openEdit = () => {
    if (!agent) return;
    setEditName(agent.name);
    setEditTags(agent.tags || '');
    setEditGroup(agent.group_name || '');
    setEditNotes(agent.notes || '');
    setEditCountry(agent.country || '');
    setEditRegion(agent.region || '');
    setEditing(true);
  };

  const handleSave = async () => {
    if (!agent) return;
    setSaving(true);
    try {
      const updated = await updateAgent(agent.id, {
        name: editName,
        tags: editTags,
        group_name: editGroup,
        notes: editNotes,
        country: editCountry,
        region: editRegion,
      });
      setAgent({ ...agent, ...updated });
      setEditing(false);
    } catch (err: any) {
      alert(err.message);
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async () => {
    if (!agent || !confirm(t('detail.delete_confirm', { name: agent.name }))) return;
    setDeleting(true);
    try {
      await deleteAgent(agent.id);
      navigate('/');
    } catch (err: any) {
      alert(err.message);
    } finally {
      setDeleting(false);
    }
  };

  if (loading) {
    return (
      <div className="p-6 flex items-center justify-center h-full">
        <div className="animate-spin w-8 h-8 border-2 border-primary-500 border-t-transparent rounded-full" />
      </div>
    );
  }

  if (!agent) {
    return (
      <div className="p-6">
        <p className="text-gray-500">{t('detail.not_found')}</p>
      </div>
    );
  }

  const tags = (agent.tags || '').split(',').filter(Boolean);
  const latest = metrics[metrics.length - 1];
  const chartData = metrics.map((m) => ({
    time: new Date(m.timestamp).toLocaleTimeString(),
    cpu: m.cpu_percent,
    memory: m.memory_percent,
    disk: m.disk_percent,
    load1: m.load_1,
  }));

  return (
    <div className="mx-auto max-w-7xl p-3 sm:p-4 lg:p-6">
      {/* Header */}
      <div className="flex flex-wrap items-center gap-2 sm:gap-3 mb-6">
        <button onClick={() => navigate('/')} className="text-gray-500 hover:text-white transition-colors p-1" title={t('detail.back')}>
          <IconChevronLeft size={20} />
        </button>
        <div className="flex items-center gap-3 flex-1 min-w-0">
          <h2 className="text-xl lg:text-2xl font-bold text-white truncate">{agent.name}</h2>
          {agent.country && <CountryFlag country={agent.country} size={20} />}
        </div>
        <StatusBadge status={agent.status} />
        <button onClick={openEdit} className="flex items-center gap-1.5 px-3 py-1.5 text-sm border border-gray-700 text-gray-400 rounded-lg hover:border-gray-500 hover:text-white transition-colors">
          <IconEdit size={14} />
          <span className="hidden sm:inline">{t('detail.edit')}</span>
        </button>
        <button onClick={handleDelete} disabled={deleting} className="flex items-center gap-1.5 px-3 py-1.5 text-sm border border-red-800 text-red-400 rounded-lg hover:bg-red-500/10 transition-colors">
          <IconTrash size={14} />
          <span className="hidden sm:inline">{deleting ? '...' : t('detail.delete')}</span>
        </button>
      </div>

      {/* Sub-info */}
      <div className="text-sm text-gray-500 mb-6 flex flex-wrap gap-x-4 gap-y-1">
        <span>{agent.hostname}</span>
        {agent.ip && <span>IP: {agent.ip}</span>}
        {agent.region && <span>{agent.region}</span>}
      </div>

      {/* Tags */}
      {(tags.length > 0 || agent.group_name || agent.notes) && (
        <div className="flex flex-wrap items-center gap-2 mb-6">
          {agent.group_name && (
            <span className="px-2 py-0.5 text-xs rounded-full bg-primary-500/20 text-primary-400 border border-primary-500/30">
              {agent.group_name}
            </span>
          )}
          {tags.map((t) => (
            <span key={t} className="px-2 py-0.5 text-xs rounded-full bg-gray-700 text-gray-300">
              {t.trim()}
            </span>
          ))}
          {agent.notes && (
            <span className="text-xs text-gray-500">{agent.notes}</span>
          )}
        </div>
      )}

      {/* Resource Usage + System Info */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4 lg:gap-6 mb-6">
        {/* Resource Usage */}
        <div className="card">
          <div className="mb-4 flex items-center justify-between">
            <h3 className="text-sm font-medium text-gray-400">{t('detail.resource_usage')}</h3>
            <span className="text-[10px] uppercase tracking-[0.28em] text-cyan-400/60">live telemetry</span>
          </div>
          <div className="space-y-3">
            <NeonMetricLine label="CPU" value={latest?.cpu_percent ?? agent.cpu_percent} icon={<IconCPU size={14} />} />
            <NeonMetricLine label={t('agent.memory')} value={latest?.memory_percent ?? agent.memory_percent} icon={<IconMemory size={14} />} />
            <NeonMetricLine label={t('agent.disk')} value={latest?.disk_percent ?? agent.disk_percent} icon={<IconDisk size={14} />} />
          </div>
        </div>

        {/* System Info */}
        <div className="card">
          <h3 className="text-sm font-medium text-gray-400 mb-4">{t('detail.system_info')}</h3>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <InfoItem icon={<IconServer size={14} className="text-gray-500" />} label={t('detail.os')} value={agent.os} />
            <InfoItem icon={<IconServer size={14} className="text-gray-500" />} label={t('detail.arch')} value={agent.arch} />
            <InfoItem icon={<IconServer size={14} className="text-gray-500" />} label={t('detail.version')} value={agent.version || '-'} />
            <InfoItem icon={<IconClock size={14} className="text-gray-500" />} label={t('detail.uptime')} value={latest ? formatUptime(latest.uptime) : '-'} />
            {latest && (
              <>
                <InfoItem icon={<IconServer size={14} className="text-gray-500" />} label={t('detail.memory_total')} value={formatBytes(latest.memory_total)} />
                <InfoItem icon={<IconServer size={14} className="text-gray-500" />} label={t('detail.disk_total')} value={formatBytes(latest.disk_total)} />
              </>
            )}
          </div>
        </div>
      </div>

      {/* 120s Trend Charts */}
      <div className="mb-6">
        <h3 className="text-sm font-medium text-gray-400 mb-4">{t('detail.trend_title')}</h3>
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
          <TrendChart data={chartData} dataKey="cpu" color="#3b82f6" label={t('detail.cpu_usage')} unit="%" />
          <TrendChart data={chartData} dataKey="memory" color="#10b981" label={t('detail.memory_usage')} unit="%" />
          <TrendChart data={chartData} dataKey="disk" color="#f59e0b" label={t('detail.disk_usage')} unit="%" />
          <TrendChart data={chartData} dataKey="load1" color="#8b5cf6" label={t('detail.load_avg')} unit="" />
        </div>
      </div>

      {/* Network & Load */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
        <div className="card">
          <h3 className="text-sm font-medium text-gray-400 mb-4">{t('detail.network_info')}</h3>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <InfoItem icon={<IconNetwork size={14} className="text-blue-400" />} label={t('detail.network_rx')} value={latest ? formatBytes(latest.network_rx) + '/s' : '-'} />
            <InfoItem icon={<IconNetwork size={14} className="text-violet-400" />} label={t('detail.network_tx')} value={latest ? formatBytes(latest.network_tx) + '/s' : '-'} />
          </div>
        </div>
        <div className="card">
          <h3 className="text-sm font-medium text-gray-400 mb-4">{t('detail.load_info')}</h3>
          <div className="grid grid-cols-3 gap-3">
            <InfoItem icon={null} label="1m" value={latest ? latest.load_1.toFixed(2) : '-'} />
            <InfoItem icon={null} label="5m" value={latest ? latest.load_5.toFixed(2) : '-'} />
            <InfoItem icon={null} label="15m" value={latest ? latest.load_15.toFixed(2) : '-'} />
          </div>
        </div>
      </div>

      {/* Edit Modal */}
      {editing && (
        <div className="fixed inset-0 bg-black/60 flex items-center justify-center z-50 p-3" onClick={() => setEditing(false)}>
          <div className="bg-gray-900 border border-gray-700 rounded-xl p-4 sm:p-6 w-full max-w-md max-h-[90vh] overflow-y-auto" onClick={(e) => e.stopPropagation()}>
            <h3 className="text-lg font-bold text-white mb-4">{t('detail.edit_title')}</h3>
            <div className="space-y-3">
              <div>
                <label className="block text-sm text-gray-400 mb-1">{t('detail.name')}</label>
                <input className="input-field" value={editName} onChange={(e) => setEditName(e.target.value)} />
              </div>
              <div>
                <label className="block text-sm text-gray-400 mb-1">{t('detail.group')}</label>
                <input className="input-field" value={editGroup} onChange={(e) => setEditGroup(e.target.value)} placeholder={t('detail.group_placeholder')} />
              </div>
              <div>
                <label className="block text-sm text-gray-400 mb-1">{t('detail.tags')}</label>
                <input className="input-field" value={editTags} onChange={(e) => setEditTags(e.target.value)} placeholder={t('detail.tags_placeholder')} />
              </div>
              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div>
                  <label className="block text-sm text-gray-400 mb-1">{t('detail.country')}</label>
                  <input className="input-field" value={editCountry} onChange={(e) => setEditCountry(e.target.value)} placeholder={t('detail.country_placeholder')} />
                </div>
                <div>
                  <label className="block text-sm text-gray-400 mb-1">{t('detail.region')}</label>
                  <input className="input-field" value={editRegion} onChange={(e) => setEditRegion(e.target.value)} placeholder={t('detail.region_placeholder')} />
                </div>
              </div>
              <div>
                <label className="block text-sm text-gray-400 mb-1">{t('detail.notes')}</label>
                <textarea className="input-field" rows={3} value={editNotes} onChange={(e) => setEditNotes(e.target.value)} placeholder={t('detail.notes_placeholder')} />
              </div>
              <div className="flex flex-col gap-2 pt-2 sm:flex-row">
                <button onClick={handleSave} disabled={saving} className="btn-primary flex-1">
                  {saving ? t('detail.saving') : t('detail.save')}
                </button>
                <button onClick={() => setEditing(false)} className="px-4 py-2 text-gray-400 hover:text-white">
                  {t('detail.cancel')}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

function NeonMetricLine({ label, value, icon }: { label: string; value: number; icon?: ReactNode }) {
  const pct = Math.max(0, Math.min(value, 100));
  const tone = getNeonTone(pct);

  return (
    <div className="group/metric rounded-lg border border-white/[0.04] bg-black/10 px-3 py-2">
      <div className="mb-1.5 flex items-center justify-between gap-3 text-[10px] uppercase tracking-[0.24em]">
        <span className={`flex items-center gap-1.5 font-semibold ${tone.text}`}>
          {icon}
          {label}
        </span>
        <span className="font-mono text-xs text-gray-200 tabular-nums">{value.toFixed(1)}%</span>
      </div>
      <div className="h-[3px] overflow-hidden rounded-full bg-gray-950/90 shadow-[inset_0_0_10px_rgba(15,23,42,0.95)] ring-1 ring-white/5">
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

/* Trend chart (120s) */
function TrendChart({ data, dataKey, color, label, unit = '%' }: { data: any[]; dataKey: string; color: string; label: string; unit?: string }) {
  return (
    <div className="card">
      <h4 className="text-xs font-medium text-gray-500 mb-3">{label}</h4>
      <ResponsiveContainer width="100%" height={160}>
        <AreaChart data={data}>
          <defs>
            <linearGradient id={`grad-${dataKey}`} x1="0" y1="0" x2="0" y2="1">
              <stop offset="5%" stopColor={color} stopOpacity={0.3} />
              <stop offset="95%" stopColor={color} stopOpacity={0} />
            </linearGradient>
          </defs>
          <CartesianGrid strokeDasharray="3 3" stroke="#1f2937" />
          <XAxis dataKey="time" tick={{ fontSize: 10, fill: '#6b7280' }} interval="preserveStartEnd" />
          <YAxis tick={{ fontSize: 10, fill: '#6b7280' }} unit={unit} width={40} domain={['auto', 'auto']} />
          <Tooltip
            contentStyle={{ backgroundColor: '#1f2937', border: '1px solid #374151', borderRadius: '8px', fontSize: '12px' }}
            labelStyle={{ color: '#d1d5db' }}
            formatter={(value: number) => [`${value.toFixed(1)}${unit}`, label]}
          />
          <Area type="monotone" dataKey={dataKey} stroke={color} strokeWidth={2} fill={`url(#grad-${dataKey})`} dot={false} />
        </AreaChart>
      </ResponsiveContainer>
    </div>
  );
}

function InfoItem({ icon, label, value }: { icon: React.ReactNode; label: string; value: string }) {
  return (
    <div className="flex items-center gap-2">
      {icon}
      <div>
        <div className="text-xs text-gray-500">{label}</div>
        <div className="text-sm text-white font-medium truncate">{value}</div>
      </div>
    </div>
  );
}
