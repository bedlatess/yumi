import { useTranslation } from 'react-i18next';
import type { AppConfig, ViewMode } from '../../types/komari';
import type { ConnectionStatus } from '../../types/events';
import { useClock } from '../../hooks/useClock';
import { StatusDot } from '../ui/StatusDot';
import { LanguageSwitcher } from '../ui/LanguageSwitcher';

interface HeaderProps {
  config: AppConfig | null;
  viewMode: ViewMode;
  onViewModeChange: (mode: ViewMode) => void;
  wsStatus: ConnectionStatus;
  total: number;
  online: number;
}

function ThemeToggle() {
  const toggle = () => {
    document.body.classList.toggle('light');
  };

  return (
    <button
      onClick={toggle}
      className="flex items-center justify-center w-8 h-8 rounded-lg border border-border-subtle bg-white/5 hover:bg-white/10 text-muted-fg hover:text-text-primary transition-colors"
      title="Toggle theme"
    >
      <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <circle cx="12" cy="12" r="5" />
        <line x1="12" y1="1" x2="12" y2="3" />
        <line x1="12" y1="21" x2="12" y2="23" />
        <line x1="4.22" y1="4.22" x2="5.64" y2="5.64" />
        <line x1="18.36" y1="18.36" x2="19.78" y2="19.78" />
        <line x1="1" y1="12" x2="3" y2="12" />
        <line x1="21" y1="12" x2="23" y2="12" />
        <line x1="4.22" y1="19.78" x2="5.64" y2="18.36" />
        <line x1="18.36" y1="5.64" x2="19.78" y2="4.22" />
      </svg>
    </button>
  );
}

export function Header({ config, viewMode, onViewModeChange, wsStatus, total, online }: HeaderProps) {
  const { t } = useTranslation();
  const { time } = useClock();
  const brand = config?.brand_name || 'Yumi';
  const subtitle = config?.page_subtitle || t('header.subtitle');

  const viewLabel = (mode: ViewMode) => {
    if (mode === 'cards') return t('header.cards');
    if (mode === 'list') return t('header.list');
    return mode;
  };

  function wsLabel(status: ConnectionStatus): string {
    switch (status) {
      case 'connected': return t('header.connected');
      case 'reconnecting': return t('header.reconnecting');
      default: return t('header.disconnected');
    }
  }

  function wsDot(status: ConnectionStatus): 'online' | 'offline' | 'pending' {
    switch (status) {
      case 'connected': return 'online';
      case 'reconnecting': return 'pending';
      default: return 'offline';
    }
  }

  return (
    <header className="glass rounded-xl px-3 sm:px-5 py-3 sm:py-3.5 mb-4 sm:mb-5 flex items-center justify-between gap-2 sm:gap-4 flex-wrap">
      <div className="flex items-center gap-2.5 sm:gap-4">
        <div className="flex items-center gap-2 sm:gap-2.5">
          <div className="flex items-center justify-center w-7 h-7 sm:w-8 sm:h-8 rounded-lg bg-accent/15">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="sm:w-[18px] sm:h-[18px]">
              <rect x="2" y="3" width="20" height="14" rx="2" ry="2" />
              <line x1="8" y1="21" x2="16" y2="21" />
              <line x1="12" y1="17" x2="12" y2="21" />
            </svg>
          </div>
          <div className="hidden sm:block">
            <div className="text-sm font-semibold text-text-primary leading-tight">{brand}</div>
            <div className="text-xs text-text-tertiary leading-tight">{subtitle}</div>
          </div>
          <div className="sm:hidden text-xs font-semibold text-text-primary font-mono">{brand}</div>
        </div>

        <div className="hidden sm:block w-px h-7 bg-border-subtle" />

        <div className="hidden sm:flex items-center gap-2 px-2.5 py-1 rounded-full border border-border-subtle bg-white/[0.03]">
          <StatusDot status={wsDot(wsStatus)} pulse={wsStatus === 'connected'} />
          <span className="text-xs font-mono text-text-secondary tracking-wide">
            {total > 0 ? `${online}/${total} ${t('header.online')}` : wsLabel(wsStatus)}
          </span>
        </div>

        <div className="sm:hidden flex items-center gap-1.5 px-2 py-0.5 rounded-full border border-border-subtle bg-white/[0.03]">
          <StatusDot status={wsDot(wsStatus)} pulse={wsStatus === 'connected'} />
          <span className="text-[10px] font-mono text-text-secondary">
            {total > 0 ? `${online}/${total}` : wsLabel(wsStatus)}
          </span>
        </div>
      </div>

      <div className="flex items-center gap-1.5 sm:gap-3">
        <div className="hidden md:flex items-center gap-1.5 text-xs font-mono text-text-secondary">
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="opacity-50">
            <circle cx="12" cy="12" r="10" />
            <polyline points="12 6 12 12 16 14" />
          </svg>
          <span className="text-text-tertiary text-[10px] uppercase tracking-widest">CST</span>
          <span className="tabular-nums">{time || '--:--:--'}</span>
        </div>

        <div className="flex rounded-lg border border-border-subtle bg-white/[0.03] p-0.5">
          {(['cards', 'list'] as ViewMode[]).map((mode) => (
            <button key={mode} onClick={() => onViewModeChange(mode)}
              className={`px-2 sm:px-2.5 py-1 text-[11px] sm:text-xs font-medium rounded-md transition-all ${
                viewMode === mode
                  ? 'bg-accent/20 text-accent shadow-[0_0_8px_var(--accent-glow)]'
                  : 'text-text-tertiary hover:text-text-secondary'
              }`}>
              {viewLabel(mode)}
            </button>
          ))}
        </div>

        {(config?.show_telegram_link ?? true) && (
          <a href="https://t.me/bedlate" target="_blank" rel="noopener noreferrer"
            className="flex items-center justify-center w-7 h-7 sm:w-8 sm:h-8 rounded-lg border border-border-subtle bg-white/5 hover:bg-white/10 text-muted-fg hover:text-[oklch(0.58_0.16_220)] transition-colors"
            title="Telegram">
            <svg width="13" height="13" viewBox="0 0 24 24" fill="currentColor" className="sm:w-[15px] sm:h-[15px]">
              <path d="M11.944 0A12 12 0 0 0 0 12a12 12 0 0 0 12 12 12 12 0 0 0 12-12A12 12 0 0 0 12 0a12 12 0 0 0-.056 0zm4.962 7.224c.1-.002.321.023.465.14a.506.506 0 0 1 .171.325c.016.093.036.306.02.472-.18 1.898-.962 6.502-1.36 8.627-.168.9-.499 1.201-.82 1.23-.696.065-1.225-.46-1.9-.902-1.056-.693-1.653-1.124-2.678-1.8-1.185-.78-.417-1.21.258-1.91.177-.184 3.247-2.977 3.307-3.23.007-.032.014-.15-.056-.212s-.174-.041-.249-.024c-.106.024-1.793 1.14-5.061 3.345-.48.33-.913.49-1.302.48-.428-.008-1.252-.241-1.865-.44-.752-.245-1.349-.374-1.297-.789.027-.216.325-.437.893-.663 3.498-1.524 5.83-2.529 6.998-3.014 3.332-1.386 4.025-1.627 4.476-1.635z" />
            </svg>
          </a>
        )}

        <ThemeToggle />
        <LanguageSwitcher />
      </div>
    </header>
  );
}