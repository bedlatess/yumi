import { useEffect, useState, useCallback } from 'react';
import {
  getPingTargets, createPingTarget, updatePingTarget, deletePingTarget,
  getPingResults, checkPingTarget, createPingSource, deletePingSource,
  getPingChartData,
} from '../services/api';
import PingChart from '../components/PingChart';
import { IconPlus, IconEdit, IconTrash, IconRefresh, IconX } from '../components/Icons';
import type { PingTarget, PingResult, PingChartPoint } from '../types';

export default function PingTargets() {
  const [targets, setTargets] = useState<PingTarget[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [showForm, setShowForm] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [form, setForm] = useState({ name: '', host: '', port: 80, type: 'tcp', interval: 60, timeout: 5 });
  const [saving, setSaving] = useState(false);
  const [expandedId, setExpandedId] = useState<number | null>(null);
  const [results, setResults] = useState<Record<number, PingResult[]>>({});
  const [chartData, setChartData] = useState<Record<number, PingChartPoint[]>>({});
  const [checkingId, setCheckingId] = useState<number | null>(null);
  const [sourceForm, setSourceForm] = useState<{ targetId: number; name: string; region: string } | null>(null);

  const fetchTargets = useCallback(async () => {
    try {
      const data = await getPingTargets();
      setTargets(data);
      setError('');
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { fetchTargets(); }, [fetchTargets]);

  const handleSubmit = async () => {
    if (!form.name || !form.host) return;
    setSaving(true);
    try {
      const payload = { ...form, port: form.type === 'tcp' ? form.port : 0 };
      if (editingId) {
        await updatePingTarget(editingId, payload);
      } else {
        await createPingTarget(payload);
      }
      setShowForm(false);
      setEditingId(null);
      setForm({ name: '', host: '', port: 80, type: 'tcp', interval: 60, timeout: 5 });
      fetchTargets();
    } catch (err: any) {
      setError(err.message);
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (id: number) => {
    if (!confirm('Delete this ping target?')) return;
    try {
      await deletePingTarget(id);
      fetchTargets();
      if (expandedId === id) setExpandedId(null);
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handleCheck = async (id: number) => {
    setCheckingId(id);
    try {
      await checkPingTarget(id);
      fetchTargets();
      if (expandedId === id) {
        const [r, c] = await Promise.all([
          getPingResults(id),
          getPingChartData(id),
        ]);
        setResults((prev) => ({ ...prev, [id]: r }));
        setChartData((prev) => ({ ...prev, [id]: c }));
      }
    } catch (err: any) {
      setError(err.message);
    } finally {
      setCheckingId(null);
    }
  };

  const toggleExpand = async (id: number) => {
    if (expandedId === id) {
      setExpandedId(null);
      return;
    }
    setExpandedId(id);
    try {
      const [r, c] = await Promise.all([
        getPingResults(id),
        getPingChartData(id),
      ]);
      setResults((prev) => ({ ...prev, [id]: r }));
      setChartData((prev) => ({ ...prev, [id]: c }));
    } catch {}
  };

  const handleAddSource = async () => {
    if (!sourceForm || !sourceForm.name) return;
    try {
      await createPingSource(sourceForm.targetId, sourceForm.name, sourceForm.region);
      setSourceForm(null);
      fetchTargets();
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handleDeleteSource = async (sourceId: number) => {
    try {
      await deletePingSource(sourceId);
      fetchTargets();
    } catch (err: any) {
      setError(err.message);
    }
  };

  const statusColor = (s: string) => {
    if (s === 'up') return 'text-emerald-400';
    if (s === 'down') return 'text-red-400';
    return 'text-gray-500';
  };

  const sourceStatusColor = (s: string) => {
    if (s === 'up') return 'bg-emerald-400';
    if (s === 'down') return 'bg-red-400';
    return 'bg-gray-600';
  };

  return (
    <div className="mx-auto max-w-6xl p-3 sm:p-4 lg:p-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between mb-4 lg:mb-6">
        <div>
          <h2 className="text-xl lg:text-2xl font-bold text-white">Ping Monitor</h2>
          <p className="text-gray-500 text-xs lg:text-sm mt-1">TCP / ICMP latency monitoring with multi-source support</p>
        </div>
        <button
          onClick={() => { setEditingId(null); setForm({ name: '', host: '', port: 80, type: 'tcp', interval: 60, timeout: 5 }); setShowForm(true); }}
          className="flex w-full items-center justify-center gap-1.5 btn-primary text-sm sm:w-auto"
        >
          <IconPlus size={14} />
          Add Target
        </button>
      </div>

      {error && (
        <div className="p-3 mb-4 bg-red-500/10 border border-red-500/30 rounded-lg text-red-400 text-sm flex items-center justify-between">
          <span>{error}</span>
          <button onClick={() => setError('')} className="text-gray-500 hover:text-white"><IconX size={14} /></button>
        </div>
      )}

      {loading ? (
        <div className="flex items-center justify-center h-32">
          <div className="animate-spin w-6 h-6 border-2 border-primary-500 border-t-transparent rounded-full" />
        </div>
      ) : targets.length === 0 ? (
        <div className="card text-center py-12">
          <p className="text-gray-500 mb-4">No ping targets configured</p>
          <button
            onClick={() => { setEditingId(null); setForm({ name: '', host: '', port: 80, type: 'tcp', interval: 60, timeout: 5 }); setShowForm(true); }}
            className="btn-primary"
          >
            Add your first target
          </button>
        </div>
      ) : (
        <div className="space-y-3">
          {targets.map((target) => (
            <div key={target.id} className="card">
              {/* Header row */}
              <div className="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
                <div className="flex items-center gap-3 flex-1 min-w-0">
                  <div className={`w-2.5 h-2.5 rounded-full shrink-0 ${target.status === 'up' ? 'bg-emerald-400' : target.status === 'down' ? 'bg-red-400' : 'bg-gray-600'}`} />
                  <div className="min-w-0">
                    <div className="font-semibold text-white truncate">{target.name}</div>
                    <div className="text-xs text-gray-500 font-mono">
                      {target.type === 'tcp' ? `${target.host}:${target.port}` : target.host}
                      <span className="ml-2 px-1 py-0.5 text-xs rounded bg-gray-800 text-gray-400 uppercase">{target.type}</span>
                    </div>
                  </div>
                </div>
                <div className="flex w-full flex-wrap items-center gap-2 sm:w-auto sm:shrink-0 sm:justify-end">
                  <div className="text-right">
                    <div className={`text-sm font-mono font-semibold ${statusColor(target.status)}`}>
                      {target.status === 'unknown' ? '--' : `${target.last_latency.toFixed(1)}ms`}
                    </div>
                    <div className="text-xs text-gray-500">{target.interval}s interval</div>
                  </div>
                  <button onClick={() => handleCheck(target.id)} disabled={checkingId === target.id} className="p-1.5 text-xs bg-gray-800 hover:bg-gray-700 text-gray-400 hover:text-white rounded transition-colors disabled:opacity-50" title="Check now">
                    <IconRefresh size={14} className={checkingId === target.id ? 'animate-spin' : ''} />
                  </button>
                  <button onClick={() => { setEditingId(target.id); setForm({ name: target.name, host: target.host, port: target.port, type: target.type, interval: target.interval, timeout: target.timeout }); setShowForm(true); }} className="p-1.5 text-xs bg-gray-800 hover:bg-gray-700 text-gray-400 hover:text-white rounded transition-colors" title="Edit">
                    <IconEdit size={14} />
                  </button>
                  <button onClick={() => handleDelete(target.id)} className="p-1.5 text-xs bg-gray-800 hover:bg-red-900/30 text-gray-400 hover:text-red-400 rounded transition-colors" title="Delete">
                    <IconTrash size={14} />
                  </button>
                  <button onClick={() => toggleExpand(target.id)} className="text-xs text-gray-500 hover:text-gray-300 px-2 py-1.5 rounded bg-gray-800/50">
                    {expandedId === target.id ? 'Collapse' : 'Details'}
                  </button>
                </div>
              </div>

              {/* Sources indicator */}
              {target.sources && target.sources.length > 0 && (
                <div className="flex items-center gap-2 mt-2">
                  <span className="text-xs text-gray-600">Sources:</span>
                  {target.sources.map((s) => (
                    <span key={s.id} className="flex items-center gap-1 text-xs text-gray-400">
                      <span className={`w-1.5 h-1.5 rounded-full ${sourceStatusColor(s.status)}`} />
                      {s.name}
                    </span>
                  ))}
                  <button onClick={() => setSourceForm({ targetId: target.id, name: '', region: '' })} className="text-xs text-primary-400 hover:text-primary-300 ml-1">
                    + Add
                  </button>
                </div>
              )}

              {/* Expanded section: Chart + History */}
              {expandedId === target.id && (
                <div className="mt-4 pt-4 border-t border-gray-800">
                  {/* Multi-source chart */}
                  <div className="mb-4">
                    <h4 className="text-xs font-medium text-gray-500 mb-2">Latency Trend (last 15 min)</h4>
                    <div className="card overflow-x-auto p-2">
                      <div className="min-w-[520px]">
                        <PingChart points={chartData[target.id] || []} height={250} />
                      </div>
                    </div>
                  </div>

                  {/* Results table */}
                  <div>
                    <h4 className="text-xs font-medium text-gray-500 mb-2">Recent Results</h4>
                    {!results[target.id] ? (
                      <div className="text-center py-2 text-gray-500 text-xs">Loading...</div>
                    ) : results[target.id].length === 0 ? (
                      <div className="text-center py-2 text-gray-500 text-xs">No results yet</div>
                    ) : (
                      <div className="space-y-1 max-h-64 overflow-y-auto">
                        {results[target.id].map((r) => (
                          <div key={r.id} className="flex items-center justify-between text-xs py-1.5 px-2 rounded bg-gray-800/30">
                            <div className="flex items-center gap-2">
                              <span className={`w-1.5 h-1.5 rounded-full ${r.success ? 'bg-emerald-400' : 'bg-red-400'}`} />
                              {r.source_name && <span className="text-gray-500">{r.source_name}</span>}
                              <span className={r.success ? 'text-emerald-400' : 'text-red-400'}>
                                {r.success ? `${r.latency.toFixed(1)}ms` : (r.error || 'Failed')}
                              </span>
                            </div>
                            <span className="text-gray-500">{new Date(r.timestamp).toLocaleTimeString()}</span>
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                </div>
              )}
            </div>
          ))}
        </div>
      )}

      {/* Target Form Modal */}
      {showForm && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4" onClick={() => setShowForm(false)}>
          <div className="card w-full max-w-md" onClick={(e) => e.stopPropagation()}>
            <h3 className="text-lg font-semibold text-white mb-4">{editingId ? 'Edit Target' : 'New Ping Target'}</h3>
            <div className="space-y-3">
              <div>
                <label className="block text-sm text-gray-400 mb-1">Name</label>
                <input className="input-field" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="e.g. Main Website" />
              </div>
              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div>
                  <label className="block text-sm text-gray-400 mb-1">Host</label>
                  <input className="input-field" value={form.host} onChange={(e) => setForm({ ...form, host: e.target.value })} placeholder="example.com" />
                </div>
                {form.type === 'tcp' && (
                  <div>
                    <label className="block text-sm text-gray-400 mb-1">Port</label>
                    <input className="input-field" type="number" value={form.port} onChange={(e) => setForm({ ...form, port: parseInt(e.target.value) || 80 })} />
                  </div>
                )}
              </div>
              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div>
                  <label className="block text-sm text-gray-400 mb-1">Type</label>
                  <select className="input-field" value={form.type} onChange={(e) => setForm({ ...form, type: e.target.value })}>
                    <option value="tcp">TCP</option>
                    <option value="icmp">ICMP Ping</option>
                  </select>
                </div>
                <div>
                  <label className="block text-sm text-gray-400 mb-1">Interval (s)</label>
                  <input className="input-field" type="number" value={form.interval} onChange={(e) => setForm({ ...form, interval: parseInt(e.target.value) || 60 })} />
                </div>
              </div>
              <div>
                <label className="block text-sm text-gray-400 mb-1">Timeout (s)</label>
                <input className="input-field" type="number" value={form.timeout} onChange={(e) => setForm({ ...form, timeout: parseInt(e.target.value) || 5 })} />
              </div>
              <div className="flex flex-col gap-3 pt-2 sm:flex-row">
                <button onClick={handleSubmit} disabled={saving} className="btn-primary flex-1">
                  {saving ? 'Saving...' : editingId ? 'Update' : 'Create'}
                </button>
                <button onClick={() => setShowForm(false)} className="px-4 py-2 text-sm text-gray-400 hover:text-white border border-gray-700 rounded-lg">Cancel</button>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Source Form Modal */}
      {sourceForm && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4" onClick={() => setSourceForm(null)}>
          <div className="card w-full max-w-sm" onClick={(e) => e.stopPropagation()}>
            <h3 className="text-lg font-semibold text-white mb-4">Add Ping Source</h3>
            <div className="space-y-3">
              <div>
                <label className="block text-sm text-gray-400 mb-1">Source Name</label>
                <input className="input-field" value={sourceForm.name} onChange={(e) => setSourceForm({ ...sourceForm, name: e.target.value })} placeholder="e.g. China Telecom, Default" />
              </div>
              <div>
                <label className="block text-sm text-gray-400 mb-1">Region (optional)</label>
                <input className="input-field" value={sourceForm.region} onChange={(e) => setSourceForm({ ...sourceForm, region: e.target.value })} placeholder="e.g. cn-telecom" />
              </div>
              <div className="flex flex-col gap-3 pt-2 sm:flex-row">
                <button onClick={handleAddSource} className="btn-primary flex-1">Add Source</button>
                <button onClick={() => setSourceForm(null)} className="px-4 py-2 text-sm text-gray-400 hover:text-white border border-gray-700 rounded-lg">Cancel</button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
