/* ── Data Adapter: Yumi → Komari ── */

import type { PublicAgent, Metric, PublicSettings } from '../types/api';
import type { NodeWithStatus, NodeStats, AppConfig } from '../types/komari';
import { nameToUuid, mapStatus, calcPercent } from '../lib/utils';

function toBool(v: string | boolean | undefined | null, fallback: boolean): boolean {
  if (typeof v === 'boolean') return v;
  if (v === 'true') return true;
  if (v === 'false') return false;
  return fallback;
}

function toViewMode(value: string | undefined | null): AppConfig['default_view_mode'] {
  return value === 'list' ? 'list' : 'cards';
}

function toColorScheme(value: string | undefined | null): AppConfig['default_color_scheme'] {
  return value === 'light' ? 'light' : 'dark';
}

export function adaptAgent(agent: PublicAgent): NodeWithStatus {
  const stats: NodeStats = {
    cpu: { usage: agent.cpu_percent ?? 0 },
    ram: {
      total: agent.memory_total ?? 0,
      used: agent.memory_used ?? 0,
      used_percent: agent.memory_percent ?? 0,
    },
    disk: {
      total: agent.disk_total ?? 0,
      used: agent.disk_used ?? 0,
      used_percent: calcPercent(agent.disk_used ?? 0, agent.disk_total ?? 0),
    },
    network: { up: agent.network_tx ?? 0, down: agent.network_rx ?? 0 },
    load: {
      load1: agent.load_1 ?? 0,
      load5: agent.load_5 ?? 0,
      load15: agent.load_15 ?? 0,
    },
    uptime: agent.uptime ?? 0,
    updated_at: agent.last_seen ?? '',
  };

  return {
    id: agent.id ?? 0,
    uuid: agent.uuid || nameToUuid(agent.name),
    name: agent.name,
    ipv4: agent.hostname || '',
    os: agent.os || '',
    arch: agent.arch || '',
    status: mapStatus(agent.status),
    latest_rtt: agent.latest_rtt,
    latest_ping_id: agent.latest_ping_id,
    region: agent.region || '',
    country: agent.country || '',
    group: agent.group_name || '',
    tags: agent.tags || '',
    uptime: agent.uptime ?? 0,
    stats,
  };
}

export function adaptMetric(metric: Metric): NodeStats {
  return {
    cpu: { usage: metric.cpu_percent ?? 0 },
    ram: {
      total: metric.memory_total ?? 0,
      used: metric.memory_used ?? 0,
      used_percent: metric.memory_percent ?? 0,
    },
    disk: {
      total: metric.disk_total ?? 0,
      used: metric.disk_used ?? 0,
      used_percent: calcPercent(metric.disk_used, metric.disk_total),
    },
    network: { up: metric.network_tx ?? 0, down: metric.network_rx ?? 0 },
    load: {
      load1: metric.load_1 ?? 0,
      load5: metric.load_5 ?? 0,
      load15: metric.load_15 ?? 0,
    },
    uptime: metric.uptime ?? 0,
    updated_at: metric.timestamp ?? '',
  };
}

export function adaptSettings(settings: PublicSettings): AppConfig {
  return {
    page_title: settings.page_title || 'System Status',
    page_subtitle: settings.page_subtitle || '',
    brand_name: settings.brand_name || 'Yumi',
    footer_text: settings.footer_text || '',
    favicon_url: settings.favicon_url || '',
    custom_css: settings.custom_css || '',
    custom_html_head: settings.custom_html_head || '',
    custom_html_footer: settings.custom_html_footer || '',
    announcement: {
      text: settings.announcement_text || '',
      enabled: toBool(settings.announcement_enabled, false),
    },
    show_stats_bar: toBool(settings.show_stats_bar, true),
    show_filter_bar: toBool(settings.show_filter_bar, true),
    show_footer: toBool(settings.show_footer, true),
    enable_groups: toBool(settings.show_groups, false),
    default_view_mode: toViewMode(settings.default_view_mode),
    default_color_scheme: toColorScheme(settings.default_color_scheme),
    show_telegram_link: toBool(settings.show_telegram_link, true),
  };
}

export function adaptAgentList(agents: PublicAgent[]): NodeWithStatus[] {
  return agents.map(adaptAgent);
}