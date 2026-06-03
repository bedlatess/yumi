import { useState, useEffect } from 'react';
import { changePassword, getSiteSettings, updateSiteSettings, getOAuthAdmins, addOAuthAdmin, removeOAuthAdmin } from '../services/api';
import type { OAuthAdmin } from '../types';
import { useI18n } from '../i18n/I18nContext';

type Tab = 'account' | 'site';

export default function Settings() {
  const { t } = useI18n();
  const [activeTab, setActiveTab] = useState<Tab>('account');

  return (
    <div className="p-3 sm:p-4 lg:p-6">
      <div className="mb-6">
        <h2 className="text-2xl font-bold text-white">{t('settings.title')}</h2>
        <p className="text-gray-500 text-sm mt-1">{t('settings.subtitle')}</p>
      </div>

      {/* Tab bar */}
      <div className="mb-6 flex gap-1 overflow-x-auto border-b border-gray-800 pb-0">
        <button
          onClick={() => setActiveTab('account')}
          className={`shrink-0 px-4 py-2 text-sm font-medium rounded-t-lg transition-colors ${
            activeTab === 'account'
              ? 'bg-gray-900 text-white border border-gray-800 border-b-gray-900 -mb-px'
              : 'text-gray-500 hover:text-gray-300'
          }`}
        >
          {t('settings.tab_account')}
        </button>
        <button
          onClick={() => setActiveTab('site')}
          className={`shrink-0 px-4 py-2 text-sm font-medium rounded-t-lg transition-colors ${
            activeTab === 'site'
              ? 'bg-gray-900 text-white border border-gray-800 border-b-gray-900 -mb-px'
              : 'text-gray-500 hover:text-gray-300'
          }`}
        >
          {t('settings.tab_site')}
        </button>
      </div>

      {activeTab === 'account' ? <AccountTab /> : <SiteTab />}
    </div>
  );
}

