import { useTranslation } from 'react-i18next';

interface ErrorStateProps {
  message: string;
}

export function ErrorState({ message }: ErrorStateProps) {
  const { t } = useTranslation();
  return (
    <div className="glass rounded-2xl flex flex-col items-center justify-center py-20 px-6 text-center max-w-lg mx-auto">
      <div className="mb-5 flex items-center justify-center w-16 h-16 rounded-full border-2 border-danger/30 text-danger text-2xl font-bold font-mono">
        !
      </div>
      <h2 className="text-lg font-display tracking-[0.12em] text-danger mb-2">
        {t('error.title')}
      </h2>
      <p className="text-sm text-text-secondary mb-6">{message}</p>
      <button
        onClick={() => window.location.reload()}
        className="px-5 py-2 text-sm font-mono font-medium tracking-wide rounded-lg border border-border
          text-accent hover:bg-accent/10 transition-colors"
      >
        {t('error.retry')}
      </button>
    </div>
  );
}