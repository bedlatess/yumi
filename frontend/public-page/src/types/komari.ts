/* ── Adapted Komari-compatible UI types ── */

export interface NodeWithStatus {
  id: number;
  uuid: string;
  name: string;
  ipv4: string;
  os: string;
  arch: string;
  status: 'online' | 'offline';
  latest_rtt?: number;
  latest_ping_id?: number;
  region: string;
  country: string;
  group: string;
  tags: string;
  uptime: number;
  stats?: NodeStats;
}

export interface NodeStats {
  cpu: { usage: number };
  ram: { total: number; used: number; used_percent: number };
  disk: { total: number; used: number; used_percent: number };
  network: { up: number; down: number };
  load: { load1: number; load5: number; load15: number };
  uptime: number;
  updated_at: string;
}

export interface AppConfig {
  page_title: string;
  page_subtitle: string;
  brand_name: string;
  footer_text: string;
  favicon_url: string;
  custom_css: string;
  custom_html_head: string;
  custom_html_footer: string;
  announcement: { text: string; enabled: boolean };
  show_stats_bar: boolean;
  show_filter_bar: boolean;
  show_footer: boolean;
  enable_groups: boolean;
  default_view_mode: ViewMode;
  default_color_scheme: 'dark' | 'light';
  show_telegram_link: boolean;
}

export type ViewMode = 'cards' | 'list' | 'globe';
export type FilterStatus = 'all' | 'online' | 'offline';
