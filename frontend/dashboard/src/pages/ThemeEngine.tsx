import { useState, useEffect, useCallback } from 'react';
import { useI18n } from '../i18n/I18nContext';

interface ThemeManifest {
  id: string;
  name: string;
  version: string;
  description?: string;
  thumbnail: string;
  screenshots?: string[];
  tags?: string[];
  homepage?: string;
  license?: string;
  developer: { name: string; website: string; email?: string };
  compatibility?: { yumi?: string; theme_api?: string };
  entrypoints?: { ui?: string; css?: string; js?: string };
  option_groups?: { key: string; label: string; description?: string; order?: number }[];
  design_tokens?: { key: string; label: string; css_variable: string; default?: any }[];
  slots?: { key: string; label: string; description?: string; required?: boolean }[];
  options: ThemeOption[];
}

type ThemeOptionType = 'string' | 'textarea' | 'number' | 'range' | 'select' | 'multiselect' | 'boolean' | 'color' | 'image' | 'url' | 'json';

interface ThemeOption {
  key: string;
  label: string;
  description?: string;
  type: ThemeOptionType;
  default?: any;
  choices?: { label: string; value: any }[];
  value?: any;
  placeholder?: string;
  group?: string;
  order?: number;
  required?: boolean;
  min?: number;
  max?: number;
  step?: number;
  unit?: string;
  css_variable?: string;
  accept?: string;
  multiple?: boolean;
}

function apiBase(): string {
  const stored = localStorage.getItem('yumi_current_server');
  if (stored) {
    try { return JSON.parse(stored).url; } catch {}
  }
  return window.location.origin;
}

function getToken(): string {
  return localStorage.getItem('yumi_auth_token') || '';
}

function themeOptionKey(key: string): string {
  return `theme.option.${key}`;
}

function themeChoiceKey(value: string): string {
  return `theme.choice.${value}`;
}

function translateOrFallback(t: (key: string, params?: Record<string, string>) => string, key: string, fallback: string): string {
  const value = t(key);
  return value === key ? fallback : value;
}

async function apiGet(path: string): Promise<any> {
  const res = await fetch(`${apiBase()}/api${path}`, {
    cache: 'no-store',
    headers: { Authorization: `Bearer ${getToken()}` },
  });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}

async function apiPost(path: string, body?: any): Promise<any> {
  const res = await fetch(`${apiBase()}/api${path}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${getToken()}`,
    },
    body: body ? JSON.stringify(body) : undefined,
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(err.error || res.statusText);
  }
  return res.json();
}

