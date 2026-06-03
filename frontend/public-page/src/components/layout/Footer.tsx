import { useTranslation } from 'react-i18next';

interface FooterProps {
  lastUpdate: string | null;
  footerText?: string;
  visible: boolean;
}

export function Footer({ lastUpdate, footerText, visible }: FooterProps) {
  const { t } = useTranslation();
  if (!visible) return null;

  const hasCustomFooter = !!(footerText && footerText.trim());

  return (
    <footer className="glass rounded-xl px-4 sm:px-5 py-3 sm:py-3.5 mt-6 sm:mt-8 flex flex-col sm:flex-row items-center sm:justify-between gap-1.5 text-[11px] sm:text-xs font-mono text-text-tertiary text-center sm:text-left">
      {hasCustomFooter ? (
        <span dangerouslySetInnerHTML={{ __html: footerText! }} />
      ) : (
        <span>{t('footer.poweredBy')}</span>
      )}
      {lastUpdate && (
        <span className="tabular-nums">
          {t('footer.lastUpdate')}: {new Date(lastUpdate).toLocaleTimeString()}
        </span>
      )}
    </footer>
  );
}