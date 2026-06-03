import { useTranslation } from 'react-i18next';

export function EmptyState() {
  const { t } = useTranslation();
  return (
    <div className="glass rounded-2xl flex flex-col items-center justify-center py-20 px-6 text-center">
      <div className="mb-6 text-muted">
        <svg width="64" height="64" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1" strokeLinecap="round" strokeLinejoin="round">
          <rect x="2" y="3" width="20" height="14" rx="2" ry="2" />
          <line x1="8" y1="21" x2="16" y2="21" />
          <line x1="12" y1="17" x2="12" y2="21" />
        </svg>
      </div>
      <h2 className="text-lg font-display tracking-[0.12em] text-text-secondary mb-2">
        {t('empty.title')}
      </h2>
      <p className="text-sm text-text-tertiary max-w-md">
        {t('empty.description')}
      </p>
    </div>
  );
}