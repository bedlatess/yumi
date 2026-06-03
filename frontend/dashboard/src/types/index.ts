export interface Agent {
  id: number;
  uuid: string;
  name: string;
  hostname: string;
  ip: string;
  country: string;
  region: string;
  os: string;
  arch: string;
  version: string;
  status: 'online' | 'offline' | 'error';
  tags: string;
  group_name: string;
  notes: string;
  last_seen: string;
  created_at: string;
  updated_at: string;
  cpu_percent: number;
  memory_percent: number;
  disk_percent: number;
  network_rx: number;
  network_tx: number;
  uptime: number;
  load_1: number;
  load_5: number;
  load_15: number;
  network?: {
    latency_ms: number;
    packet_loss?: number;
  };
}

export interface Metric {
  id: number;
  agent_id: number;
  cpu_percent: number;
  memory_total: number;
  memory_used: number;
  memory_percent: number;
  disk_total: number;
  disk_used: number;
  disk_percent: number;
  network_rx: number;
  network_tx: number;
  uptime: number;
  load_1: number;
  load_5: number;
  load_15: number;
  timestamp: string;
}

export interface Token {
  id: number;
  name: string;
  token: string;
  type: 'full' | 'restricted';
  capabilities?: string[];
  created_at: string;
  expires_at?: string;
}

export interface CapabilityDescriptor {
  name: string;
  description: string;
}

export interface Webhook {
  id: number;
  name: string;
  url: string;
  events: string[];
  enabled: boolean;
  last_status: number;
  last_error: string;
  last_sent_at?: string;
  secret_preview?: string;
  created_at: string;
  updated_at: string;
}

export interface WebhookDelivery {
  id: number;
  subscription_id: number;
  event_id: string;
  event_type: string;
  status_code: number;
  error?: string;
  attempts: number;
  created_at: string;
}

export interface WorkerJob {
  id: number;
  name: string;
  schedule: string;
  script: string;
  token_id?: number;
  enabled: boolean;
  timeout: number;
  last_run_at?: string;
  next_run_at?: string;
  last_status: string;
  last_error: string;
  run_count: number;
  created_at: string;
  updated_at: string;
}

export interface WorkerJobRun {
  id: number;
  job_id: number;
  started_at: string;
  duration_ms: number;
  status: string;
  error?: string;
  result_json?: string;
  logs?: string;
}

export interface WorkerTrigger {
  id: number;
  slug: string;
  name: string;
  script: string;
  token_id: number;
  enabled: boolean;
  methods: string;
  has_secret: boolean;
  timeout: number;
  call_count: number;
  last_call_at?: string;
  last_status: string;
  last_error: string;
  created_at: string;
  updated_at: string;
}

export interface WorkerTriggerCall {
  id: number;
  trigger_id: number;
  started_at: string;
  duration_ms: number;
  method: string;
  status_code: number;
  remote_ip: string;
  status: string;
  error?: string;
  logs?: string;
}

export interface User {
  id: number;
  username: string;
  created_at: string;
}

export interface PingSource {
  id: number;
  target_id: number;
  name: string;
  region: string;
  status: string;
  latency: number;
  last_check?: string;
}

export interface PingTarget {
  id: number;
  name: string;
  host: string;
  port: number;
  type: 'tcp' | 'icmp';
  interval: number;
  timeout: number;
  status: 'up' | 'down' | 'unknown';
  last_latency: number;
  last_checked?: string;
  sources?: PingSource[];
  created_at: string;
  updated_at: string;
}

export interface PingResult {
  id: number;
  target_id: number;
  source_id: number;
  source_name: string;
  success: boolean;
  latency: number;
  error?: string;
  timestamp: string;
}

export interface PingChartPoint {
  timestamp: string;
  values: Record<string, number>;
}

export interface ServerInfo {
  name: string;
  version: string;
}

export interface OAuthAdmin {
  id: number;
  provider: 'github' | 'google';
  identifier: string;
  added_by: number;
  created_at: string;
}

export interface TelegramBot {
  id: number;
  name: string;
  bot_username: string;
  owner_username: string;
  chat_id?: string;
  token_preview?: string;
  enabled: boolean;
  alert_enabled: boolean;
  alert_cpu: number;
  alert_memory: number;
  alert_disk: number;
  offline_minutes: number;
  notify_recovery: boolean;
  last_test_at?: string;
  last_error?: string;
  created_at: string;
  updated_at: string;
}

export interface TelegramBotInput {
  name: string;
  bot_username: string;
  owner_username: string;
  chat_id?: string;
  api_token?: string;
  enabled?: boolean;
  alert_enabled?: boolean;
  alert_cpu?: number;
  alert_memory?: number;
  alert_disk?: number;
  offline_minutes?: number;
  notify_recovery?: boolean;
}

export interface TelegramBotCommand {
  id: number;
  bot_id: number;
  command: string;
  description: string;
  response: string;
  enabled: boolean;
  sort_order: number;
  created_at: string;
  updated_at: string;
}

export interface TelegramBotCommandInput {
  command: string;
  description: string;
  response: string;
  enabled: boolean;
  sort_order: number;
}

