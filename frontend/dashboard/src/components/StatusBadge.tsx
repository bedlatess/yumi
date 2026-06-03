import { useI18n } from '../i18n/I18nContext';

export default function StatusBadge({ status }: { status: string }) {
  const { t } = useI18n();

  const colors: Record<string, string> = {
    online: 'bg-emerald-500/20 text-emerald-400 border-emerald-500/30',
    offline: 'bg-gray-500/20 text-gray-400 border-gray-500/30',
    error: 'bg-red-500/20 text-red-400 border-red-500/30',
  };

  const label = status === 'online'
    ? t('status.online')
    : status === 'error'
    ? t('status.error')
    : t('status.offline');

  return (
    <span
      className={`inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium border ${
        colors[status] || colors.offline
      }`}
    >
      <span
        className={`w-1.5 h-1.5 rounded-full ${
          status === 'online'
            ? 'bg-emerald-400 animate-pulse'
            : status === 'error'
            ? 'bg-red-400'
            : 'bg-gray-400'
        }`}
      />
      {label}
    </span>
  );
}