async function apiDelete(path: string, body: any): Promise<any> {
  const res = await fetch(`${apiBase()}/api${path}`, {
    method: 'DELETE',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${getToken()}`,
    },
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(err.error || res.statusText);
  }
  return res.json();
}

export default function ThemeEngine() {
  const { t } = useI18n();
  const [themes, setThemes] = useState<ThemeManifest[]>([]);
  const [activeThemeId, setActiveThemeId] = useState<string>('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [uploading, setUploading] = useState(false);
  const [selectedTheme, setSelectedTheme] = useState<ThemeManifest | null>(null);
  const [editingOptions, setEditingOptions] = useState<ThemeOption[]>([]);
  const [savingOptions, setSavingOptions] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);

  const loadThemes = useCallback(async (showLoading = true) => {
    try {
      if (showLoading) setLoading(true);
      const data = await apiGet('/themes');
      const nextThemes = data.themes || [];
      setThemes(nextThemes);
      const activeResp = await apiGet('/site-settings');
      const settings = activeResp.settings || activeResp || {};
      const active = settings.active_theme || 'default';
      const activeExists = active === 'default' || nextThemes.some((theme: ThemeManifest) => theme.id === active);
      setActiveThemeId(activeExists ? active : 'default');
      return nextThemes as ThemeManifest[];
    } catch (err: any) {
      setError(err.message);
      throw err;
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { void loadThemes(); }, [loadThemes]);

  const handleUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setUploading(true);
    setError(null);
    setNotice(null);
    try {
      const form = new FormData();
      form.append('theme', file);
      const res = await fetch(`${apiBase()}/api/themes/install`, {
        method: 'POST',
        headers: { Authorization: `Bearer ${getToken()}` },
        body: form,
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({ error: res.statusText }));
        throw new Error(err.error || res.statusText);
      }
      await loadThemes(false);
      setNotice(t('theme.notice.installed'));
      e.target.value = '';
    } catch (err: any) {
      setError(err.message);
    } finally {
      setUploading(false);
    }
  };

  const handleActivate = async (id: string) => {
    setError(null);
    setNotice(null);
    try {
      await apiPost('/themes/activate', { id });
      const nextThemes = await loadThemes(false);
      const activeExists = id === 'default' || nextThemes.some((theme) => theme.id === id);
      setActiveThemeId(activeExists ? id : 'default');
      setNotice(id === 'default' ? t('theme.notice.default_applied') : t('theme.notice.applied'));
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handleDelete = async (id: string) => {
    if (!confirm(t('theme.confirm.delete'))) return;
    setError(null);
    setNotice(null);
    try {
      await apiDelete('/themes', { id });
      const nextThemes = await loadThemes(false);
      if (nextThemes.some((theme) => theme.id === id)) {
        throw new Error(t('theme.error.delete_still_exists'));
      }
      if (selectedTheme?.id === id) setSelectedTheme(null);
      if (activeThemeId === id) setActiveThemeId('default');
      setNotice(t('theme.notice.deleted'));
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handleSelectTheme = async (theme: ThemeManifest) => {
    setSelectedTheme(theme);
    try {
      const data = await apiGet(`/themes/${theme.id}/options`);
      setEditingOptions(data.options || []);
    } catch {
      setEditingOptions(theme.options || []);
    }
  };

  const handleSaveOptions = async () => {
    if (!selectedTheme) return;
    setSavingOptions(true);
    setError(null);
    setNotice(null);
    try {
      await apiPost(`/themes/${selectedTheme.id}/options`, editingOptions);
      await loadThemes(false);
      setNotice(selectedTheme.id === 'default' ? t('theme.notice.default_options_saved') : t('theme.notice.options_saved'));
    } catch (err: any) {
      setError(err.message);
    } finally {
      setSavingOptions(false);
    }
  };

  const updateOption = (idx: number, value: any) => {
    setEditingOptions((prev) => {
      const next = [...prev];
      next[idx] = { ...next[idx], value };
      return next;
    });
  };

  const renderHelp = (opt: ThemeOption) => (
    <>
      {opt.description && <p className="text-[11px] text-gray-500 mt-1">{opt.description}</p>}
      {opt.css_variable && <p className="text-[11px] text-blue-400/70 mt-1">CSS: {opt.css_variable}</p>}
    </>
  );

  const inputClass = 'w-full px-3 py-2 rounded-lg bg-gray-800 border border-gray-700 text-sm text-gray-200 focus:border-blue-500 outline-none';

  const renderOptionField = (opt: ThemeOption, idx: number) => {
    const value = opt.value ?? opt.default ?? '';
    const label = translateOrFallback(t, themeOptionKey(opt.key), opt.label);
    const commonNumberProps = {
      min: opt.min,
      max: opt.max,
      step: opt.step,
    };
    switch (opt.type) {
      case 'boolean':
        return (
          <div>
            <label className="flex items-center gap-2 cursor-pointer">
              <input type="checkbox" checked={!!value} onChange={(e) => updateOption(idx, e.target.checked)}
                className="w-4 h-4 rounded border-gray-600 bg-gray-800 text-blue-500 focus:ring-blue-500" />
              <span className="text-sm text-gray-300">{label}</span>
            </label>
            {renderHelp(opt)}
          </div>
        );
      case 'color':
        return (
          <div>
            <div className="flex items-center gap-2">
              <input type="color" value={value || '#000000'} onChange={(e) => updateOption(idx, e.target.value)}
                className="w-8 h-8 rounded border border-gray-600 cursor-pointer" />
              <span className="text-sm text-gray-300">{label}</span>
            </div>
            {renderHelp(opt)}
          </div>
        );
      case 'select':
        return (
          <div className="flex flex-col gap-1">
            <label className="text-xs text-gray-500">{label}</label>
            <select value={String(value)} onChange={(e) => updateOption(idx, e.target.value)} className={inputClass}>
              {opt.choices?.map((c) => (
                <option key={String(c.value)} value={String(c.value)}>{translateOrFallback(t, themeChoiceKey(String(c.value)), c.label)}</option>
              ))}
            </select>
            {renderHelp(opt)}
          </div>
        );
      case 'multiselect': {
        const selected = Array.isArray(value) ? value.map(String) : String(value || '').split(',').filter(Boolean);
        return (
          <div className="flex flex-col gap-1">
            <label className="text-xs text-gray-500">{label}</label>
            <select multiple value={selected} onChange={(e) => updateOption(idx, Array.from(e.target.selectedOptions).map((option) => option.value))} className={`${inputClass} min-h-[104px]`}>
              {opt.choices?.map((c) => (
                <option key={String(c.value)} value={String(c.value)}>{translateOrFallback(t, themeChoiceKey(String(c.value)), c.label)}</option>
              ))}
            </select>
            {renderHelp(opt)}
          </div>
        );
      }
      case 'number':
        return (
          <div className="flex flex-col gap-1">
            <label className="text-xs text-gray-500">{label}{opt.unit ? ` (${opt.unit})` : ''}</label>
            <input type="number" value={value} {...commonNumberProps} onChange={(e) => updateOption(idx, e.target.value === '' ? '' : Number(e.target.value))} className={inputClass} />
            {renderHelp(opt)}
          </div>
        );
      case 'range':
        return (
          <div className="flex flex-col gap-2">
            <label className="text-xs text-gray-500">{label}: <span className="text-gray-300">{value}{opt.unit || ''}</span></label>
            <input type="range" value={value || opt.min || 0} {...commonNumberProps} onChange={(e) => updateOption(idx, Number(e.target.value))} />
            {renderHelp(opt)}
          </div>
        );
      case 'textarea':
      case 'json':
        return (
          <div className="flex flex-col gap-1">
            <label className="text-xs text-gray-500">{label}</label>
            <textarea value={typeof value === 'string' ? value : JSON.stringify(value, null, 2)} placeholder={opt.placeholder} onChange={(e) => updateOption(idx, opt.type === 'json' ? e.target.value : e.target.value)}
              rows={opt.type === 'json' ? 6 : 4} className={`${inputClass} font-mono resize-y`} />
            {renderHelp(opt)}
          </div>
        );
      case 'image':
      case 'url':
        return (
          <div className="flex flex-col gap-1">
            <label className="text-xs text-gray-500">{label}</label>
            <input type="url" value={value} placeholder={opt.placeholder || (opt.type === 'image' ? '/themes/assets/theme/image.png' : '')} onChange={(e) => updateOption(idx, e.target.value)} className={inputClass} />
            {renderHelp(opt)}
          </div>
        );
      default:
        return (
          <div className="flex flex-col gap-1">
            <label className="text-xs text-gray-500">{label}</label>
            <input type="text" value={value} placeholder={opt.placeholder} onChange={(e) => updateOption(idx, e.target.value)} className={inputClass} />
            {renderHelp(opt)}
          </div>
        );
    }
  };

  if (loading) {
    return (
      <div className="p-6 lg:p-8">
        <h2 className="text-xl font-bold text-white mb-6">{t('theme.title')}</h2>
        <div className="flex items-center gap-3 text-gray-400">
          <div className="w-5 h-5 border-2 border-gray-600 border-t-blue-400 rounded-full animate-spin" />
          {t('theme.loading')}
        </div>
      </div>
    );
  }

  return (
    <div className="max-w-5xl p-3 sm:p-4 lg:p-8">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between mb-6">
        <h2 className="text-xl font-bold text-white">{t('theme.title')}</h2>
        <label className={`inline-flex w-full items-center justify-center gap-2 px-4 py-2 rounded-lg text-sm font-medium cursor-pointer transition-colors sm:w-auto ${
          uploading ? 'bg-gray-700 text-gray-400 cursor-not-allowed' : 'bg-blue-600 hover:bg-blue-700 text-white'
        }`}>
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
            <path d="M21 15v4a2 2 0 01-2 2H5a2 2 0 01-2-2v-4" /><polyline points="17 8 12 3 7 8" /><line x1="12" y1="3" x2="12" y2="15" />
          </svg>
          {uploading ? t('theme.installing') : t('theme.install')}
          <input type="file" accept=".ytp" onChange={handleUpload} disabled={uploading} className="hidden" />
        </label>
      </div>

      {error && (
        <div className="mb-4 p-3 rounded-lg bg-red-500/10 border border-red-500/30 text-sm text-red-400">
          {error}
          <button onClick={() => setError(null)} className="ml-3 underline hover:text-red-300">{t('theme.dismiss')}</button>
        </div>
      )}
      {notice && (
        <div className="mb-4 p-3 rounded-lg bg-green-500/10 border border-green-500/30 text-sm text-green-400">
          {notice}
          <button onClick={() => setNotice(null)} className="ml-3 underline hover:text-green-300">{t('theme.dismiss')}</button>
        </div>
      )}

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-8">
        {themes.length === 0 && (
          <div className="col-span-full text-center py-12 text-gray-500">
            <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="mx-auto mb-3 opacity-40">
              <rect x="3" y="3" width="18" height="18" rx="2" /><circle cx="8.5" cy="8.5" r="1.5" /><polyline points="21 15 16 10 5 21" />
            </svg>
            <p className="text-sm">{t('theme.empty_title')}</p>
            <p className="text-xs mt-1 opacity-60">{t('theme.empty_desc')}</p>
          </div>
        )}
        {themes.map((theme) => {
          const isDefault = theme.id === 'default';
          return (
            <div key={theme.id}
              onClick={() => handleSelectTheme(theme)}
              className={`relative min-w-0 bg-gray-900 border rounded-xl p-4 sm:p-5 cursor-pointer transition-all ${
                isDefault ? 'border-blue-900/40' :
                selectedTheme?.id === theme.id
                  ? 'border-blue-500/50 ring-1 ring-blue-500/30'
                  : 'border-gray-800 hover:border-gray-700'
              }`}
            >
              <div className="flex gap-3 sm:gap-4">
                <div className="w-20 h-14 sm:w-24 sm:h-16 rounded-lg bg-gray-800 overflow-hidden flex-shrink-0">
                  <img src={theme.thumbnail || ''} alt={theme.name}
                    className="w-full h-full object-cover"
                    onError={(e) => { (e.target as HTMLImageElement).style.display = 'none'; }} />
                </div>
                <div className="flex-1 min-w-0">
                  <h3 className="text-base font-semibold text-white truncate">
                    {theme.name}
                    {isDefault && (
                      <span className="ml-2 inline-flex items-center px-1.5 py-0.5 rounded-md text-[10px] font-medium bg-blue-500/15 text-blue-400 border border-blue-500/30">
                        {t('theme.system')}
                      </span>
                    )}
                  </h3>
                  <p className="text-xs text-gray-500 mt-0.5">v{theme.version} &middot; {theme.id}</p>
                  <p className="text-xs text-gray-600 mt-1 truncate">{theme.developer.name}</p>
                  {theme.description && <p className="text-xs text-gray-500 mt-2 line-clamp-2">{theme.description}</p>}
                  {theme.compatibility?.theme_api && (
                    <p className="text-[10px] text-blue-400/70 mt-1">Theme API {theme.compatibility.theme_api}</p>
                  )}
                </div>
              </div>

              <div className="flex flex-wrap gap-2 mt-4 pt-3 border-t border-gray-800">
                {activeThemeId === theme.id ? (
                  <span className="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-medium bg-green-500/10 text-green-400 border border-green-500/30">
                    <span className="w-1.5 h-1.5 rounded-full bg-green-400" />
                    {t('theme.active')}
                  </span>
                ) : (
                  <button onClick={(e) => { e.stopPropagation(); handleActivate(theme.id); }}
                    className="px-3 py-1.5 rounded-lg text-xs font-medium bg-blue-600/20 text-blue-400 border border-blue-500/30 hover:bg-blue-600/30 transition-colors">
                    {t('theme.apply')}
                  </button>
                )}
                {isDefault ? (
                  <span className="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-medium bg-blue-500/10 text-blue-400 border border-blue-500/30 ml-auto">
                    <span className="w-1.5 h-1.5 rounded-full bg-blue-400" />
                    {t('theme.builtin')}
                  </span>
                ) : (
                  <button onClick={(e) => { e.stopPropagation(); handleDelete(theme.id); }}
                    className="px-3 py-1.5 rounded-lg text-xs font-medium text-gray-500 hover:text-red-400 hover:bg-red-500/10 transition-colors sm:ml-auto">
                    {t('theme.delete')}
                  </button>
                )}
              </div>
            </div>
          );
        })}
      </div>

      {selectedTheme && (
        <div className="bg-gray-900 border border-gray-800 rounded-xl p-4 sm:p-6">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between mb-5">
            <h3 className="text-lg font-semibold text-white">{t('theme.settings_title', { name: selectedTheme.name })}</h3>
            <button onClick={handleSaveOptions} disabled={savingOptions}
              className={`w-full px-4 py-2 rounded-lg text-sm font-medium transition-colors sm:w-auto ${
                savingOptions
                  ? 'bg-gray-700 text-gray-400 cursor-not-allowed'
                  : 'bg-blue-600 hover:bg-blue-700 text-white'
              }`}>
              {savingOptions ? t('theme.saving') : t('theme.save_options')}
            </button>
          </div>

          {editingOptions.length === 0 ? (
            <p className="text-sm text-gray-500">{t('theme.no_options')}</p>
          ) : (
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              {editingOptions.map((opt, idx) => (
                <div key={opt.key || idx} className="p-3 rounded-lg bg-gray-800/50">
                  {renderOptionField(opt, idx)}
                </div>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
