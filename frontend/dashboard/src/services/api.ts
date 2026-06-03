import type { Agent, Metric, Token, User, PingTarget, PingResult, PingSource, PingChartPoint, ServerInfo, OAuthAdmin, TelegramBot, TelegramBotInput, TelegramBotCommand, TelegramBotCommandInput, CapabilityDescriptor, Webhook, WebhookDelivery, WorkerJob, WorkerJobRun, WorkerTrigger, WorkerTriggerCall } from '../types';

const TOKEN_KEY = 'yumi_auth_token';
const USERNAME_KEY = 'yumi_username';
const SERVERS_KEY = 'yumi_servers';
const CURRENT_SERVER_KEY = 'yumi_current_server';

interface ServerEntry {
  name: string;
  url: string;
  jwt: string;
}

function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

function getCurrentServerEntry(): ServerEntry | null {
  const stored = localStorage.getItem(CURRENT_SERVER_KEY);
  if (stored) {
    try { return JSON.parse(stored); } catch {}
  }
  return null;
}

function apiBase(): string {
  const srv = getCurrentServerEntry();
  return srv?.url || window.location.origin;
}

function apiJWT(): string | null {
  const srv = getCurrentServerEntry();
  return srv?.jwt || getToken();
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const jwt = apiJWT();
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string> || {}),
  };
  if (jwt) {
    headers['Authorization'] = `Bearer ${jwt}`;
  }

  const res = await fetch(`${apiBase()}${path}`, {
    ...options,
    headers,
  });

  if (!res.ok) {
    if (res.status === 401) {
      clearAuth();
      window.location.href = '/login';
      throw new Error('Session expired');
    }
    const errBody = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(errBody.error || `Request failed: ${res.status}`);
  }

  return res.json();
}

