import { useCallback, useEffect, useState } from 'react';
import { createTelegramBot, getTelegramBots, testTelegramBot } from '../services/api';
import { IconPlus, IconTelegram, IconX } from '../components/Icons';
import type { TelegramBot, TelegramBotInput } from '../types';

const emptyForm: TelegramBotInput = {
  name: '',
  bot_username: '',
  owner_username: '',
  chat_id: '',
  api_token: '',
};

export default function TelegramBots() {
  const [bots, setBots] = useState<TelegramBot[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [showForm, setShowForm] = useState(false);
  const [saving, setSaving] = useState(false);
  const [testingId, setTestingId] = useState<number | null>(null);
  const [form, setForm] = useState<TelegramBotInput>(emptyForm);

  const fetchBots = useCallback(async () => {
    try {
      const data = await getTelegramBots();
      setBots(data);
      setError('');
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { fetchBots(); }, [fetchBots]);

  const openCreate = () => {
    setForm(emptyForm);
    setShowForm(true);
  };

  const handleCreate = async () => {
    if (!form.name || !form.bot_username || !form.owner_username || !form.api_token) {
      setError('请填写机器人名称、Bot username、Telegram 用户名和官方 API Token');
      return;
    }
    setSaving(true);
    setError('');
    try {
      await createTelegramBot(form);
      setShowForm(false);
      setForm(emptyForm);
      await fetchBots();
    } catch (err: any) {
      setError(err.message);
    } finally {
      setSaving(false);
    }
  };

  const handleTest = async (id: number) => {
    setTestingId(id);
    setError('');
    try {
      await testTelegramBot(id);
      await fetchBots();
    } catch (err: any) {
      setError(err.message);
      await fetchBots();
    } finally {
      setTestingId(null);
    }
  };

  return (
    <div className="mx-auto max-w-5xl p-3 sm:p-4 lg:p-6">
      <div className="mb-6 flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <div className="flex items-center gap-2 text-primary-400">
            <IconTelegram size={18} />
            <span className="text-xs font-semibold uppercase tracking-[0.35em]">Telegram Binding</span>
          </div>
          <h2 className="mt-2 text-2xl font-bold text-white">Telegram 机器人绑定</h2>
          <p className="mt-1 text-sm text-gray-500">仪表盘只负责添加机器人和发送测试消息；菜单、命令、监控和预警功能统一放在 tgbot 独立控制台。</p>
        </div>
        <button onClick={openCreate} className="inline-flex items-center justify-center gap-2 btn-primary">
          <IconPlus size={15} /> Add Bot
        </button>
      </div>

      {error && (
        <div className="mb-4 flex items-center justify-between rounded-lg border border-red-500/30 bg-red-500/10 p-3 text-sm text-red-300">
          <span>{error}</span>
          <button onClick={() => setError('')} className="text-red-300/70 hover:text-white"><IconX size={14} /></button>
        </div>
      )}

      {loading ? (
        <div className="card flex h-40 items-center justify-center"><div className="h-7 w-7 animate-spin rounded-full border-2 border-primary-500 border-t-transparent" /></div>
      ) : bots.length === 0 ? (
        <div className="card py-12 text-center">
          <p className="mb-4 text-sm text-gray-500">还没有绑定 Telegram 机器人。</p>
          <button onClick={openCreate} className="btn-primary">Add first bot</button>
        </div>
      ) : (
        <div className="grid gap-3 md:grid-cols-2">
          {bots.map((bot) => (
            <div key={bot.id} className="card">
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0">
                  <h3 className="truncate font-semibold text-white">{bot.name}</h3>
                  <p className="mt-1 font-mono text-xs text-cyan-300">@{bot.bot_username}</p>
                  <p className="mt-1 text-xs text-gray-500">Owner @{bot.owner_username}</p>
                </div>
                <span className="rounded-full bg-gray-800 px-2 py-0.5 font-mono text-xs text-gray-400">{bot.token_preview || 'token hidden'}</span>
              </div>

              <div className="mt-4 space-y-2 rounded-xl border border-gray-800 bg-black/20 p-3 text-xs text-gray-400">
                <div>Chat ID: <span className="font-mono text-gray-300">{bot.chat_id || '未填写'}</span></div>
                {bot.last_test_at && <div>Last test: <span className="text-emerald-300">{new Date(bot.last_test_at).toLocaleString()}</span></div>}
                {bot.last_error && <div className="text-red-300">Last error: {bot.last_error}</div>}
              </div>

              <button
                onClick={() => handleTest(bot.id)}
                disabled={testingId === bot.id}
                className="mt-4 w-full rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-3 py-2 text-sm text-emerald-300 transition-colors hover:bg-emerald-500/20 disabled:opacity-50"
              >
                {testingId === bot.id ? 'Sending...' : 'Send Test'}
              </button>
            </div>
          ))}
        </div>
      )}

      {showForm && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4" onClick={() => setShowForm(false)}>
          <div className="card max-h-[92vh] w-full max-w-xl overflow-y-auto" onClick={(e) => e.stopPropagation()}>
            <h3 className="mb-4 text-lg font-semibold text-white">Add Telegram Bot</h3>
            <div className="grid gap-3 md:grid-cols-2">
              <Field label="Name" value={form.name} onChange={(value) => setForm({ ...form, name: value })} placeholder="Ops alarm bot" />
              <Field label="Bot username" value={form.bot_username} onChange={(value) => setForm({ ...form, bot_username: value })} placeholder="@my_yumi_bot" />
              <Field label="Telegram username" value={form.owner_username} onChange={(value) => setForm({ ...form, owner_username: value })} placeholder="@admin" />
              <Field label="Chat ID" value={form.chat_id || ''} onChange={(value) => setForm({ ...form, chat_id: value })} placeholder="123456789 or -100..." />
              <div className="md:col-span-2">
                <Field label="Official API Token" value={form.api_token || ''} onChange={(value) => setForm({ ...form, api_token: value })} placeholder="123456:ABC-DEF..." type="password" />
              </div>
            </div>
            <div className="mt-5 flex flex-col gap-2 sm:flex-row">
              <button onClick={handleCreate} disabled={saving} className="btn-primary flex-1">{saving ? 'Saving...' : 'Create bot'}</button>
              <button onClick={() => setShowForm(false)} className="rounded-lg border border-gray-700 px-4 py-2 text-sm text-gray-400 hover:text-white">Cancel</button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

function Field({ label, value, onChange, placeholder, type = 'text' }: { label: string; value: string; onChange: (value: string) => void; placeholder?: string; type?: string }) {
  return <label className="block"><span className="mb-1 block text-sm text-gray-400">{label}</span><input className="input-field" type={type} value={value} onChange={(e) => onChange(e.target.value)} placeholder={placeholder} /></label>;
}