function AccountTab() {
  const { t } = useI18n();
  const [oldPassword, setOldPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');
  const [saving, setSaving] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setSuccess('');
    if (newPassword.length < 6) { setError(t('settings.password_short')); return; }
    if (newPassword !== confirmPassword) { setError(t('settings.password_mismatch')); return; }
    setSaving(true);
    try {
      await changePassword(oldPassword, newPassword);
      setSuccess(t('settings.success'));
      setOldPassword('');
      setNewPassword('');
      setConfirmPassword('');
    } catch (err: any) {
      setError(err.message);
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="card w-full max-w-md">
      <h3 className="text-lg font-semibold text-white mb-4">{t('settings.change_password')}</h3>
      {success && <div className="p-3 mb-4 bg-emerald-500/10 border border-emerald-500/30 rounded-lg text-emerald-400 text-sm">{success}</div>}
      {error && <div className="p-3 mb-4 bg-red-500/10 border border-red-500/30 rounded-lg text-red-400 text-sm">{error}</div>}
      <form onSubmit={handleSubmit} className="space-y-3">
        <div>
          <label className="block text-sm text-gray-400 mb-1">{t('settings.current_password')}</label>
          <input type="password" className="input-field" value={oldPassword} onChange={(e) => setOldPassword(e.target.value)} required />
        </div>
        <div>
          <label className="block text-sm text-gray-400 mb-1">{t('settings.new_password')}</label>
          <input type="password" className="input-field" value={newPassword} onChange={(e) => setNewPassword(e.target.value)} required minLength={6} />
        </div>
        <div>
          <label className="block text-sm text-gray-400 mb-1">{t('settings.confirm_password')}</label>
          <input type="password" className="input-field" value={confirmPassword} onChange={(e) => setConfirmPassword(e.target.value)} required minLength={6} />
        </div>
        <button type="submit" disabled={saving} className="btn-primary w-full">
          {saving ? t('settings.changing') : t('settings.change_btn')}
        </button>
      </form>
    </div>
  );
}

function ToggleSwitch({ checked, onChange }: { checked: boolean; onChange: (v: boolean) => void }) {
  return (
    <button
      type="button"
      onClick={() => onChange(!checked)}
      className={`w-10 h-5 rounded-full transition-colors relative ${checked ? 'bg-primary-500' : 'bg-gray-700'}`}
    >
      <div className={`w-4 h-4 rounded-full bg-white absolute top-0.5 transition-transform ${checked ? 'translate-x-5' : 'translate-x-0.5'}`} />
    </button>
  );
}

function SiteTab() {
  const { t } = useI18n();
  const [settings, setSettings] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  useEffect(() => {
    getSiteSettings()
      .then(setSettings)
      .catch(() => setError('Failed to load site settings'))
      .finally(() => setLoading(false));
  }, []);

  const set = (key: string, value: string) => setSettings((s) => ({ ...s, [key]: value }));
  const toggle = (key: string) => set(key, settings[key] === 'true' ? 'false' : 'true');

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setSuccess('');
    setSaving(true);
    try {
      await updateSiteSettings(settings);
      setSuccess(t('settings.settings_saved'));
    } catch (err: any) {
      setError(err.message);
    } finally {
      setSaving(false);
    }
  };

  if (loading) {
    return <div className="flex items-center justify-center py-16"><div className="animate-spin w-6 h-6 border-2 border-primary-500 border-t-transparent rounded-full mx-auto" /></div>;
  }

  return (
    <form onSubmit={handleSave} className="space-y-6 max-w-3xl">
      {success && <div className="p-3 bg-emerald-500/10 border border-emerald-500/30 rounded-lg text-emerald-400 text-sm">{success}</div>}
      {error && <div className="p-3 bg-red-500/10 border border-red-500/30 rounded-lg text-red-400 text-sm">{error}</div>}

      {/* Branding */}
      <div className="card">
        <h3 className="text-lg font-semibold text-white mb-4">{t('settings.branding')}</h3>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label className="block text-sm text-gray-400 mb-1">{t('settings.page_title')}</label>
            <input
              className="input-field"
              value={settings.page_title || ''}
              onChange={(e) => set('page_title', e.target.value)}
              placeholder={t('settings.page_title_placeholder')}
            />
          </div>
          <div>
            <label className="block text-sm text-gray-400 mb-1">{t('settings.brand_name')}</label>
            <input
              className="input-field"
              value={settings.brand_name || ''}
              onChange={(e) => set('brand_name', e.target.value)}
              placeholder="Yumi"
            />
          </div>
          <div>
            <label className="block text-sm text-gray-400 mb-1">{t('settings.page_subtitle')}</label>
            <input
              className="input-field"
              value={settings.page_subtitle || ''}
              onChange={(e) => set('page_subtitle', e.target.value)}
              placeholder="System Status"
            />
          </div>
          <div>
            <label className="block text-sm text-gray-400 mb-1">{t('settings.footer_text')}</label>
            <input
              className="input-field"
              value={settings.footer_text || ''}
              onChange={(e) => set('footer_text', e.target.value)}
            />
          </div>
        </div>

        <div className="mt-4">
          <label className="block text-sm text-gray-400 mb-1">{t('settings.favicon_url')}</label>
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <input
              className="input-field flex-1"
              value={settings.favicon_url || ''}
              onChange={(e) => set('favicon_url', e.target.value)}
              placeholder={t('settings.favicon_url_placeholder')}
            />
            {settings.favicon_url && (
              <img src={settings.favicon_url} alt="" className="w-5 h-5" onError={(e) => { (e.target as HTMLImageElement).style.display = 'none'; }} />
            )}
          </div>
        </div>
      </div>

      {/* Visibility */}
      <div className="card">
        <h3 className="text-lg font-semibold text-white mb-4">{t('settings.visibility')}</h3>
        <div className="space-y-3">
          {[
            ['show_stats_bar', 'settings.show_stats_bar'],
            ['show_filter_bar', 'settings.show_filter_bar'],
            ['show_footer', 'settings.show_footer'],
            ['show_groups', 'settings.show_groups'],
          ].map(([key, label]) => (
            <div key={key} className="flex items-center justify-between py-1">
              <span className="text-sm text-gray-300">{t(label)}</span>
              <ToggleSwitch checked={settings[key] === 'true'} onChange={() => toggle(key)} />
            </div>
          ))}
        </div>
      </div>

      {/* Custom Code */}
      <div className="card">
        <h3 className="text-lg font-semibold text-white mb-4">{t('settings.custom_code')}</h3>
        <div className="space-y-4">
          <div>
            <label className="block text-sm text-gray-400 mb-1">{t('settings.custom_css')}</label>
            <p className="text-xs text-gray-600 mb-1">{t('settings.custom_css_desc')}</p>
            <textarea
              className="input-field font-mono text-xs"
              rows={6}
              value={settings.custom_css || ''}
              onChange={(e) => set('custom_css', e.target.value)}
              style={{ background: '#0a0a0f' }}
              spellCheck={false}
            />
          </div>
          <div>
            <label className="block text-sm text-gray-400 mb-1">{t('settings.custom_html_head')}</label>
            <p className="text-xs text-gray-600 mb-1">{t('settings.custom_html_head_desc')}</p>
            <textarea
              className="input-field font-mono text-xs"
              rows={4}
              value={settings.custom_html_head || ''}
              onChange={(e) => set('custom_html_head', e.target.value)}
              style={{ background: '#0a0a0f' }}
              spellCheck={false}
            />
          </div>
          <div>
            <label className="block text-sm text-gray-400 mb-1">{t('settings.custom_html_footer')}</label>
            <p className="text-xs text-gray-600 mb-1">{t('settings.custom_html_footer_desc')}</p>
            <textarea
              className="input-field font-mono text-xs"
              rows={4}
              value={settings.custom_html_footer || ''}
              onChange={(e) => set('custom_html_footer', e.target.value)}
              style={{ background: '#0a0a0f' }}
              spellCheck={false}
            />
          </div>
        </div>
      </div>

      {/* Announcement */}
      <div className="card">
        <h3 className="text-lg font-semibold text-white mb-4">{t('settings.announcement')}</h3>
        <div className="flex items-center justify-between mb-3">
          <span className="text-sm text-gray-300">{t('settings.announcement_enabled')}</span>
          <ToggleSwitch checked={settings.announcement_enabled === 'true'} onChange={() => toggle('announcement_enabled')} />
        </div>
        <div>
          <label className="block text-sm text-gray-400 mb-1">{t('settings.announcement_text')}</label>
          <textarea
            className="input-field"
            rows={3}
            value={settings.announcement_text || ''}
            onChange={(e) => set('announcement_text', e.target.value)}
            placeholder={t('settings.announcement_text_placeholder')}
          />
        </div>
      </div>

      {/* OAuth Admins */}
      <OAuthAdminsCard />

      {/* Save */}
      <button type="submit" disabled={saving} className="btn-primary">
        {saving ? t('settings.saving') : t('settings.save_settings')}
      </button>
    </form>
  );
}

