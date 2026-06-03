import { useTranslation } from 'react-i18next';

interface StatsBarProps {
  total: number;
  online: number;
  offline: number;
  visible: boolean;
}

export function StatsBar(props: StatsBarProps) {
  const { t } = useTranslation();
  if (!props.visible) return null;

  const stats = [
    { key: 'total', getValue: (p: StatsBarProps) => p.total, color: 'text-accent', label: t('stats.total') },
    { key: 'online', getValue: (p: StatsBarProps) => p.online, color: 'text-success', label: t('stats.online') },
    { key: 'offline', getValue: (p: StatsBarProps) => p.offline, color: 'text-text-tertiary', label: t('stats.offline') },
  ] as const;

  return (
    <div className="grid grid-cols-3 gap-2 sm:gap-3 mb-4 sm:mb-5">
      {stats.map(({ key, label, getValue, color }) => (
        <div key={key} className="glass rounded-xl px-3 sm:px-4 py-3 sm:py-3.5 text-center transition-all hover:border-border">
          <div className={`text-xl sm:text-2xl font-bold font-mono tabular-nums ${color}`}>
            {getValue(props)}
          </div>
          <div className="text-[10px] font-mono uppercase tracking-[0.15em] text-text-tertiary mt-0.5">
            {label}
          </div>
        </div>
      ))}
    </div>
  );
}