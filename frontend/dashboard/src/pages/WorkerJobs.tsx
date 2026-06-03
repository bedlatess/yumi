import { Fragment, useEffect, useState } from 'react';
import {
  getWorkerJobs,
  createWorkerJob,
  updateWorkerJob,
  deleteWorkerJob,
  pauseWorkerJob,
  resumeWorkerJob,
  runWorkerJobNow,
  getWorkerJobRuns,
  previewWorkerSchedule,
  getTokens,
} from '../services/api';
import { useI18n } from '../i18n/I18nContext';
import type { WorkerJob, WorkerJobRun, Token } from '../types';

const SAMPLE_SCRIPT = `// Tenant-scoped: yumi.kvGet/kvSet/kvDelete/kvList all live under your token's namespace.
// fetch only allowed if site setting "worker_allowed_hosts" includes the host.
const last = parseFloat(yumi.kvGet("counter") || "0");
const next = last + 1;
yumi.kvSet("counter", String(next));
return { last, next, ts: yumi.now() };`;

export default function WorkerJobs() {
  const { t } = useI18n();
  const [jobs, setJobs] = useState<WorkerJob[]>([]);
  const [tokens, setTokens] = useState<Token[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const [editing, setEditing] = useState<WorkerJob | null>(null);
  const [showCreate, setShowCreate] = useState(false);

  const [name, setName] = useState('');
  const [schedule, setSchedule] = useState('@every 5m');
  const [script, setScript] = useState(SAMPLE_SCRIPT);
  const [tokenID, setTokenID] = useState<number>(0);
  const [enabled, setEnabled] = useState(true);
  const [timeoutSec, setTimeoutSec] = useState(0);

  const [previewNext, setPreviewNext] = useState<string[]>([]);
  const [previewError, setPreviewError] = useState('');

  const [runsFor, setRunsFor] = useState<number | null>(null);
  const [runs, setRuns] = useState<WorkerJobRun[]>([]);
  const [expandedRun, setExpandedRun] = useState<number | null>(null);

  const fetchAll = async () => {
    try {
      const [j, ts] = await Promise.all([getWorkerJobs(), getTokens()]);
      setJobs(j || []);
      setTokens(ts || []);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchAll(); }, []);

  const resetForm = () => {
    setName('');
    setSchedule('@every 5m');
    setScript(SAMPLE_SCRIPT);
    setTokenID(0);
    setEnabled(true);
    setTimeoutSec(0);
    setEditing(null);
    setPreviewNext([]);
    setPreviewError('');
  };

  const startEdit = (j: WorkerJob) => {
    setEditing(j);
    setName(j.name);
    setSchedule(j.schedule);
    setScript(j.script);
    setTokenID(j.token_id || 0);
    setEnabled(j.enabled);
    setTimeoutSec(j.timeout || 0);
    setShowCreate(true);
    setPreviewNext([]);
    setPreviewError('');
  };

  const handleSave = async () => {
    if (!name || !schedule || !script) return;
    setError('');
    try {
      if (editing) {
        await updateWorkerJob(editing.id, { name, schedule, script, enabled, timeout: timeoutSec });
      } else {
        await createWorkerJob({ name, schedule, script, token_id: tokenID || undefined, enabled, timeout: timeoutSec });
      }
      setShowCreate(false);
      resetForm();
      fetchAll();
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handlePreview = async () => {
    setPreviewError('');
    try {
      const res = await previewWorkerSchedule(schedule);
      setPreviewNext(res.next || []);
    } catch (err: any) {
      setPreviewNext([]);
      setPreviewError(err.message);
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await deleteWorkerJob(id);
      fetchAll();
    } catch (err: any) { setError(err.message); }
  };

  const handleTogglePause = async (j: WorkerJob) => {
    try {
      if (j.enabled) await pauseWorkerJob(j.id);
      else await resumeWorkerJob(j.id);
      fetchAll();
    } catch (err: any) { setError(err.message); }
  };

  const handleRunNow = async (id: number) => {
    try {
      await runWorkerJobNow(id);
      setTimeout(fetchAll, 600);
    } catch (err: any) { setError(err.message); }
  };

  const showRuns = async (id: number) => {
    setRunsFor(id);
    setRuns([]);
    try {
      const data = await getWorkerJobRuns(id, 50);
      setRuns(data);
    } catch (err: any) { setError(err.message); }
  };

  return (
    <div className="p-3 sm:p-4 lg:p-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between mb-6">
        <div>
          <h2 className="text-2xl font-bold text-white">{t('worker.title')}</h2>
          <p className="text-gray-500 text-sm mt-1">{t('worker.subtitle')}</p>
        </div>
        <button onClick={() => { resetForm(); setShowCreate(true); }} className="btn-primary w-full sm:w-auto">
          {t('worker.create')}
        </button>
      </div>

      <div className="card mb-6 border-yellow-500/30 bg-yellow-500/5">
        <div className="flex items-start justify-between gap-3 flex-wrap">
          <div className="flex-1 min-w-[260px]">
            <h3 className="text-yellow-400 font-medium mb-2">{t('worker.runtime_title')}</h3>
            <ul className="text-sm text-gray-400 space-y-1">
              <li>{t('worker.runtime_kv')}</li>
              <li>{t('worker.runtime_fetch')}</li>
              <li>{t('worker.runtime_timeout')}</li>
              <li>{t('worker.runtime_sched')}</li>
            </ul>
          </div>
          <a
            href="/api/worker/yumi.d.ts"
            target="_blank"
            rel="noreferrer"
            className="rounded-lg border border-yellow-500/30 bg-yellow-500/10 px-3 py-1.5 text-xs text-yellow-300 hover:bg-yellow-500/20 transition-colors whitespace-nowrap"
          >
            {t('worker.download_typings')}
          </a>
        </div>
      </div>

      {error && <div className="card mb-4 border-red-500/30 bg-red-500/5 text-sm text-red-300">{error}</div>}

      {showCreate && (
        <div className="card mb-6">
          <h3 className="text-lg font-semibold text-white mb-4">{editing ? t('worker.edit_title') : t('worker.new_title')}</h3>
          <div className="space-y-3">
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('worker.name')}</label>
              <input className="input-field" value={name} onChange={(e) => setName(e.target.value)} />
            </div>
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('worker.schedule')}</label>
              <div className="flex gap-2">
                <input className="input-field flex-1" placeholder="@every 5m, */15 * * * *" value={schedule} onChange={(e) => setSchedule(e.target.value)} />
                <button onClick={handlePreview} type="button" className="rounded-lg border border-gray-800 px-3 py-2 text-xs text-gray-300 hover:border-primary-500/40 hover:text-primary-400 transition-colors">
                  {t('worker.preview')}
                </button>
              </div>
              {previewError && <p className="text-xs text-red-400 mt-1">{previewError}</p>}
              {previewNext.length > 0 && (
                <div className="mt-2 rounded-lg border border-gray-800 bg-black/30 p-2">
                  <p className="text-[10px] uppercase text-gray-500 mb-1">{t('worker.next_5')}</p>
                  <ul className="text-xs text-emerald-300 font-mono space-y-0.5">
                    {previewNext.map((ts) => <li key={ts}>{new Date(ts).toLocaleString()}</li>)}
                  </ul>
                </div>
              )}
            </div>
            {!editing && (
              <div>
                <label className="block text-sm text-gray-400 mb-1">{t('worker.token')}</label>
                <select className="input-field" value={tokenID} onChange={(e) => setTokenID(parseInt(e.target.value))}>
                  <option value={0}>{t('worker.no_token')}</option>
                  {tokens.map((tok) => (
                    <option key={tok.id} value={tok.id}>{tok.name} ({tok.type})</option>
                  ))}
                </select>
                <p className="text-xs text-gray-600 mt-1">{t('worker.token_hint')}</p>
              </div>
            )}
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('worker.script')}</label>
              <textarea
                className="input-field font-mono text-xs leading-5"
                rows={12}
                value={script}
                onChange={(e) => setScript(e.target.value)}
                spellCheck={false}
              />
            </div>
            <div className="flex flex-col gap-3 sm:flex-row">
              <div className="flex-1">
                <label className="block text-sm text-gray-400 mb-1">{t('worker.timeout')}</label>
                <input
                  type="number"
                  className="input-field"
                  value={timeoutSec}
                  onChange={(e) => setTimeoutSec(parseInt(e.target.value) || 0)}
                  placeholder="0 = site default"
                />
              </div>
              <label className="flex items-center gap-2 text-sm text-gray-300 sm:pt-7">
                <input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.target.checked)} />
                {t('worker.enabled')}
              </label>
            </div>
            <div className="flex flex-col gap-2 pt-2 sm:flex-row">
              <button onClick={handleSave} className="btn-primary">{editing ? t('worker.save') : t('tokens.create_btn')}</button>
              <button onClick={() => { setShowCreate(false); resetForm(); }} className="px-4 py-2 text-gray-400 hover:text-white transition-colors">
                {t('tokens.cancel')}
              </button>
            </div>
          </div>
        </div>
      )}

      {loading ? (
        <div className="flex justify-center py-12">
          <div className="animate-spin w-8 h-8 border-2 border-primary-500 border-t-transparent rounded-full" />
        </div>
      ) : (
        <div className="space-y-3">
          {jobs.map((j) => (
            <div key={j.id} className="card">
              <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2 flex-wrap">
                    <span className="font-medium text-white">{j.name}</span>
                    <span className={`text-xs px-2 py-0.5 rounded-full ${j.enabled ? 'bg-emerald-500/20 text-emerald-400' : 'bg-gray-700 text-gray-400'}`}>
                      {j.enabled ? t('webhooks.on') : t('webhooks.off')}
                    </span>
                    {j.last_status && (
                      <span className={`text-xs px-2 py-0.5 rounded-full ${
                        j.last_status === 'ok' ? 'bg-emerald-500/15 text-emerald-300'
                          : j.last_status === 'timeout' ? 'bg-yellow-500/15 text-yellow-300'
                          : 'bg-red-500/15 text-red-300'
                      }`}>
                        {j.last_status}
                      </span>
                    )}
                    <span className="text-xs text-gray-500">· {t('worker.runs')}: {j.run_count}</span>
                  </div>
                  <code className="mt-1 block text-xs text-emerald-300 font-mono">{j.schedule}</code>
                  <div className="mt-1 text-xs text-gray-500">
                    {j.last_run_at && <>{t('worker.last_run')}: {new Date(j.last_run_at).toLocaleString()} · </>}
                    {j.next_run_at && <>{t('worker.next_run')}: {new Date(j.next_run_at).toLocaleString()}</>}
                  </div>
                  {j.last_error && <p className="mt-1 text-xs text-red-400 break-words">{j.last_error}</p>}
                </div>
                <div className="flex flex-wrap gap-2 shrink-0">
                  <button onClick={() => handleRunNow(j.id)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-300 hover:border-primary-500/40 hover:text-primary-400 transition-colors">
                    {t('worker.run_now')}
                  </button>
                  <button onClick={() => showRuns(j.id)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-300 hover:border-primary-500/40 hover:text-primary-400 transition-colors">
                    {t('worker.runs_btn')}
                  </button>
                  <button onClick={() => handleTogglePause(j)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-300 hover:border-primary-500/40 hover:text-primary-400 transition-colors">
                    {j.enabled ? t('webhooks.pause') : t('webhooks.resume')}
                  </button>
                  <button onClick={() => startEdit(j)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-300 hover:border-primary-500/40 hover:text-primary-400 transition-colors">
                    {t('worker.edit')}
                  </button>
                  <button onClick={() => handleDelete(j.id)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-500 hover:border-red-500/40 hover:text-red-400 transition-colors">
                    {t('tokens.delete')}
                  </button>
                </div>
              </div>

              {runsFor === j.id && (
                <div className="mt-4 rounded-lg border border-gray-800 bg-black/30 p-3">
                  <div className="flex items-center justify-between mb-2">
                    <span className="text-xs text-gray-500 uppercase tracking-wide">{t('worker.run_log')}</span>
                    <button onClick={() => setRunsFor(null)} className="text-xs text-gray-500 hover:text-white">×</button>
                  </div>
                  {runs.length === 0 ? (
                    <p className="text-xs text-gray-600 py-2">{t('worker.no_runs')}</p>
                  ) : (
                    <div className="overflow-x-auto">
                      <table className="w-full text-xs">
                        <thead>
                          <tr className="text-left text-gray-500 border-b border-gray-800">
                            <th className="py-1.5 pr-3">{t('worker.when')}</th>
                            <th className="py-1.5 pr-3">{t('worker.status')}</th>
                            <th className="py-1.5 pr-3">{t('worker.duration')}</th>
                            <th className="py-1.5 pr-3">{t('worker.result')}</th>
                          </tr>
                        </thead>
                        <tbody>
                          {runs.map((r) => (
                            <Fragment key={r.id}>
                              <tr
                                className="border-b border-gray-800/40 cursor-pointer hover:bg-gray-800/30"
                                onClick={() => setExpandedRun(expandedRun === r.id ? null : r.id)}
                              >
                                <td className="py-1.5 pr-3 text-gray-500">
                                  <span className="mr-1 text-gray-600">{expandedRun === r.id ? '▾' : '▸'}</span>
                                  {new Date(r.started_at).toLocaleString()}
                                </td>
                                <td className={`py-1.5 pr-3 ${
                                  r.status === 'ok' ? 'text-emerald-400'
                                    : r.status === 'timeout' ? 'text-yellow-400'
                                    : 'text-red-400'
                                }`}>{r.status}</td>
                                <td className="py-1.5 pr-3 text-gray-400">{r.duration_ms}ms</td>
                                <td className="py-1.5 pr-3 text-gray-300 max-w-[480px] truncate font-mono" title={r.error || r.result_json}>
                                  {r.error || r.result_json || '—'}
                                </td>
                              </tr>
                              {expandedRun === r.id && (
                                <tr className="border-b border-gray-800/40 bg-black/40">
                                  <td colSpan={4} className="py-2 px-3">
                                    {r.logs && (
                                      <div className="mb-2">
                                        <p className="text-[10px] uppercase tracking-wide text-gray-500 mb-1">{t('worker.logs')}</p>
                                        <pre className="whitespace-pre-wrap break-all text-[11px] leading-5 text-gray-300 font-mono max-h-60 overflow-y-auto">{r.logs}</pre>
                                      </div>
                                    )}
                                    {r.result_json && (
                                      <div>
                                        <p className="text-[10px] uppercase tracking-wide text-gray-500 mb-1">{t('worker.full_result')}</p>
                                        <pre className="whitespace-pre-wrap break-all text-[11px] leading-5 text-emerald-300 font-mono max-h-60 overflow-y-auto">{r.result_json}</pre>
                                      </div>
                                    )}
                                    {!r.logs && !r.result_json && !r.error && (
                                      <p className="text-xs text-gray-600">{t('worker.no_output')}</p>
                                    )}
                                    {r.error && (
                                      <div>
                                        <p className="text-[10px] uppercase tracking-wide text-gray-500 mb-1">{t('webhooks.error')}</p>
                                        <pre className="whitespace-pre-wrap break-all text-[11px] leading-5 text-red-400 font-mono max-h-60 overflow-y-auto">{r.error}</pre>
                                      </div>
                                    )}
                                  </td>
                                </tr>
                              )}
                            </Fragment>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  )}
                </div>
              )}
            </div>
          ))}
          {jobs.length === 0 && <div className="card p-6 text-center text-sm text-gray-500">{t('worker.empty')}</div>}
        </div>
      )}
    </div>
  );
}