// Auth
export async function login(username: string, password: string, serverUrl?: string) {
  const base = serverUrl || window.location.origin;
  const res = await fetch(`${base}/api/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  });
  if (!res.ok) {
    const e = await res.json().catch(() => ({ error: 'Login failed' }));
    throw new Error(e.error);
  }
  const data = await res.json();
  return { ...data, serverUrl: base } as { token: string; username: string; serverUrl: string };
}

export async function changePassword(oldPassword: string, newPassword: string): Promise<void> {
  await request('/api/auth/change-password', {
    method: 'POST',
    body: JSON.stringify({ old_password: oldPassword, new_password: newPassword }),
  });
}

export function setAuth(token: string, username: string) {
  localStorage.setItem(TOKEN_KEY, token);
  localStorage.setItem(USERNAME_KEY, username);
}

export function clearAuth() {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USERNAME_KEY);
  localStorage.removeItem(CURRENT_SERVER_KEY);
}

export function getStoredUsername(): string | null {
  const current = getCurrentServerEntry();
  if (current) return current.name;
  return localStorage.getItem(USERNAME_KEY);
}

export function isAuthenticated(): boolean {
  const current = getCurrentServerEntry();
  if (current) return !!current.jwt;
  return !!getToken();
}

// Servers
export function getStoredServers(): ServerEntry[] {
  const stored = localStorage.getItem(SERVERS_KEY);
  if (stored) {
    try { return JSON.parse(stored); } catch {}
  }
  return [];
}

function saveServersInternal(servers: ServerEntry[]) {
  localStorage.setItem(SERVERS_KEY, JSON.stringify(servers));
}

export function addServerAndLogin(name: string, url: string, jwt: string) {
  const servers = getStoredServers().filter((s) => s.url !== url);
  const entry: ServerEntry = { name, url, jwt };
  servers.push(entry);
  saveServersInternal(servers);
  localStorage.setItem(CURRENT_SERVER_KEY, JSON.stringify(entry));
  setAuth(jwt, name);
}

export function setCurrentServer(server: ServerEntry) {
  localStorage.setItem(CURRENT_SERVER_KEY, JSON.stringify(server));
  if (server.jwt) {
    setAuth(server.jwt, server.name);
  }
}

export function getCurrentServer(): ServerEntry | null {
  return getCurrentServerEntry();
}

export function removeServer(name: string) {
  const servers = getStoredServers().filter((s) => s.name !== name);
  saveServersInternal(servers);
  const current = getCurrentServerEntry();
  if (current?.name === name) {
    const next = servers[0] || null;
    if (next) {
      setCurrentServer(next);
    } else {
      localStorage.removeItem(CURRENT_SERVER_KEY);
    }
  }
}

// Agents
export async function getAgents(params?: { status?: string; group?: string; search?: string; tag?: string[] }): Promise<Agent[]> {
  let qs = '';
  if (params) {
    const sp = new URLSearchParams();
    if (params.status && params.status !== 'all') sp.set('status', params.status);
    if (params.group) sp.set('group', params.group);
    if (params.search) sp.set('search', params.search);
    if (params.tag && params.tag.length > 0) params.tag.forEach(t => sp.append('tag', t));
    const s = sp.toString();
    if (s) qs = '?' + s;
  }
  const data = await request<{ agents: Agent[] }>(`/api/agents${qs}`);
  return data.agents;
}

export async function getAgentGroups(): Promise<string[]> {
  const data = await request<{ groups: string[] }>('/api/agents/groups');
  return data.groups;
}

export async function getAgent(id: number): Promise<Agent> {
  const data = await request<{ agent: Agent }>(`/api/agents/${id}`);
  return data.agent;
}

export async function updateAgent(id: number, fields: { name?: string; tags?: string; group_name?: string; notes?: string; country?: string; region?: string }): Promise<Agent> {
  const data = await request<{ agent: Agent }>(`/api/agents/${id}`, {
    method: 'PATCH',
    body: JSON.stringify(fields),
  });
  return data.agent;
}

export async function deleteAgent(id: number): Promise<void> {
  await request(`/api/agents/${id}`, { method: 'DELETE' });
}

// Metrics
export async function getLatestMetrics(agentId: number): Promise<Metric> {
  const data = await request<{ metric: Metric }>(`/api/agents/${agentId}/metrics/latest`);
  return data.metric;
}

export async function getMetricsHistory(agentId: number, limit = 100): Promise<Metric[]> {
  const data = await request<{ metrics: Metric[] }>(`/api/agents/${agentId}/metrics/history?limit=${limit}`);
  return data.metrics;
}

// Tokens
export async function getTokens(): Promise<Token[]> {
  const data = await request<{ tokens: Token[] }>('/api/tokens');
  return data.tokens;
}

export async function createToken(name: string, type: string, expiresIn: number, capabilities?: string[]): Promise<Token> {
  const data = await request<{ token: Token }>('/api/tokens', {
    method: 'POST',
    body: JSON.stringify({ name, type, expires_in: expiresIn, capabilities }),
  });
  return data.token;
}

export async function deleteToken(id: number): Promise<void> {
  await request(`/api/tokens/${id}`, { method: 'DELETE' });
}

export async function getTokenCapabilities(): Promise<CapabilityDescriptor[]> {
  const data = await request<{ capabilities: CapabilityDescriptor[] }>('/api/tokens/capabilities');
  return data.capabilities;
}

// Webhooks
export async function getWebhooks(): Promise<{ webhooks: Webhook[]; events: string[] }> {
  return request('/api/webhooks');
}

export async function createWebhook(fields: { name: string; url: string; events: string[]; enabled: boolean }): Promise<{ webhook: Webhook; secret: string }> {
  return request('/api/webhooks', { method: 'POST', body: JSON.stringify(fields) });
}

export async function updateWebhook(id: number, fields: { name: string; url: string; events: string[]; enabled: boolean }): Promise<Webhook> {
  const data = await request<{ webhook: Webhook }>(`/api/webhooks/${id}`, {
    method: 'PATCH',
    body: JSON.stringify(fields),
  });
  return data.webhook;
}

export async function deleteWebhook(id: number): Promise<void> {
  await request(`/api/webhooks/${id}`, { method: 'DELETE' });
}

export async function testWebhook(id: number): Promise<void> {
  await request(`/api/webhooks/${id}/test`, { method: 'POST' });
}

export async function getWebhookDeliveries(id: number, limit = 100): Promise<WebhookDelivery[]> {
  const data = await request<{ deliveries: WebhookDelivery[] }>(`/api/webhooks/${id}/deliveries?limit=${limit}`);
  return data.deliveries;
}

// Worker jobs
export async function getWorkerJobs(): Promise<WorkerJob[]> {
  const data = await request<{ jobs: WorkerJob[] }>('/api/worker/jobs');
  return data.jobs;
}

export async function getWorkerJob(id: number): Promise<WorkerJob> {
  const data = await request<{ job: WorkerJob }>(`/api/worker/jobs/${id}`);
  return data.job;
}

export async function createWorkerJob(fields: { name: string; schedule: string; script: string; token_id?: number; enabled?: boolean; timeout?: number }): Promise<WorkerJob> {
  const data = await request<{ job: WorkerJob }>('/api/worker/jobs', {
    method: 'POST',
    body: JSON.stringify(fields),
  });
  return data.job;
}

export async function updateWorkerJob(id: number, fields: { name: string; schedule: string; script: string; enabled?: boolean; timeout?: number }): Promise<WorkerJob> {
  const data = await request<{ job: WorkerJob }>(`/api/worker/jobs/${id}`, {
    method: 'PATCH',
    body: JSON.stringify(fields),
  });
  return data.job;
}

export async function deleteWorkerJob(id: number): Promise<void> {
  await request(`/api/worker/jobs/${id}`, { method: 'DELETE' });
}

export async function pauseWorkerJob(id: number): Promise<void> {
  await request(`/api/worker/jobs/${id}/pause`, { method: 'POST' });
}

export async function resumeWorkerJob(id: number): Promise<void> {
  await request(`/api/worker/jobs/${id}/resume`, { method: 'POST' });
}

export async function runWorkerJobNow(id: number): Promise<void> {
  await request(`/api/worker/jobs/${id}/run`, { method: 'POST' });
}

export async function getWorkerJobRuns(id: number, limit = 100): Promise<WorkerJobRun[]> {
  const data = await request<{ runs: WorkerJobRun[] }>(`/api/worker/jobs/${id}/runs?limit=${limit}`);
  return data.runs;
}

export async function previewWorkerSchedule(expr: string): Promise<{ expr: string; next: string[] }> {
  return request(`/api/worker/schedule/preview?expr=${encodeURIComponent(expr)}`);
}

// Worker triggers (HTTP-in)
export async function getWorkerTriggers(): Promise<WorkerTrigger[]> {
  const data = await request<{ triggers: WorkerTrigger[] }>('/api/worker/triggers');
  return data.triggers;
}

export async function createWorkerTrigger(fields: { slug: string; name: string; script: string; token_id: number; enabled?: boolean; methods?: string; timeout?: number; sign?: boolean }): Promise<{ trigger: WorkerTrigger; secret?: string }> {
  return request('/api/worker/triggers', { method: 'POST', body: JSON.stringify(fields) });
}

export async function updateWorkerTrigger(id: number, fields: { name: string; script: string; enabled?: boolean; methods?: string; timeout?: number }): Promise<WorkerTrigger> {
  const data = await request<{ trigger: WorkerTrigger }>(`/api/worker/triggers/${id}`, {
    method: 'PATCH',
    body: JSON.stringify(fields),
  });
  return data.trigger;
}

export async function deleteWorkerTrigger(id: number): Promise<void> {
  await request(`/api/worker/triggers/${id}`, { method: 'DELETE' });
}

export async function rotateWorkerTriggerSecret(id: number, sign: boolean): Promise<{ trigger: WorkerTrigger; secret?: string }> {
  return request(`/api/worker/triggers/${id}/secret`, { method: 'POST', body: JSON.stringify({ sign }) });
}

export async function getWorkerTriggerCalls(id: number, limit = 100): Promise<WorkerTriggerCall[]> {
  const data = await request<{ calls: WorkerTriggerCall[] }>(`/api/worker/triggers/${id}/calls?limit=${limit}`);
  return data.calls;
}

// Users (admin)
export async function getUsers(): Promise<User[]> {
  const data = await request<{ users: User[] }>('/api/users');
  return data.users;
}

export async function createUser(username: string, password: string): Promise<User> {
  const data = await request<{ user: User }>('/api/users', {
    method: 'POST',
    body: JSON.stringify({ username, password }),
  });
  return data.user;
}

export async function deleteUser(id: number): Promise<void> {
  await request(`/api/users/${id}`, { method: 'DELETE' });
}

// Ping targets
export async function getPingTargets(): Promise<PingTarget[]> {
  const data = await request<{ targets: PingTarget[] }>('/api/ping/targets');
  return data.targets;
}

export async function createPingTarget(fields: { name: string; host: string; port?: number; type: string; interval?: number; timeout?: number }): Promise<PingTarget> {
  const data = await request<{ target: PingTarget }>('/api/ping/targets', {
    method: 'POST',
    body: JSON.stringify(fields),
  });
  return data.target;
}

export async function updatePingTarget(id: number, fields: { name: string; host: string; port?: number; type: string; interval?: number; timeout?: number }): Promise<PingTarget> {
  const data = await request<{ target: PingTarget }>(`/api/ping/targets/${id}`, {
    method: 'PATCH',
    body: JSON.stringify(fields),
  });
  return data.target;
}

export async function deletePingTarget(id: number): Promise<void> {
  await request(`/api/ping/targets/${id}`, { method: 'DELETE' });
}

export async function getPingResults(targetId: number, limit = 50): Promise<PingResult[]> {
  const data = await request<{ results: PingResult[] }>(`/api/ping/targets/${targetId}/results?limit=${limit}`);
  return data.results;
}

export async function checkPingTarget(id: number): Promise<PingResult> {
  const data = await request<{ result: PingResult }>(`/api/ping/targets/${id}/check`, { method: 'POST' });
  return data.result;
}

// Ping sources
export async function createPingSource(targetId: number, name: string, region: string): Promise<PingSource> {
  const data = await request<{ source: PingSource }>(`/api/ping/targets/${targetId}/sources`, {
    method: 'POST',
    body: JSON.stringify({ name, region }),
  });
  return data.source;
}

export async function deletePingSource(sourceId: number): Promise<void> {
  await request(`/api/ping/sources/${sourceId}`, { method: 'DELETE' });
}

// Ping chart data
export async function getPingChartData(targetId: number, minutes = 15, limit = 200): Promise<PingChartPoint[]> {
  const data = await request<{ points: PingChartPoint[] }>(`/api/ping/targets/${targetId}/chart?minutes=${minutes}&limit=${limit}`);
  return data.points;
}

// Server info (public, no auth needed)
export async function getServerInfo(serverUrl: string): Promise<ServerInfo> {
  const res = await fetch(`${serverUrl}/api/server/info`);
  if (!res.ok) throw new Error('Server unreachable');
  return res.json();
}

// Site Settings
export async function getSiteSettings(): Promise<Record<string, string>> {
  const data = await request<{ settings: Record<string, string> }>('/api/site-settings');
  return data.settings;
}

export async function updateSiteSettings(settings: Record<string, string>): Promise<void> {
  await request('/api/site-settings', {
    method: 'PUT',
    body: JSON.stringify(settings),
  });
}

// OAuth
export async function getOAuthURL(provider: 'github' | 'google'): Promise<{ url: string; state: string }> {
  const base = apiBase();
  const res = await fetch(`${base}/api/auth/oauth/${provider}`);
  if (!res.ok) {
    const e = await res.json().catch(() => ({ error: 'OAuth not available' }));
    throw new Error(e.error);
  }
  return res.json();
}

export async function getOAuthAdmins(): Promise<OAuthAdmin[]> {
  const data = await request<{ oauth_admins: OAuthAdmin[] }>('/api/oauth-admins');
  return data.oauth_admins;
}

export async function addOAuthAdmin(provider: string, identifier: string): Promise<OAuthAdmin> {
  const data = await request<{ oauth_admin: OAuthAdmin }>('/api/oauth-admins', {
    method: 'POST',
    body: JSON.stringify({ provider, identifier }),
  });
  return data.oauth_admin;
}

export async function removeOAuthAdmin(id: number): Promise<void> {
  await request(`/api/oauth-admins/${id}`, { method: 'DELETE' });
}

// Telegram bots
export async function getTelegramBots(): Promise<TelegramBot[]> {
  const data = await request<{ bots: TelegramBot[] }>('/api/telegram/bots');
  return data.bots;
}

export async function createTelegramBot(fields: TelegramBotInput): Promise<TelegramBot> {
  const data = await request<{ bot: TelegramBot }>('/api/telegram/bots', {
    method: 'POST',
    body: JSON.stringify(fields),
  });
  return data.bot;
}

export async function testTelegramBot(id: number): Promise<TelegramBot> {
  const data = await request<{ bot: TelegramBot }>(`/api/telegram/bots/${id}/test`, { method: 'POST' });
  return data.bot;
}

export async function getTelegramBotCommands(id: number): Promise<TelegramBotCommand[]> {
  const data = await request<{ commands: TelegramBotCommand[] }>(`/api/telegram/bots/${id}/commands`);
  return data.commands;
}

export async function createTelegramBotCommand(id: number, fields: TelegramBotCommandInput): Promise<TelegramBotCommand> {
  const data = await request<{ command: TelegramBotCommand }>(`/api/telegram/bots/${id}/commands`, {
    method: 'POST',
    body: JSON.stringify(fields),
  });
  return data.command;
}

export async function updateTelegramBotCommand(id: number, commandId: number, fields: TelegramBotCommandInput): Promise<TelegramBotCommand> {
  const data = await request<{ command: TelegramBotCommand }>(`/api/telegram/bots/${id}/commands/${commandId}`, {
    method: 'PATCH',
    body: JSON.stringify(fields),
  });
  return data.command;
}

export async function deleteTelegramBotCommand(id: number, commandId: number): Promise<void> {
  await request(`/api/telegram/bots/${id}/commands/${commandId}`, { method: 'DELETE' });
}

export async function syncTelegramBotCommands(id: number): Promise<{ synced: Array<{ command: string; description: string }> }> {
  return request(`/api/telegram/bots/${id}/commands/sync`, { method: 'POST' });
}

