import { useTranslation } from 'react-i18next';

const LANGS: { code: string; label: string; native: string }[] = [
  { code: 'zh-CN', label: '中文', native: '中' },
  { code: 'en-US', label: 'English', native: 'EN' },
];

export function LanguageSwitcher() {
  const { i18n } = useTranslation();
  const current = i18n.language?.startsWith('en') ? 'en-US' : 'zh-CN';

  const toggle = () => {
    const next = current === 'zh-CN' ? 'en-US' : 'zh-CN';
    i18n.changeLanguage(next);
  };

  return (
    <button
      onClick={toggle}
      title={current === 'zh-CN' ? 'Switch to English' : '切换为中文'}
      className="flex items-center justify-center w-7 h-7 rounded-lg bg-white/[0.05] border border-white/[0.08]
        text-text-tertiary hover:text-text-primary hover:bg-white/[0.10] transition-all text-[10px] font-mono font-bold"
    >
      {current === 'zh-CN' ? 'EN' : '中'}
    </button>
  );
}