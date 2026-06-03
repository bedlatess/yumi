import type { Metric, PublicAgent, PublicSettings } from './api';

export type ThemeOptionType =
  | 'string'
  | 'textarea'
  | 'number'
  | 'range'
  | 'select'
  | 'multiselect'
  | 'boolean'
  | 'color'
  | 'image'
  | 'url'
  | 'json';

export interface ThemeDeveloper {
  name: string;
  website: string;
  email?: string;
}

export interface ThemeCompatibility {
  yumi?: string;
  theme_api?: string;
}

export interface ThemeEntrypoints {
  ui?: string;
  css?: string;
  js?: string;
}

export interface ThemeOptionGroup {
  key: string;
  label: string;
  description?: string;
  order?: number;
}

export interface ThemeDesignToken {
  key: string;
  label: string;
  css_variable: string;
  default?: unknown;
}

export interface ThemeSlot {
  key: string;
  label: string;
  description?: string;
  required?: boolean;
}

export interface ThemeChoice {
  label: string;
  value: unknown;
}

export interface ThemeOption {
  key: string;
  label: string;
  description?: string;
  type: ThemeOptionType;
  default?: unknown;
  choices?: ThemeChoice[];
  value?: unknown;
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

export interface ThemeManifest {
  id: string;
  name: string;
  version: string;
  description?: string;
  thumbnail: string;
  screenshots?: string[];
  tags?: string[];
  homepage?: string;
  license?: string;
  developer: ThemeDeveloper;
  compatibility?: ThemeCompatibility;
  entrypoints?: ThemeEntrypoints;
  option_groups?: ThemeOptionGroup[];
  design_tokens?: ThemeDesignToken[];
  slots?: ThemeSlot[];
  options: ThemeOption[];
}

export interface ThemeURLs {
  api_base: string;
  ws_base: string;
  ui: string;
  asset_base: string;
  theme_asset_base: string;
  sdk: string;
  bootstrap: string;
  theme: string;
  theme_css: string;
  theme_schema: string;
  capabilities: string;
  openapi: string;
  status: string;
  site_settings: string;
  summary: string;
  nodes: string;
  node: string;
  node_metrics: string;
  groups: string;
  tags: string;
  geo: string;
  timeline: string;
  compat: string;
  prometheus: string;
  ping: string;
  ping_targets: string;
  ping_node: string;
  ping_chart: string;
}

export interface PublicSummary {
  total: number;
  online: number;
  offline: number;
  error: number;
  availability: number;
  avg_cpu: number;
  avg_memory: number;
  avg_disk: number;
  network_rx: number;
  network_tx: number;
  generated_at: string;
  status_message: string;
}

export interface PublicGroupSummary {
  name: string;
  total: number;
  online: number;
  offline: number;
  agents: number[];
}

export interface PublicTagSummary {
  name: string;
  total: number;
  online: number;
  offline: number;
  agents: number[];
}

export interface PublicGeoSummary {
  country: string;
  region: string;
  total: number;
  online: number;
  offline: number;
  agents: number[];
}

export interface ThemeCapabilityEndpoint {
  name: string;
  group?: string;
  method: string;
  path: string;
  description: string;
  response_schema?: string;
  example?: string;
}

export interface ThemeCapabilityGroup {
  key: string;
  label: string;
  summary: string;
  public: boolean;
  endpoints: string[];
  dashboard: string[];
}

export interface ThemeCapabilitiesResponse {
  api: { version: string; name?: string; stability?: string };
  product?: { name: string; summary: string };
  auth: { query: string; header: string; token_types: string[]; public_recommendation?: string };
  capability_groups?: ThemeCapabilityGroup[];
  option_types: ThemeOptionType[];
  compat_formats: string[];
  integration_formats?: Array<{ key: string; label: string }>;
  endpoints: ThemeCapabilityEndpoint[];
  websocket: { url: string; messages: string[]; payload?: string };
}

export interface MetricPoint {
  timestamp: string;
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
}

export interface PublicThemeResponse {
  active_theme: string;
  manifest: ThemeManifest;
  options: ThemeOption[];
  option_values: Record<string, unknown>;
  css_variables: Record<string, unknown>;
  css_text: string;
  asset_base: string;
  theme_asset_base: string;
  urls: ThemeURLs;
  api: { version: string };
}

export interface PublicBootstrapResponse {
  api: { version: string };
  theme: PublicThemeResponse;
  settings: PublicSettings;
  status: { agents: PublicAgent[] };
  summary: PublicSummary;
  groups: PublicGroupSummary[];
  tags: PublicTagSummary[];
}

export interface PublicNodeResponse {
  node: PublicAgent;
  ping_targets: unknown[];
}

export interface PublicNodeMetricsResponse {
  node_id: number;
  metrics: Metric[];
  points: MetricPoint[];
}

export interface PublicGeoResponse {
  locations: PublicGeoSummary[];
}

export interface PublicTimelineResponse {
  series: Array<{
    node: PublicAgent;
    points: MetricPoint[];
  }>;
}

export interface CompatKomariResponse {
  nodes: unknown[];
  summary: PublicSummary;
}

export interface CompatServerStatusResponse {
  servers: unknown[];
  updated_at: string;
}

export interface CompatStatusPageResponse {
  page: { name: string; updated_at: string };
  components: unknown[];
  summary: PublicSummary;
}

export interface CompatUptimeKumaResponse {
  monitors: unknown[];
  updated_at: string;
}

export interface YumiRuntimeConfig {
  token: string;
  publicToken: string;
  backendUrl: string;
  apiOrigin: string;
  apiBase: string;
  publicApiBase: string;
  apiUrl: string;
  wsBase: string;
  serverUrl: string;
  assetBase: string;
  themeAssetBase: string;
  activeTheme: string;
  themeApiVersion: string;
  sdk: string;
}

declare global {
  interface Window {
    YUMI_CONFIG?: Partial<YumiRuntimeConfig>;
    YumiTheme?: {
      version: string;
      readConfig(): YumiRuntimeConfig;
      createClient(config?: Partial<YumiRuntimeConfig>): unknown;
      client: unknown;
    };
  }
}
