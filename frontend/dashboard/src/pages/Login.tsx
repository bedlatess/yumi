import { useState, FormEvent, useEffect } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { login, getServerInfo, getOAuthURL } from '../services/api';
import { useServerStore } from '../store/useServerStore';
import { useI18n } from '../i18n/I18nContext';

export default function Login() {
  const { t } = useI18n();
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [serverUrl, setServerUrl] = useState('');
  const [serverName, setServerName] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const [oauthLoading, setOauthLoading] = useState<string | null>(null);
  const navigate = useNavigate();
  const addServer = useServerStore((s) => s.addServer);
  const [searchParams] = useSearchParams();

  useEffect(() => {
    const err = searchParams.get('error');
    if (err === 'not_authorized') {
      const provider = searchParams.get('provider') || '';
      const identifier = searchParams.get('identifier') || '';
      setError(t('login.oauth_not_authorized')
        .replace('{provider}', provider)
        .replace('{identifier}', identifier));
    } else if (err) {
      setError(t('login.oauth_callback_error'));
    }
  }, [searchParams, t]);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      const result = await login(username, password, serverUrl || undefined);
      const name = serverName || new URL(result.serverUrl).hostname;
      addServer(name, result.serverUrl, result.token);
      navigate('/');
    } catch (err: any) {
      setError(err.message || t('login.failed'));
    } finally {
      setLoading(false);
    }
  };

  const handleVerifyServer = async () => {
    if (!serverUrl) return;
    try {
      const info = await getServerInfo(serverUrl);
      setServerName(info.name || '');
      setError('');
    } catch {
      setError(t('login.unreachable'));
    }
  };

  const handleOAuthLogin = async (provider: 'github' | 'google') => {
    setOauthLoading(provider);
    setError('');
    try {
      // If user entered a server URL, store it for the callback
      if (serverUrl) {
        localStorage.setItem('yumi_oauth_server', serverUrl);
      }
      const { url } = await getOAuthURL(provider);
      window.location.href = url;
    } catch (err: any) {
      setError(err.message || t('login.oauth_callback_error'));
      setOauthLoading(null);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-950">
      <div className="w-full max-w-md">
        <div className="text-center mb-8">
          <h1 className="text-3xl font-bold text-white">
            <span className="text-primary-500">Yumi</span> {t('login.title')}
          </h1>
          <p className="text-gray-500 mt-2">{t('login.subtitle')}</p>
        </div>

        <form onSubmit={handleSubmit} className="card space-y-4">
          <div>
            <label className="block text-sm text-gray-400 mb-1">
              {t('login.server_url')}
            </label>
            <div className="flex gap-2">
              <input
                type="text"
                className="input-field flex-1"
                placeholder="http://your-server:8080"
                value={serverUrl}
                onChange={(e) => setServerUrl(e.target.value)}
                onBlur={handleVerifyServer}
              />
              <button
                type="button"
                onClick={handleVerifyServer}
                className="px-3 py-2 text-xs text-gray-400 hover:text-white border border-gray-700 rounded-lg"
              >
                {t('login.verify')}
              </button>
            </div>
            <p className="text-xs text-gray-600 mt-1">
              {t('login.empty_hint')}
            </p>
          </div>
          {serverName && (
            <div className="text-sm text-emerald-400">
              {t('login.connected')}{serverName}
            </div>
          )}
          <div>
            <label className="block text-sm text-gray-400 mb-1">{t('login.username')}</label>
            <input
              type="text"
              className="input-field"
              required
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
          </div>
          <div>
            <label className="block text-sm text-gray-400 mb-1">{t('login.password')}</label>
            <input
              type="password"
              className="input-field"
              required
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>

          {error && (
            <div className="p-3 bg-red-500/10 border border-red-500/30 rounded-lg text-red-400 text-sm">
              {error}
            </div>
          )}

          <button type="submit" disabled={loading} className="btn-primary w-full">
            {loading ? t('login.signing_in') : t('login.sign_in')}
          </button>

          <div className="relative my-4">
            <div className="absolute inset-0 flex items-center">
              <div className="w-full border-t border-gray-700"></div>
            </div>
            <div className="relative flex justify-center text-xs">
              <span className="px-2 bg-gray-900 text-gray-500">{t('login.oauth_divider')}</span>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <button
              type="button"
              onClick={() => handleOAuthLogin('github')}
              disabled={oauthLoading !== null}
              className="flex items-center justify-center gap-2 px-4 py-2.5 bg-gray-800 hover:bg-gray-700 text-white rounded-lg border border-gray-700 transition-colors disabled:opacity-50"
            >
              <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 24 24">
                <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
              </svg>
              {oauthLoading === 'github' ? '...' : t('login.github')}
            </button>
            <button
              type="button"
              onClick={() => handleOAuthLogin('google')}
              disabled={oauthLoading !== null}
              className="flex items-center justify-center gap-2 px-4 py-2.5 bg-white hover:bg-gray-100 text-gray-800 rounded-lg border border-gray-300 transition-colors disabled:opacity-50"
            >
              <svg className="w-5 h-5" viewBox="0 0 24 24">
                <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 01-2.2 3.32v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.1z"/>
                <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/>
                <path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"/>
                <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/>
              </svg>
              {oauthLoading === 'google' ? '...' : t('login.google')}
            </button>
          </div>

          <p className="text-xs text-gray-600 text-center">
            {t('login.default_hint')}
          </p>
        </form>
      </div>
    </div>
  );
}
