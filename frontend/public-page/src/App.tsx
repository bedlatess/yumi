import { useState, useEffect, useRef, useCallback } from 'react';
import { useNodes } from './hooks/useNodes';
import { useSettings } from './hooks/useSettings';
import { useFilter } from './hooks/useFilter';
import { useMetricHistory } from './hooks/useMetricHistory';
import { getConfig } from './lib/utils';
import { fetchTheme } from './services/api';
import type { ViewMode, AppConfig, NodeWithStatus } from './types/komari';
import type { PublicThemeResponse } from './types/theme';

import { Header } from './components/layout/Header';
import { StatsBar } from './components/layout/StatsBar';
import { FilterBar } from './components/layout/FilterBar';
import { AnnouncementBanner } from './components/layout/AnnouncementBanner';
import { CustomFooterHtml } from './components/layout/CustomFooterHtml';
import { Footer } from './components/layout/Footer';
import { DocsGatewayCallout } from './components/layout/DocsGatewayCallout';
import { CardsView } from './components/views/CardsView';
import { ListView } from './components/views/ListView';
import { NodeDetail } from './components/nodes/NodeDetail';
import { EmptyState } from './components/ui/EmptyState';
import { ErrorState } from './components/ui/ErrorState';
import { HudSpinner } from './components/ui/HudSpinner';

function useActiveThemeRedirect(token: string) {
  useEffect(() => {
    if (!token || window.location.pathname.startsWith('/themes/')) return;

    let cancelled = false;
    const config = getConfig();

    fetchTheme(token)
      .then((theme) => {
        if (cancelled || !theme.active_theme || theme.active_theme === 'default') return;
        const themeUrl = new URL(config.themeUiUrl, window.location.href);
        themeUrl.searchParams.set('token', token);
        window.location.replace(themeUrl.toString());
      })
      .catch(() => {});

    return () => {
      cancelled = true;
    };
  }, [token]);
}

function useThemeEffects(theme: PublicThemeResponse | null) {
  useEffect(() => {
    if (!theme) return;

    Object.entries(theme.css_variables || {}).forEach(([key, value]) => {
      if (key.startsWith('--')) {
        document.documentElement.style.setProperty(key, String(value));
      }
    });
  }, [theme]);
}

function useSettingsEffects(config: AppConfig | null) {
  const headNodesRef = useRef<Element[]>([]);

  useEffect(() => {
    if (!config) return;

    if (config.page_title) {
      document.title = config.page_title;
    }

    let link = document.querySelector<HTMLLinkElement>('link[rel="icon"]');
    if (config.favicon_url) {
      if (!link) {
        link = document.createElement('link');
        link.rel = 'icon';
        document.head.appendChild(link);
      }
      link.href = config.favicon_url;
    }

    let styleEl = document.getElementById('yumi-custom-css');
    if (config.custom_css) {
      if (!styleEl) {
        styleEl = document.createElement('style');
        styleEl.id = 'yumi-custom-css';
        document.head.appendChild(styleEl);
      }
      if (styleEl.textContent !== config.custom_css) {
        styleEl.textContent = config.custom_css;
      }
    } else if (styleEl) {
      styleEl.remove();
    }

    headNodesRef.current.forEach((node) => node.remove());
    headNodesRef.current = [];
    if (config.custom_html_head) {
      const template = document.createElement('template');
      template.innerHTML = config.custom_html_head;
      headNodesRef.current = Array.from(template.content.children).map((node) => {
        document.head.appendChild(node);
        return node;
      });
    }
  }, [config]);
}

export default function App() {
  const { token } = getConfig();
  useActiveThemeRedirect(token);
  const [viewMode, setViewMode] = useState<ViewMode>('cards');
  const [selectedNode, setSelectedNode] = useState<NodeWithStatus | null>(null);

  const { config, theme, refresh: refreshSettings } = useSettings(token);
  const { nodes, online, offline, total, wsStatus, lastUpdate, loading, error } = useNodes(token, refreshSettings);
  const { search, setSearch, statusFilter, setStatus, filteredNodes } = useFilter(nodes);
  const { feed, getHistory } = useMetricHistory();

  useSettingsEffects(config);
  useThemeEffects(theme);

  // Feed WS updates into metric history
  useEffect(() => {
    if (nodes.length > 0) feed(nodes);
  }, [nodes, feed]);

  const showStats = config?.show_stats_bar ?? true;
  const showFilter = config?.show_filter_bar ?? true;
  const showFooter = config?.show_footer ?? true;
  const enableGroups = config?.enable_groups ?? false;

  useEffect(() => {
    if (config?.default_view_mode) {
      setViewMode(config.default_view_mode);
    }
  }, [config?.default_view_mode]);

  useEffect(() => {
    if (!config?.default_color_scheme) return;
    document.body.classList.toggle('light', config.default_color_scheme === 'light');
  }, [config?.default_color_scheme]);

  // Loading state (no data yet)
  if (loading && nodes.length === 0) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <HudSpinner size="lg" />
      </div>
    );
  }

  // Error state (no data at all)
  if (error && nodes.length === 0) {
    return (
      <div className="min-h-screen flex items-center justify-center p-6">
        <ErrorState message={error} />
      </div>
    );
  }

  return (
    <div className="min-h-screen">
      {/* Ambient background gradients */}
      <div className="fixed inset-0 -z-10 overflow-hidden pointer-events-none">
        <div className="absolute top-[-20%] left-[-10%] w-[60%] h-[60%] rounded-full bg-accent/5 blur-[120px]" />
        <div className="absolute bottom-[-20%] right-[-10%] w-[50%] h-[50%] rounded-full bg-accent/4 blur-[100px]" />
      </div>

      {/* Main container */}
      <div className="mx-auto max-w-[1320px] px-3 sm:px-6 lg:px-8 py-4 sm:py-6">
        <AnnouncementBanner
          text={config?.announcement.text || ''}
          enabled={config?.announcement.enabled || false}
        />

        <Header
          config={config}
          viewMode={viewMode}
          onViewModeChange={setViewMode}
          wsStatus={wsStatus}
          total={total}
          online={online}
        />

        <StatsBar
          total={total}
          online={online}
          offline={offline}
          visible={showStats}
        />

        <FilterBar
          search={search}
          statusFilter={statusFilter}
          onSearchChange={setSearch}
          onStatusChange={setStatus}
          visible={showFilter}
        />

        {filteredNodes.length === 0 && nodes.length > 0 && <EmptyState />}
        {filteredNodes.length === 0 && nodes.length === 0 && !loading && <EmptyState />}

        {filteredNodes.length > 0 && viewMode === 'cards' && (
          <CardsView nodes={filteredNodes} enableGroups={enableGroups} onNodeClick={setSelectedNode} />
        )}
        {filteredNodes.length > 0 && viewMode === 'list' && (
          <ListView nodes={filteredNodes} onNodeClick={setSelectedNode} />
        )}

        <DocsGatewayCallout />

        <CustomFooterHtml html={config?.custom_html_footer || ''} />

        <Footer
          lastUpdate={lastUpdate}
          footerText={config?.footer_text}
          visible={showFooter}
        />
      </div>

      {/* Detail Modal */}
      {selectedNode && (
        <NodeDetail
          node={selectedNode}
          history={getHistory(selectedNode.uuid)}
          onClose={() => setSelectedNode(null)}
        />
      )}
    </div>
  );
}