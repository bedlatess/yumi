import { useEffect, useState } from 'react';
import { getTokens, createToken, deleteToken, getTokenCapabilities } from '../services/api';
import { useI18n } from '../i18n/I18nContext';
import type { Token, CapabilityDescriptor } from '../types';

export default function Tokens() {
  const { t } = useI18n();
  const [tokens, setTokens] = useState<Token[]>([]);
  const [caps, setCaps] = useState<CapabilityDescriptor[]>([]);
  const [loading, setLoading] = useState(true);
  const [showCreate, setShowCreate] = useState(false);
  const [name, setName] = useState('');
  const [type, setType] = useState<'full' | 'restricted'>('restricted');
  const [expiresIn, setExpiresIn] = useState(0);
  const [selectedCaps, setSelectedCaps] = useState<string[]>([]);
  const [newToken, setNewToken] = useState<Token | null>(null);
  const [error, setError] = useState('');

  const fetchTokens = async () => {
    try {
      const data = await getTokens();
      setTokens(data);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchTokens();
    getTokenCapabilities().then(setCaps).catch(() => setCaps([]));
  }, []);

  const toggleCap = (name: string) => {
    setSelectedCaps((prev) =>
      prev.includes(name) ? prev.filter((c) => c !== name) : [...prev, name]
    );
  };

  const handleCreate = async () => {
    if (!name) return;
    setError('');
    try {
      const token = await createToken(name, type, expiresIn, selectedCaps.length > 0 ? selectedCaps : undefined);
      setNewToken(token);
      setName('');
      setSelectedCaps([]);
      setShowCreate(false);
      fetchTokens();
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await deleteToken(id);
      fetchTokens();
    } catch (err: any) {
      setError(err.message);
    }
  };

  const copyToken = async (token: string) => {
    try {
      await navigator.clipboard.writeText(token);
    } catch {
    }
  };

  const renderCapBadges = (capList: string[] | undefined) => {
    if (!capList || capList.length === 0) {
      return <span className="text-xs text-gray-600">—</span>;
    }
    return (
      <div className="flex flex-wrap gap-1">
        {capList.map((c) => (
          <span
            key={c}
            className={`text-[10px] px-1.5 py-0.5 rounded ${
              c === 'admin'
                ? 'bg-purple-500/20 text-purple-300 border border-purple-500/30'
                : 'bg-gray-800 text-gray-400 border border-gray-700'
            }`}
          >
            {c}
          </span>
        ))}
      </div>
    );
  };

  return (
    <div className="p-3 sm:p-4 lg:p-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between mb-6">
        <div>
          <h2 className="text-2xl font-bold text-white">{t('tokens.title')}</h2>
          <p className="text-gray-500 text-sm mt-1">{t('tokens.subtitle')}</p>
        </div>
        <button onClick={() => setShowCreate(true)} className="btn-primary w-full sm:w-auto">
          {t('tokens.create')}
        </button>
      </div>

      {/* Token security notice */}
      <div className="card mb-6 border-yellow-500/30 bg-yellow-500/5">
        <h3 className="text-yellow-400 font-medium mb-2">{t('tokens.security_title')}</h3>
        <ul className="text-sm text-gray-400 space-y-1">
          <li><strong>{t('tokens.type_full')}</strong> — {t('tokens.security_full')}</li>
          <li><strong>{t('tokens.type_restricted')}</strong> — {t('tokens.security_restricted')}</li>
          <li className="text-gray-500 text-xs pt-1">{t('tokens.cap_hint')}</li>
        </ul>
      </div>

      {newToken && (
        <div className="card mb-6 border-emerald-500/30 bg-emerald-500/5">
          <div className="flex items-center justify-between gap-3 mb-3">
            <div>
              <h3 className="text-emerald-400 font-medium">{t('tokens.created_title')}</h3>
              <p className="text-xs text-gray-500 mt-1">{newToken.name}</p>
            </div>
            <button
              onClick={() => setNewToken(null)}
              className="text-gray-500 hover:text-white"
            >
              {t('tokens.dismiss')}
            </button>
          </div>
          <div className="flex items-start gap-3 rounded-xl border border-emerald-500/20 bg-black/30 p-3">
            <code className="flex-1 font-mono text-[13px] leading-6 break-all text-emerald-300 select-all">
              {newToken.token}
            </code>
            <button
              onClick={() => copyToken(newToken.token)}
              className="shrink-0 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-3 py-1.5 text-xs text-emerald-300 hover:bg-emerald-500/20 transition-colors"
            >
              {t('tokens.copy')}
            </button>
          </div>
        </div>
      )}

      {/* Create Form */}
      {showCreate && (
        <div className="card mb-6">
          <h3 className="text-lg font-semibold text-white mb-4">{t('tokens.new_title')}</h3>
          <div className="space-y-3">
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('tokens.name')}</label>
              <input
                className="input-field"
                placeholder={t('tokens.name_placeholder')}
                value={name}
                onChange={(e) => setName(e.target.value)}
              />
            </div>
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('tokens.type')}</label>
              <select
                className="input-field"
                value={type}
                onChange={(e) => setType(e.target.value as 'full' | 'restricted')}
              >
                <option value="full">{t('tokens.type_full')}</option>
                <option value="restricted">{t('tokens.type_restricted')}</option>
              </select>
            </div>
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('tokens.expires')}</label>
              <input
                type="number"
                className="input-field"
                value={expiresIn}
                onChange={(e) => setExpiresIn(parseInt(e.target.value) || 0)}
              />
            </div>
            <div>
              <div className="flex items-center justify-between mb-2">
                <label className="block text-sm text-gray-400">{t('tokens.capabilities')}</label>
                <span className="text-xs text-gray-600">
                  {selectedCaps.length > 0
                    ? t('tokens.cap_selected').replace('{n}', String(selectedCaps.length))
                    : t('tokens.cap_default')}
                </span>
              </div>
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-1.5 max-h-64 overflow-y-auto rounded-lg border border-gray-800 bg-black/30 p-2">
                {caps.map((cap) => (
                  <label
                    key={cap.name}
                    className={`flex items-start gap-2 rounded-md p-2 cursor-pointer transition-colors ${
                      selectedCaps.includes(cap.name)
                        ? 'bg-primary-500/10 border border-primary-500/30'
                        : 'border border-transparent hover:bg-gray-800/40'
                    }`}
                  >
                    <input
                      type="checkbox"
                      className="mt-0.5"
                      checked={selectedCaps.includes(cap.name)}
                      onChange={() => toggleCap(cap.name)}
                    />
                    <div className="min-w-0 flex-1">
                      <code className="text-xs text-emerald-300 font-mono">{cap.name}</code>
                      <p className="text-xs text-gray-500 mt-0.5 leading-snug">{cap.description}</p>
                    </div>
                  </label>
                ))}
                {caps.length === 0 && <div className="text-xs text-gray-600 p-2">{t('tokens.cap_loading')}</div>}
              </div>
            </div>
            {error && <p className="text-red-400 text-sm">{error}</p>}
            <div className="flex flex-col gap-2 pt-2 sm:flex-row">
              <button onClick={handleCreate} className="btn-primary">
                {t('tokens.create_btn')}
              </button>
              <button
                onClick={() => setShowCreate(false)}
                className="px-4 py-2 text-gray-400 hover:text-white transition-colors"
              >
                {t('tokens.cancel')}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Token List */}
      {loading ? (
        <div className="flex justify-center py-12">
          <div className="animate-spin w-8 h-8 border-2 border-primary-500 border-t-transparent rounded-full" />
        </div>
      ) : (
        <>
          <div className="space-y-3 md:hidden">
            {tokens.map((tok) => (
              <div key={tok.id} className="card">
                <div className="flex items-start justify-between gap-3">
                  <div className="min-w-0">
                    <div className="font-medium text-white break-words">{tok.name}</div>
                    <div className="mt-1 text-xs text-gray-500">
                      {new Date(tok.created_at).toLocaleDateString()} · {tok.expires_at ? new Date(tok.expires_at).toLocaleDateString() : t('tokens.never')}
                    </div>
                  </div>
                  <span className={`shrink-0 text-xs px-2 py-0.5 rounded-full ${tok.type === 'full' ? 'bg-purple-500/20 text-purple-400' : 'bg-blue-500/20 text-blue-400'}`}>
                    {tok.type}
                  </span>
                </div>
                <div className="mt-2">{renderCapBadges(tok.capabilities)}</div>
                <code className="mt-3 block rounded-lg border border-gray-800 bg-black/30 px-3 py-2 font-mono text-[12px] leading-5 break-all text-emerald-300 select-all">
                  {tok.token}
                </code>
                <div className="mt-3 flex gap-2">
                  <button onClick={() => copyToken(tok.token)} className="flex-1 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-3 py-2 text-xs text-emerald-300 transition-colors hover:bg-emerald-500/20">
                    {t('tokens.copy')}
                  </button>
                  <button onClick={() => handleDelete(tok.id)} className="rounded-lg border border-gray-800 px-3 py-2 text-xs text-gray-500 transition-colors hover:border-red-500/40 hover:text-red-400">
                    {t('tokens.delete')}
                  </button>
                </div>
              </div>
            ))}
            {tokens.length === 0 && <div className="card p-6 text-center text-sm text-gray-500">{t('tokens.empty')}</div>}
          </div>
          <div className="card hidden overflow-hidden md:block">
            <div className="overflow-x-auto">
              <table className="w-full min-w-[860px]">
            <thead>
              <tr className="text-left text-xs text-gray-500 uppercase border-b border-gray-800">
                <th className="p-3 font-medium">{t('tokens.table_name')}</th>
                <th className="p-3 font-medium">{t('tokens.table_type')}</th>
                <th className="p-3 font-medium">{t('tokens.table_caps')}</th>
                <th className="p-3 font-medium">{t('tokens.table_token')}</th>
                <th className="p-3 font-medium">{t('tokens.table_created')}</th>
                <th className="p-3 font-medium">{t('tokens.table_expires')}</th>
                <th className="p-3 font-medium"></th>
              </tr>
            </thead>
            <tbody>
              {tokens.map((tok) => (
                <tr key={tok.id} className="border-b border-gray-800/50 hover:bg-gray-800/30">
                  <td className="p-3 text-sm text-white">{tok.name}</td>
                  <td className="p-3">
                    <span
                      className={`text-xs px-2 py-0.5 rounded-full ${
                        tok.type === 'full'
                          ? 'bg-purple-500/20 text-purple-400'
                          : 'bg-blue-500/20 text-blue-400'
                      }`}
                    >
                      {tok.type}
                    </span>
                  </td>
                  <td className="p-3">{renderCapBadges(tok.capabilities)}</td>
                  <td className="p-3">
                    <div className="flex items-center gap-2 min-w-0">
                      <code className="flex-1 min-w-0 rounded-lg border border-gray-800 bg-black/30 px-3 py-2 text-sm text-emerald-300 font-mono break-all">
                        {tok.token}
                      </code>
                      <button
                        onClick={() => copyToken(tok.token)}
                        className="rounded-lg border border-gray-800 px-3 py-2 text-xs text-gray-400 hover:text-white hover:border-emerald-500/40 hover:bg-emerald-500/10 transition-colors"
                      >
                        {t('tokens.copy')}
                      </button>
                    </div>
                  </td>
                  <td className="p-3 text-sm text-gray-500">
                    {new Date(tok.created_at).toLocaleDateString()}
                  </td>
                  <td className="p-3 text-sm text-gray-500">
                    {tok.expires_at
                      ? new Date(tok.expires_at).toLocaleDateString()
                      : t('tokens.never')}
                  </td>
                  <td className="p-3">
                    <button
                      onClick={() => handleDelete(tok.id)}
                      className="text-xs text-gray-500 hover:text-red-400 transition-colors"
                    >
                      {t('tokens.delete')}
                    </button>
                  </td>
                </tr>
              ))}
              {tokens.length === 0 && (
                <tr>
                  <td colSpan={7} className="p-6 text-center text-gray-500 text-sm">
                    {t('tokens.empty')}
                  </td>
                </tr>
              )}
            </tbody>
              </table>
            </div>
          </div>
        </>
      )}
    </div>
  );
}
