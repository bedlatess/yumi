import { useTranslation } from 'react-i18next';
import type { FilterStatus } from '../../types/komari';

interface FilterBarProps {
  search: string;
  statusFilter: FilterStatus;
  onSearchChange: (v: string) => void;
  onStatusChange: (s: FilterStatus) => void;
  visible: boolean;
}

export function FilterBar({ search, statusFilter, onSearchChange, onStatusChange, visible }: FilterBarProps) {
  const { t } = useTranslation();
  if (!visible) return null;

  const filters: { value: FilterStatus; labelKey: string }[] = [
    { value: 'all', labelKey: 'filter.all' },
    { value: 'online', labelKey: 'filter.online' },
    { value: 'offline', labelKey: 'filter.offline' },
  ];

  return (
    <div className="flex gap-2 sm:gap-2.5 mb-4 sm:mb-5 flex-wrap">
      <div className="relative flex-1 min-w-[150px] sm:min-w-[200px]">
        <svg className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-text-tertiary pointer-events-none"
          viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="11" cy="11" r="8" /><line x1="21" y1="21" x2="16.65" y2="16.65" />
        </svg>
        <input type="text"
          className="w-full pl-9 pr-3.5 py-2 glass rounded-lg text-sm text-text-primary font-mono
            placeholder:text-text-tertiary outline-none transition-all
            focus:border-accent focus:shadow-[0_0_0_3px_var(--accent-glow)]"
          placeholder={t('filter.searchPlaceholder')}
          value={search}
          onChange={(e) => onSearchChange(e.target.value)}
        />
      </div>
      <div className="flex rounded-lg border border-border-subtle bg-white/[0.03] p-0.5">
        {filters.map((f) => (
          <button key={f.value} onClick={() => onStatusChange(f.value)}
            className={`px-2.5 sm:px-3.5 py-1.5 text-[11px] sm:text-xs font-mono font-medium rounded-md transition-all ${
              statusFilter === f.value
                ? 'bg-accent/20 text-accent shadow-[0_0_8px_var(--accent-glow)]'
                : 'text-text-tertiary hover:text-text-secondary'
            }`}>
            {t(f.labelKey)}
          </button>
        ))}
      </div>
    </div>
  );
}