/* ── Utility helpers ── */

/** Deterministic UUID v4-style from agent name (stable across reloads) */
export function nameToUuid(name: string): string {
  let hash = 0;
  for (let i = 0; i < name.length; i++) {
    const ch = name.charCodeAt(i);
    hash = ((hash << 5) - hash) + ch;
    hash |= 0;
  }
  const hex = (Math.abs(hash) >>> 0).toString(16).padStart(8, '0');
  return `${hex.slice(0, 8)}-${hex.slice(0, 4)}-4${hex.slice(0, 3)}-8${hex.slice(0, 3)}-${hex.slice(0, 12)}`;
}

/** Map 3-state status to 2-state */
export function mapStatus(s: string): 'online' | 'offline' {
  if (s === 'online') return 'online';
  return 'offline';
}

/** Calculate used_percent from total/used */
export function calcPercent(used: number, total: number): number {
  if (total <= 0) return 0;
  return Math.round((used / total) * 100);
}

/** Format uptime seconds to human string */
export function formatUptime(seconds: number): string {
  const d = Math.floor(seconds / 86400);
  const h = Math.floor((seconds % 86400) / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  const parts: string[] = [];
  if (d > 0) parts.push(`${d}d`);
  if (h > 0) parts.push(`${h}h`);
  if (m > 0 || parts.length === 0) parts.push(`${m}m`);
  return parts.join(' ');
}

export interface PublicPageConfig {
  token: string;
  backendUrl: string;
  apiBase: string;
  serverUrl: string;
  apiUrl: string;
  themeUiUrl: string;
}

type RuntimeConfig = Partial<PublicPageConfig> & {
  publicToken?: string;
  apiOrigin?: string;
  publicApiBase?: string;
  wsBase?: string;
};

type QueryValue = string | number | boolean | null | undefined;

function clean(value: unknown): string {
  return typeof value === 'string' ? value.trim() : '';
}

function envValue(name: string): string {
  return clean((import.meta.env as Record<string, string | undefined>)[name]);
}

function normalizeBase(value: string): string {
  const raw = clean(value);
  if (!raw) return '';
  if (raw.startsWith('//')) return `${window.location.protocol}${raw}`.replace(/\/+$/, '');
  if (/^(https?|wss?):\/\//i.test(raw)) return raw.replace(/\/+$/, '');
  if (raw.startsWith('/')) return raw.replace(/\/+$/, '') || '/';
  return `/${raw}`.replace(/\/+$/, '');
}

function joinUrl(base: string, path: string): string {
  const normalizedBase = normalizeBase(base);
  const normalizedPath = path.startsWith('/') ? path : `/${path}`;
  return `${normalizedBase}${normalizedPath}`;
}

function apiBaseFromStatusUrl(value: string): string {
  const normalized = normalizeBase(value);
  if (!normalized) return '';
  const withoutQuery = normalized.split('#')[0].split('?')[0];
  return withoutQuery.replace(/\/status$/, '');
}

function backendBaseFromApiBase(apiBase: string): string {
  const normalized = normalizeBase(apiBase);
  if (!normalized || normalized.startsWith('/')) return '';
  const url = new URL(normalized, window.location.origin);
  url.pathname = url.pathname.replace(/\/api\/public\/?$/, '');
  url.search = '';
  url.hash = '';
  return url.toString().replace(/\/+$/, '');
}

function wsBaseFrom(apiBase: string, backendUrl: string): string {
  const source = backendUrl || apiBase || window.location.origin;
  const url = new URL(source, window.location.origin);
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:';
  url.pathname = '/ws/public';
  url.search = '';
  url.hash = '';
  return url.toString();
}

function readRuntimeConfig(): RuntimeConfig {
  return ((window as Window & { YUMI_CONFIG?: RuntimeConfig }).YUMI_CONFIG || {});
}

export function getConfig(): PublicPageConfig {
  const cfg = readRuntimeConfig();
  const params = new URLSearchParams(window.location.search);
  const token = clean(params.get('token')) || clean(cfg.token) || clean(cfg.publicToken) || envValue('VITE_YUMI_PUBLIC_TOKEN');
  const backendUrl = normalizeBase(
    clean(params.get('backend')) ||
    clean(cfg.backendUrl) ||
    clean(cfg.apiOrigin) ||
    envValue('VITE_YUMI_BACKEND_URL') ||
    envValue('VITE_YUMI_API_ORIGIN'),
  );
  const apiBase = normalizeBase(
    clean(params.get('api_base')) ||
    clean(cfg.apiBase) ||
    clean(cfg.publicApiBase) ||
    envValue('VITE_YUMI_API_BASE'),
  ) || apiBaseFromStatusUrl(clean(cfg.apiUrl) || envValue('VITE_YUMI_API_URL')) || (backendUrl ? joinUrl(backendUrl, '/api/public') : '/api/public');
  const serverUrl = normalizeBase(
    clean(params.get('ws_base')) ||
    clean(cfg.wsBase) ||
    clean(cfg.serverUrl) ||
    envValue('VITE_YUMI_WS_BASE') ||
    envValue('VITE_YUMI_SERVER_URL'),
  ) || wsBaseFrom(apiBase, backendUrl);
  const themeBackendUrl = backendUrl || backendBaseFromApiBase(apiBase);
  const themeUiUrl = themeBackendUrl ? joinUrl(themeBackendUrl, '/themes/ui') : '/themes/ui';

  return {
    token,
    backendUrl,
    apiBase,
    serverUrl,
    apiUrl: joinUrl(apiBase, '/status'),
    themeUiUrl,
  };
}

export function buildApiUrl(path: string, token?: string, params?: Record<string, QueryValue>): string {
  const config = getConfig();
  const [pathname, query = ''] = path.split('?');
  const search = new URLSearchParams(query);
  const effectiveToken = clean(token) || config.token;
  if (effectiveToken) search.set('token', effectiveToken);
  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== '') search.set(key, String(value));
  });
  const queryString = search.toString();
  const url = joinUrl(config.apiBase, pathname);
  return queryString ? `${url}?${queryString}` : url;
}
