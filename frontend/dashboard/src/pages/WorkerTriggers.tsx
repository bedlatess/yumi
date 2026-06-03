import { Fragment, useEffect, useState } from 'react';
import {
  getWorkerTriggers,
  createWorkerTrigger,
  updateWorkerTrigger,
  deleteWorkerTrigger,
  rotateWorkerTriggerSecret,
  getWorkerTriggerCalls,
  getTokens,
} from '../services/api';
import { useI18n } from '../i18n/I18nContext';
import type { WorkerTrigger, WorkerTriggerCall, Token } from '../types';

const SAMPLE_TRIGGER = `// HTTP triggers receive a \`request\` global with method/path/query/headers/body/json.
// Whatever you return becomes the JSON response body. yumi.* APIs are tenant-scoped.
const payload = request.json || JSON.parse(request.body || "{}");
const count = parseInt(yumi.kvGet("hits") || "0") + 1;
yumi.kvSet("hits", String(count));
return { ok: true, count, received: payload };`;

const ALL_METHODS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE'];

export default function WorkerTriggers() {
  const { t } = useI18n();
  const [triggers, setTriggers] = useState<WorkerTrigger[]>([]);
  const [tokens, setTokens] = useState<Token[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [showCreate, setShowCreate] = useState(false);
  const [editing, setEditing] = useState<WorkerTrigger | null>(null);

  const [slug, setSlug] = useState('');
  const [name, setName] = useState('');
  const [script, setScript] = useState(SAMPLE_TRIGGER);
  const [tokenID, setTokenID] = useState<number>(0);
  const [methods, setMethods] = useState<string[]>(['POST']);
  const [enabled, setEnabled] = useState(true);
  const [timeoutSec, setTimeoutSec] = useState(0);
  const [sign, setSign] = useState(false);

  const [secretReveal, setSecretReveal] = useState<{ slug: string; secret: string } | null>(null);
  const [callsFor, setCallsFor] = useState<number | null>(null);
  const [calls, setCalls] = useState<WorkerTriggerCall[]>([]);
  const [expandedCall, setExpandedCall] = useState<number | null>(null);

  const fetchAll = async () => {
    try {
      const [t, ts] = await Promise.all([getWorkerTriggers(), getTokens()]);
      setTriggers(t || []);
      setTokens(ts || []);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchAll(); }, []);

  const resetForm = () => {
    setSlug('');
    setName('');
    setScript(SAMPLE_TRIGGER);
    setTokenID(0);
    setMethods(['POST']);
    setEnabled(true);
    setTimeoutSec(0);
    setSign(false);
    setEditing(null);
  };

  const startEdit = (tr: WorkerTrigger) => {
    setEditing(tr);
    setSlug(tr.slug);
    setName(tr.name);
    setScript(tr.script);
    setTokenID(tr.token_id);
    setMethods((tr.methods || 'POST').split(',').map((s) => s.trim().toUpperCase()).filter(Boolean));
    setEnabled(tr.enabled);
    setTimeoutSec(tr.timeout || 0);
    setShowCreate(true);
  };

  const toggleMethod = (m: string) => {
    setMethods((prev) => prev.includes(m) ? prev.filter((x) => x !== m) : [...prev, m]);
  };

  const handleSave = async () => {
    if (!name || !script) return;
    setError('');
    try {
      if (editing) {
        await updateWorkerTrigger(editing.id, { name, script, enabled, methods: methods.join(','), timeout: timeoutSec });
      } else {
        if (!slug || !tokenID) {
          setError(t('triggers.validation_required'));
          return;
        }
        const res = await createWorkerTrigger({
          slug, name, script, token_id: tokenID, enabled,
          methods: methods.join(','), timeout: timeoutSec, sign,
        });
        if (res.secret) setSecretReveal({ slug: res.trigger.slug, secret: res.secret });
      }
      setShowCreate(false);
      resetForm();
      fetchAll();
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handleDelete = async (id: number) => {
    try { await deleteWorkerTrigger(id); fetchAll(); } catch (err: any) { setError(err.message); }
  };

  const handleRotateSecret = async (tr: WorkerTrigger, doSign: boolean) => {
    try {
      const res = await rotateWorkerTriggerSecret(tr.id, doSign);
      if (res.secret) setSecretReveal({ slug: tr.slug, secret: res.secret });
      fetchAll();
    } catch (err: any) { setError(err.message); }
  };

  const showCalls = async (id: number) => {
    setCallsFor(id);
    setCalls([]);
    try {
      const data = await getWorkerTriggerCalls(id, 50);
      setCalls(data);
    } catch (err: any) { setError(err.message); }
  };

  const triggerURL = (slug: string) => `${window.location.origin}/api/triggers/${slug}`;

  const copyText = async (s: string) => { try { await navigator.clipboard.writeText(s); } catch {} };

  return (
    <div className="p-3 sm:p-4 lg:p-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between mb-6">
        <div>
          <h2 className="text-2xl font-bold text-white">{t('triggers.title')}</h2>
          <p className="text-gray-500 text-sm mt-1">{t('triggers.subtitle')}</p>
        </div>
        <button onClick={() => { resetForm(); setShowCreate(true); }} className="btn-primary w-full sm:w-auto">
          {t('triggers.create')}
        </button>
      </div>

      <div className="card mb-6 border-yellow-500/30 bg-yellow-500/5">
        <div className="flex items-start justify-between gap-3 flex-wrap">
          <div className="flex-1 min-w-[260px]">
            <h3 className="text-yellow-400 font-medium mb-2">{t('triggers.runtime_title')}</h3>
            <ul className="text-sm text-gray-400 space-y-1">
              <li>{t('triggers.runtime_owner')}</li>
              <li>{t('triggers.runtime_request')}</li>
              <li>{t('triggers.runtime_signature')}</li>
              <li>{t('triggers.runtime_ratelimit')}</li>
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

      {secretReveal && (
        <div className="card mb-6 border-emerald-500/30 bg-emerald-500/5">
          <div className="flex items-center justify-between gap-3 mb-3">
            <div>
              <h3 className="text-emerald-400 font-medium">{t('triggers.secret_title')}</h3>
              <p className="text-xs text-gray-500 mt-1">{secretReveal.slug}</p>
              <p className="text-xs text-yellow-400 mt-1">{t('webhooks.secret_warning')}</p>
            </div>
            <button onClick={() => setSecretReveal(null)} className="text-gray-500 hover:text-white">
              {t('tokens.dismiss')}
            </button>
          </div>
          <div className="flex items-start gap-3 rounded-xl border border-emerald-500/20 bg-black/30 p-3">
            <code className="flex-1 font-mono text-[13px] leading-6 break-all text-emerald-300 select-all">
              {secretReveal.secret}
            </code>
            <button onClick={() => copyText(secretReveal.secret)} className="shrink-0 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-3 py-1.5 text-xs text-emerald-300 hover:bg-emerald-500/20 transition-colors">
              {t('tokens.copy')}
            </button>
          </div>
        </div>
      )}

      {showCreate && (
        <div className="card mb-6">
          <h3 className="text-lg font-semibold text-white mb-4">{editing ? t('triggers.edit_title') : t('triggers.new_title')}</h3>
          <div className="space-y-3">
            {!editing && (
              <div>
                <label className="block text-sm text-gray-400 mb-1">{t('triggers.slug')}</label>
                <input className="input-field" placeholder="price-update" value={slug} onChange={(e) => setSlug(e.target.value)} />
                <p className="text-xs text-gray-600 mt-1">{t('triggers.slug_hint')}</p>
              </div>
            )}
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('triggers.name')}</label>
              <input className="input-field" value={name} onChange={(e) => setName(e.target.value)} />
            </div>
            {!editing && (
              <div>
                <label className="block text-sm text-gray-400 mb-1">{t('triggers.token')}</label>
                <select className="input-field" value={tokenID} onChange={(e) => setTokenID(parseInt(e.target.value))}>
                  <option value={0}>{t('triggers.no_token')}</option>
                  {tokens.map((tok) => (
                    <option key={tok.id} value={tok.id}>{tok.name} ({tok.type})</option>
                  ))}
                </select>
                <p className="text-xs text-gray-600 mt-1">{t('triggers.token_hint')}</p>
              </div>
            )}
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('triggers.methods')}</label>
              <div className="flex flex-wrap gap-2">
                {ALL_METHODS.map((m) => (
                  <label key={m} className={`flex items-center gap-1.5 rounded-md border px-3 py-1.5 cursor-pointer text-xs font-mono transition-colors ${
                    methods.includes(m)
                      ? 'bg-primary-500/10 border-primary-500/30 text-primary-300'
                      : 'border-gray-800 text-gray-500 hover:border-gray-700'
                  }`}>
                    <input type="checkbox" className="hidden" checked={methods.includes(m)} onChange={() => toggleMethod(m)} />
                    {m}
                  </label>
                ))}
              </div>
            </div>
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('triggers.script')}</label>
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
                <input type="number" className="input-field" value={timeoutSec} onChange={(e) => setTimeoutSec(parseInt(e.target.value) || 0)} placeholder="0 = site default" />
              </div>
              <label className="flex items-center gap-2 text-sm text-gray-300 sm:pt-7">
                <input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.target.checked)} />
                {t('worker.enabled')}
              </label>
              {!editing && (
                <label className="flex items-center gap-2 text-sm text-gray-300 sm:pt-7">
                  <input type="checkbox" checked={sign} onChange={(e) => setSign(e.target.checked)} />
                  {t('triggers.require_signature')}
                </label>
              )}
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
          {triggers.map((tr) => {
            const url = triggerURL(tr.slug);
            return (
              <div key={tr.id} className="card">
                <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2 flex-wrap">
                      <span className="font-medium text-white">{tr.name}</span>
                      <span className={`text-xs px-2 py-0.5 rounded-full ${tr.enabled ? 'bg-emerald-500/20 text-emerald-400' : 'bg-gray-700 text-gray-400'}`}>
                        {tr.enabled ? t('webhooks.on') : t('webhooks.off')}
                      </span>
                      {tr.has_secret && (
                        <span className="text-xs px-2 py-0.5 rounded-full bg-purple-500/15 text-purple-300">{t('triggers.signed')}</span>
                      )}
                      {tr.last_status && (
                        <span className={`text-xs px-2 py-0.5 rounded-full ${
                          tr.last_status === 'ok' ? 'bg-emerald-500/15 text-emerald-300'
                            : tr.last_status === 'denied' ? 'bg-red-500/15 text-red-300'
                            : tr.last_status === 'timeout' ? 'bg-yellow-500/15 text-yellow-300'
                            : 'bg-red-500/15 text-red-300'
                        }`}>
                          {tr.last_status}
                        </span>
                      )}
                      <span className="text-xs text-gray-500">· {t('triggers.calls')}: {tr.call_count}</span>
                    </div>
                    <div className="mt-2 flex items-center gap-2">
                      <code className="flex-1 min-w-0 rounded-lg border border-gray-800 bg-black/30 px-3 py-2 text-xs text-emerald-300 font-mono break-all">
                        {url}
                      </code>
                      <button onClick={() => copyText(url)} className="rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-3 py-2 text-xs text-emerald-300 hover:bg-emerald-500/20 transition-colors">
                        {t('tokens.copy')}
                      </button>
                    </div>
                    <div className="mt-1 text-xs text-gray-500 font-mono">{tr.methods}</div>
                    {tr.last_error && <p className="mt-1 text-xs text-red-400 break-words">{tr.last_error}</p>}
                  </div>
                  <div className="flex flex-wrap gap-2 shrink-0">
                    <button onClick={() => showCalls(tr.id)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-300 hover:border-primary-500/40 hover:text-primary-400 transition-colors">
                      {t('triggers.history')}
                    </button>
                    <button onClick={() => handleRotateSecret(tr, true)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-300 hover:border-primary-500/40 hover:text-primary-400 transition-colors">
                      {tr.has_secret ? t('triggers.rotate') : t('triggers.add_secret')}
                    </button>
                    {tr.has_secret && (
                      <button onClick={() => handleRotateSecret(tr, false)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-500 hover:border-yellow-500/40 hover:text-yellow-400 transition-colors">
                        {t('triggers.clear_secret')}
                      </button>
                    )}
                    <button onClick={() => startEdit(tr)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-300 hover:border-primary-500/40 hover:text-primary-400 transition-colors">
                      {t('worker.edit')}
                    </button>
                    <button onClick={() => handleDelete(tr.id)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-500 hover:border-red-500/40 hover:text-red-400 transition-colors">
                      {t('tokens.delete')}
                    </button>
                  </div>
                </div>

                {callsFor === tr.id && (
                  <div className="mt-4 rounded-lg border border-gray-800 bg-black/30 p-3">
                    <div className="flex items-center justify-between mb-2">
                      <span className="text-xs text-gray-500 uppercase tracking-wide">{t('triggers.recent_calls')}</span>
                      <button onClick={() => setCallsFor(null)} className="text-xs text-gray-500 hover:text-white">×</button>
                    </div>
                    {calls.length === 0 ? (
                      <p className="text-xs text-gray-600 py-2">{t('triggers.no_calls')}</p>
                    ) : (
                      <div className="overflow-x-auto">
                        <table className="w-full text-xs">
                          <thead>
                            <tr className="text-left text-gray-500 border-b border-gray-800">
                              <th className="py-1.5 pr-3">{t('worker.when')}</th>
                              <th className="py-1.5 pr-3">{t('triggers.method')}</th>
                              <th className="py-1.5 pr-3">HTTP</th>
                              <th className="py-1.5 pr-3">{t('worker.status')}</th>
                              <th className="py-1.5 pr-3">{t('triggers.from')}</th>
                              <th className="py-1.5 pr-3">{t('worker.duration')}</th>
                              <th className="py-1.5 pr-3">{t('webhooks.error')}</th>
                            </tr>
                          </thead>
                          <tbody>
                            {calls.map((c) => (
                              <Fragment key={c.id}>
                                <tr
                                  className="border-b border-gray-800/40 cursor-pointer hover:bg-gray-800/30"
                                  onClick={() => setExpandedCall(expandedCall === c.id ? null : c.id)}
                                >
                                  <td className="py-1.5 pr-3 text-gray-500">
                                    <span className="mr-1 text-gray-600">{expandedCall === c.id ? '▾' : '▸'}</span>
                                    {new Date(c.started_at).toLocaleString()}
                                  </td>
                                  <td className="py-1.5 pr-3 font-mono text-emerald-300">{c.method}</td>
                                  <td className={`py-1.5 pr-3 ${c.status_code >= 200 && c.status_code < 300 ? 'text-emerald-400' : 'text-red-400'}`}>{c.status_code || '—'}</td>
                                  <td className={`py-1.5 pr-3 ${
                                    c.status === 'ok' ? 'text-emerald-400'
                                      : c.status === 'denied' ? 'text-red-400'
                                      : c.status === 'timeout' ? 'text-yellow-400'
                                      : 'text-red-400'
                                  }`}>{c.status}</td>
                                  <td className="py-1.5 pr-3 text-gray-400 font-mono">{c.remote_ip}</td>
                                  <td className="py-1.5 pr-3 text-gray-400">{c.duration_ms}ms</td>
                                  <td className="py-1.5 pr-3 text-red-400 max-w-[280px] truncate" title={c.error}>{c.error || '—'}</td>
                                </tr>
                                {expandedCall === c.id && (
                                  <tr className="border-b border-gray-800/40 bg-black/40">
                                    <td colSpan={7} className="py-2 px-3">
                                      {c.logs ? (
                                        <div>
                                          <p className="text-[10px] uppercase tracking-wide text-gray-500 mb-1">{t('worker.logs')}</p>
                                          <pre className="whitespace-pre-wrap break-all text-[11px] leading-5 text-gray-300 font-mono max-h-60 overflow-y-auto">{c.logs}</pre>
                                        </div>
                                      ) : (
                                        <p className="text-xs text-gray-600">{t('worker.no_output')}</p>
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
            );
          })}
          {triggers.length === 0 && <div className="card p-6 text-center text-sm text-gray-500">{t('triggers.empty')}</div>}
        </div>
      )}
    </div>
  );
}
