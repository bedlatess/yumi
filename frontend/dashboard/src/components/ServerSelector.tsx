import { useState } from 'react';
import { useServerStore } from '../store/useServerStore';
import { login as apiLogin, getServerInfo } from '../services/api';
import { useI18n } from '../i18n/I18nContext';

export default function ServerSelector() {
  const { t } = useI18n();
  const { servers, current, addServer, removeServer, switchServer } = useServerStore();
  const [showAdd, setShowAdd] = useState(false);
  const [name, setName] = useState('');
  const [url, setUrl] = useState('');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [adding, setAdding] = useState(false);
  const [step, setStep] = useState<'url' | 'auth'>('url');

  const handleVerifyUrl = async () => {
    if (!url) return;
    setError('');
    try {
      await getServerInfo(url);
      setStep('auth');
    } catch {
      setError(t('server.unreachable'));
    }
  };

  const handleLogin = async () => {
    if (!username || !password) return;
    setError('');
    setAdding(true);
    try {
      const result = await apiLogin(username, password, url);
      const serverName = name || new URL(url).hostname;
      addServer(serverName, url, result.token);
      setName('');
      setUrl('');
      setUsername('');
      setPassword('');
      setShowAdd(false);
      setStep('url');
    } catch (err: any) {
      setError(err.message || t('server.login_failed'));
    } finally {
      setAdding(false);
    }
  };

  if (servers.length === 0 && !showAdd) {
    return (
      <div className="px-5 py-4">
        <p className="text-sm text-gray-500 mb-3">{t('server.no_servers')}</p>
        <button onClick={() => setShowAdd(true)} className="w-full px-3 py-2 text-sm bg-primary-500 hover:bg-primary-600 text-white rounded-lg transition-colors">
          {t('server.add')}
        </button>
      </div>
    );
  }

  return (
    <div className="px-3 py-3 border-b border-gray-800">
      <div className="flex items-center justify-between mb-2 px-2">
        <span className="text-xs font-semibold text-gray-500 uppercase tracking-wider">
          {t('server.servers')}
        </span>
        <button
          onClick={() => { setShowAdd(!showAdd); setStep('url'); setError(''); }}
          className="text-xs text-primary-400 hover:text-primary-300 transition-colors"
        >
          {t('server.add_btn')}
        </button>
      </div>

      <div className="space-y-0.5">
        {servers.map((s) => (
          <div
            key={s.url}
            onClick={() => switchServer(s)}
            className={`flex items-center gap-2 px-2 py-1.5 rounded-lg text-sm cursor-pointer transition-colors group ${
              current?.url === s.url
                ? 'bg-primary-500/10 text-primary-400'
                : 'text-gray-400 hover:bg-gray-800'
            }`}
          >
            <span className={`w-1.5 h-1.5 rounded-full shrink-0 ${current?.url === s.url ? 'bg-primary-400' : 'bg-gray-600'}`} />
            <div className="flex-1 min-w-0">
              <div className="truncate text-xs font-medium">{s.name}</div>
            </div>
            <button
              onClick={(e) => { e.stopPropagation(); removeServer(s.name); }}
              className="opacity-0 group-hover:opacity-100 text-gray-600 hover:text-red-400 text-xs px-0.5 transition-all"
              title="Remove"
            >
              ×
            </button>
          </div>
        ))}
      </div>

      {/* Add server form */}
      {showAdd && (
        <div className="mt-2 p-3 bg-gray-800/70 rounded-lg space-y-2">
          {step === 'url' ? (
            <>
              <input
                className="w-full px-3 py-1.5 text-sm bg-gray-900 border border-gray-700 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:border-primary-500"
                placeholder={t('server.name_placeholder')}
                value={name}
                onChange={(e) => setName(e.target.value)}
              />
              <input
                className="w-full px-3 py-1.5 text-sm bg-gray-900 border border-gray-700 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:border-primary-500"
                placeholder={t('server.url_placeholder')}
                value={url}
                onChange={(e) => setUrl(e.target.value)}
              />
              {error && <p className="text-red-400 text-xs">{error}</p>}
              <div className="flex gap-2">
                <button onClick={handleVerifyUrl} className="flex-1 px-3 py-1.5 text-xs bg-primary-500 hover:bg-primary-600 text-white rounded-lg transition-colors">
                  {t('server.next')}
                </button>
                <button
                  onClick={() => { setShowAdd(false); setError(''); }}
                  className="px-3 py-1.5 text-xs text-gray-500 hover:text-gray-300 transition-colors"
                >
                  {t('server.cancel')}
                </button>
              </div>
            </>
          ) : (
            <>
              <p className="text-xs text-gray-400">
                {t('server.login_to')} <span className="text-white font-mono text-xs">{url}</span>
              </p>
              <input
                className="w-full px-3 py-1.5 text-sm bg-gray-900 border border-gray-700 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:border-primary-500"
                placeholder={t('server.username')}
                value={username}
                onChange={(e) => setUsername(e.target.value)}
              />
              <input
                className="w-full px-3 py-1.5 text-sm bg-gray-900 border border-gray-700 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:border-primary-500"
                type="password"
                placeholder={t('server.password')}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
              />
              {error && <p className="text-red-400 text-xs">{error}</p>}
              <div className="flex gap-2">
                <button
                  onClick={handleLogin}
                  disabled={adding}
                  className="flex-1 px-3 py-1.5 text-xs bg-primary-500 hover:bg-primary-600 disabled:opacity-50 text-white rounded-lg transition-colors"
                >
                  {adding ? t('server.signing_in') : t('server.add_server')}
                </button>
                <button
                  onClick={() => { setShowAdd(false); setStep('url'); setError(''); }}
                  className="px-3 py-1.5 text-xs text-gray-500 hover:text-gray-300 transition-colors"
                >
                  {t('server.cancel')}
                </button>
              </div>
            </>
          )}
        </div>
      )}
    </div>
  );
}
