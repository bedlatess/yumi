import { useEffect, useState } from 'react';
import {
  getWebhooks,
  createWebhook,
  updateWebhook,
  deleteWebhook,
  testWebhook,
  getWebhookDeliveries,
} from '../services/api';
import { useI18n } from '../i18n/I18nContext';
import type { Webhook, WebhookDelivery } from '../types';

const ALL_EVENTS = ['agent.online', 'agent.offline', 'ping.up', 'ping.down'];

export default function Webhooks() {
  const { t } = useI18n();
  const [webhooks, setWebhooks] = useState<Webhook[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [showCreate, setShowCreate] = useState(false);

  const [name, setName] = useState('');
  const [url, setUrl] = useState('');
  const [events, setEvents] = useState<string[]>([...ALL_EVENTS]);
  const [enabled, setEnabled] = useState(true);

  const [createdSecret, setCreatedSecret] = useState<{ name: string; secret: string } | null>(null);
  const [deliveriesFor, setDeliveriesFor] = useState<number | null>(null);
  const [deliveries, setDeliveries] = useState<WebhookDelivery[]>([]);

  const fetchAll = async () => {
    try {
      const data = await getWebhooks();
      setWebhooks(data.webhooks || []);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchAll();
  }, []);

  const toggleEvent = (e: string) => {
    setEvents((prev) => (prev.includes(e) ? prev.filter((x) => x !== e) : [...prev, e]));
  };

  const handleCreate = async () => {
    if (!name || !url) return;
    setError('');
    try {
      const res = await createWebhook({ name, url, events, enabled });
      setCreatedSecret({ name: res.webhook.name, secret: res.secret });
      setName('');
      setUrl('');
      setEvents([...ALL_EVENTS]);
      setEnabled(true);
      setShowCreate(false);
      fetchAll();
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handleToggleEnabled = async (w: Webhook) => {
    try {
      await updateWebhook(w.id, { name: w.name, url: w.url, events: w.events || [], enabled: !w.enabled });
      fetchAll();
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await deleteWebhook(id);
      fetchAll();
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handleTest = async (id: number) => {
    try {
      await testWebhook(id);
    } catch (err: any) {
      setError(err.message);
    }
  };

  const showDeliveries = async (id: number) => {
    setDeliveriesFor(id);
    setDeliveries([]);
    try {
      const data = await getWebhookDeliveries(id, 50);
      setDeliveries(data);
    } catch (err: any) {
      setError(err.message);
    }
  };

  const copyText = async (s: string) => {
    try {
      await navigator.clipboard.writeText(s);
    } catch {}
  };

  return (
    <div className="p-3 sm:p-4 lg:p-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between mb-6">
        <div>
          <h2 className="text-2xl font-bold text-white">{t('webhooks.title')}</h2>
          <p className="text-gray-500 text-sm mt-1">{t('webhooks.subtitle')}</p>
        </div>
        <button onClick={() => setShowCreate(true)} className="btn-primary w-full sm:w-auto">
          {t('webhooks.create')}
        </button>
      </div>

      {error && <div className="card mb-4 border-red-500/30 bg-red-500/5 text-sm text-red-300">{error}</div>}

      {createdSecret && (
        <div className="card mb-6 border-emerald-500/30 bg-emerald-500/5">
          <div className="flex items-center justify-between gap-3 mb-3">
            <div>
              <h3 className="text-emerald-400 font-medium">{t('webhooks.secret_title')}</h3>
              <p className="text-xs text-gray-500 mt-1">{createdSecret.name}</p>
              <p className="text-xs text-yellow-400 mt-1">{t('webhooks.secret_warning')}</p>
            </div>
            <button onClick={() => setCreatedSecret(null)} className="text-gray-500 hover:text-white">
              {t('tokens.dismiss')}
            </button>
          </div>
          <div className="flex items-start gap-3 rounded-xl border border-emerald-500/20 bg-black/30 p-3">
            <code className="flex-1 font-mono text-[13px] leading-6 break-all text-emerald-300 select-all">
              {createdSecret.secret}
            </code>
            <button
              onClick={() => copyText(createdSecret.secret)}
              className="shrink-0 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-3 py-1.5 text-xs text-emerald-300 hover:bg-emerald-500/20 transition-colors"
            >
              {t('tokens.copy')}
            </button>
          </div>
        </div>
      )}

      {showCreate && (
        <div className="card mb-6">
          <h3 className="text-lg font-semibold text-white mb-4">{t('webhooks.new_title')}</h3>
          <div className="space-y-3">
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('webhooks.name')}</label>
              <input className="input-field" value={name} onChange={(e) => setName(e.target.value)} />
            </div>
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('webhooks.url')}</label>
              <input className="input-field" placeholder="https://example.com/yumi-events" value={url} onChange={(e) => setUrl(e.target.value)} />
            </div>
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('webhooks.events')}</label>
              <div className="grid grid-cols-2 gap-1.5 rounded-lg border border-gray-800 bg-black/30 p-2">
                {ALL_EVENTS.map((e) => (
                  <label
                    key={e}
                    className={`flex items-center gap-2 rounded-md p-2 cursor-pointer transition-colors ${
                      events.includes(e)
                        ? 'bg-primary-500/10 border border-primary-500/30'
                        : 'border border-transparent hover:bg-gray-800/40'
                    }`}
                  >
                    <input type="checkbox" checked={events.includes(e)} onChange={() => toggleEvent(e)} />
                    <code className="text-xs text-emerald-300 font-mono">{e}</code>
                  </label>
                ))}
              </div>
            </div>
            <label className="flex items-center gap-2 text-sm text-gray-300">
              <input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.target.checked)} />
              {t('webhooks.enabled')}
            </label>
            <div className="flex flex-col gap-2 pt-2 sm:flex-row">
              <button onClick={handleCreate} className="btn-primary">{t('tokens.create_btn')}</button>
              <button onClick={() => setShowCreate(false)} className="px-4 py-2 text-gray-400 hover:text-white transition-colors">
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
          {webhooks.map((w) => (
            <div key={w.id} className="card">
              <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2 flex-wrap">
                    <span className="font-medium text-white break-words">{w.name}</span>
                    <span className={`text-xs px-2 py-0.5 rounded-full ${w.enabled ? 'bg-emerald-500/20 text-emerald-400' : 'bg-gray-700 text-gray-400'}`}>
                      {w.enabled ? t('webhooks.on') : t('webhooks.off')}
                    </span>
                    {w.last_status > 0 && (
                      <span
                        className={`text-xs px-2 py-0.5 rounded-full ${
                          w.last_status >= 200 && w.last_status < 300
                            ? 'bg-emerald-500/15 text-emerald-300'
                            : 'bg-red-500/15 text-red-300'
                        }`}
                      >
                        {t('webhooks.last')}: {w.last_status}
                      </span>
                    )}
                  </div>
                  <code className="mt-1 block text-xs text-gray-400 font-mono break-all">{w.url}</code>
                  <div className="mt-2 flex flex-wrap gap-1">
                    {(w.events || ['*']).map((e) => (
                      <span key={e} className="text-[10px] px-1.5 py-0.5 rounded bg-gray-800 text-gray-400 border border-gray-700">
                        {e}
                      </span>
                    ))}
                  </div>
                  {w.last_error && (
                    <p className="mt-2 text-xs text-red-400 break-words">{w.last_error}</p>
                  )}
                </div>
                <div className="flex flex-wrap gap-2 shrink-0">
                  <button onClick={() => handleTest(w.id)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-300 hover:border-primary-500/40 hover:text-primary-400 transition-colors">
                    {t('webhooks.test')}
                  </button>
                  <button onClick={() => showDeliveries(w.id)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-300 hover:border-primary-500/40 hover:text-primary-400 transition-colors">
                    {t('webhooks.deliveries')}
                  </button>
                  <button onClick={() => handleToggleEnabled(w)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-300 hover:border-primary-500/40 hover:text-primary-400 transition-colors">
                    {w.enabled ? t('webhooks.pause') : t('webhooks.resume')}
                  </button>
                  <button onClick={() => handleDelete(w.id)} className="rounded-lg border border-gray-800 px-3 py-1.5 text-xs text-gray-500 hover:border-red-500/40 hover:text-red-400 transition-colors">
                    {t('tokens.delete')}
                  </button>
                </div>
              </div>

              {deliveriesFor === w.id && (
                <div className="mt-4 rounded-lg border border-gray-800 bg-black/30 p-3">
                  <div className="flex items-center justify-between mb-2">
                    <span className="text-xs text-gray-500 uppercase tracking-wide">{t('webhooks.delivery_log')}</span>
                    <button onClick={() => setDeliveriesFor(null)} className="text-xs text-gray-500 hover:text-white">×</button>
                  </div>
                  {deliveries.length === 0 ? (
                    <p className="text-xs text-gray-600 py-2">{t('webhooks.no_deliveries')}</p>
                  ) : (
                    <div className="overflow-x-auto">
                      <table className="w-full text-xs">
                        <thead>
                          <tr className="text-left text-gray-500 border-b border-gray-800">
                            <th className="py-1.5 pr-3">{t('webhooks.event')}</th>
                            <th className="py-1.5 pr-3">{t('webhooks.status')}</th>
                            <th className="py-1.5 pr-3">{t('webhooks.attempts')}</th>
                            <th className="py-1.5 pr-3">{t('webhooks.error')}</th>
                            <th className="py-1.5">{t('webhooks.when')}</th>
                          </tr>
                        </thead>
                        <tbody>
                          {deliveries.map((d) => (
                            <tr key={d.id} className="border-b border-gray-800/40">
                              <td className="py-1.5 pr-3 font-mono text-emerald-300">{d.event_type}</td>
                              <td className={`py-1.5 pr-3 ${d.status_code >= 200 && d.status_code < 300 ? 'text-emerald-400' : 'text-red-400'}`}>
                                {d.status_code || '—'}
                              </td>
                              <td className="py-1.5 pr-3 text-gray-400">{d.attempts}</td>
                              <td className="py-1.5 pr-3 text-red-400 max-w-[280px] truncate" title={d.error}>{d.error || '—'}</td>
                              <td className="py-1.5 text-gray-500">{new Date(d.created_at).toLocaleString()}</td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  )}
                </div>
              )}
            </div>
          ))}
          {webhooks.length === 0 && <div className="card p-6 text-center text-sm text-gray-500">{t('webhooks.empty')}</div>}
        </div>
      )}
    </div>
  );
}