function OAuthAdminsCard() {
  const { t } = useI18n();
  const [admins, setAdmins] = useState<OAuthAdmin[]>([]);
  const [provider, setProvider] = useState<'github' | 'google'>('github');
  const [identifier, setIdentifier] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    loadAdmins();
  }, []);

  function loadAdmins() {
    getOAuthAdmins().then(setAdmins).catch(() => {});
  }

  async function handleAdd() {
    if (!identifier.trim()) return;
    setLoading(true);
    setError('');
    try {
      await addOAuthAdmin(provider, identifier.trim());
      setIdentifier('');
      loadAdmins();
    } catch (err: any) {
      setError(err.message || 'Failed to add');
    } finally {
      setLoading(false);
    }
  }

  async function handleRemove(id: number) {
    try {
      await removeOAuthAdmin(id);
      loadAdmins();
    } catch {}
  }

  const placeholder = provider === 'github'
    ? t('settings.oauth_identifier_placeholder_github')
    : t('settings.oauth_identifier_placeholder_google');

  return (
    <div className="card">
      <h3 className="text-lg font-semibold text-white mb-2">{t('settings.oauth_admins')}</h3>
      <p className="text-xs text-gray-500 mb-4">{t('settings.oauth_admins_desc')}</p>

      {/* Add form */}
      <div className="flex flex-col gap-2 mb-4 sm:flex-row">
        <select
          className="input-field w-full sm:w-28"
          value={provider}
          onChange={(e) => setProvider(e.target.value as 'github' | 'google')}
        >
          <option value="github">GitHub</option>
          <option value="google">Google</option>
        </select>
        <input
          type="text"
          className="input-field flex-1"
          placeholder={placeholder}
          value={identifier}
          onChange={(e) => setIdentifier(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && handleAdd()}
        />
        <button
          type="button"
          onClick={handleAdd}
          disabled={loading || !identifier.trim()}
          className="px-4 py-2 bg-primary-600 hover:bg-primary-700 disabled:opacity-50 text-white text-sm rounded-lg transition-colors"
        >
          {t('settings.oauth_add')}
        </button>
      </div>

      {error && <p className="text-red-400 text-xs mb-3">{error}</p>}

      {/* List */}
      {admins.length === 0 ? (
        <p className="text-gray-600 text-sm">{t('dashboard.empty_title')}</p>
      ) : (
        <div className="space-y-1">
          {admins.map((a) => (
            <div key={a.id} className="flex items-start justify-between gap-3 py-2 px-3 bg-gray-800/50 rounded-lg">
              <div className="flex min-w-0 flex-wrap items-center gap-2">
                <span className="text-xs font-mono px-1.5 py-0.5 bg-gray-700 rounded text-gray-300 uppercase">
                  {a.provider}
                </span>
                <span className="min-w-0 break-all text-sm text-gray-200">{a.identifier}</span>
              </div>
              <button
                type="button"
                onClick={() => handleRemove(a.id)}
                className="text-gray-500 hover:text-red-400 text-sm transition-colors"
              >
                &times;
              </button>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
