/* ── Raw API response types: Yumi backend shape, DO NOT MODIFY ── */

export interface ApiResponse<T> {
  status?: { agents: T[] } | T;
  settings?: PublicSettings;
  metric?: Metric;
  metrics?: Metric[];
}

export interface PublicAgent {
  id: number;
  uuid: string;
  name: string;
  hostname: string;
  status: 'online' | 'offline' | 'error';
  os: string;
  arch: string;
  country: string;
  region: string;
  cpu_percent: number;
  memory_percent: number;
  memory_total: number;
  memory_used: number;
  disk_percent: number;
  disk_total: number;
  disk_used: number;
  network_rx: number;
  network_tx: number;
  latest_rtt?: number;
  latest_ping_id?: number;
  load_1: number;
  load_5: number;
  load_15: number;
  uptime: number;
  last_seen: string;
  tags: string;
  group_name: string;
}

export interface PublicSettings {
  page_title: string;
  page_subtitle: string;
  favicon_url: string;
  custom_css: string;
  custom_html_head: string;
  custom_html_footer: string;
  footer_text: string;
  brand_name: string;
  show_stats_bar: boolean;
  show_filter_bar: boolean;
  show_footer: boolean;
  show_groups: boolean;
  announcement_text: string;
  announcement_enabled: boolean;
  default_view_mode?: string;
  default_color_scheme?: string;
  show_telegram_link?: boolean | string;
}

export interface Metric {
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

export interface WsMessage {
  type: 'status_update' | 'full_update';
  payload: { agents: PublicAgent[] };
}
