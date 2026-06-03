import { useEffect, useState } from 'react';
import { Outlet, Link, useLocation, useNavigate } from 'react-router-dom';
import ServerSelector from './ServerSelector';
import { clearAuth, getStoredUsername } from '../services/api';
import { useI18n } from '../i18n/I18nContext';
import { IconDashboard, IconActivity, IconKey, IconUsers, IconSettings, IconGlobe, IconX, IconTelegram, IconWebhook, IconCode } from './Icons';

export default function Layout() {
  const location = useLocation();
  const navigate = useNavigate();
  const username = getStoredUsername();
  const { t, lang, setLang } = useI18n();
  const [sidebarOpen, setSidebarOpen] = useState(false);

  const handleLogout = () => {
    clearAuth();
    navigate('/login');
  };

  const toggleLang = () => {
    setLang(lang === 'zh-CN' ? 'en' : 'zh-CN');
  };

  useEffect(() => {
    setSidebarOpen(false);
  }, [location.pathname]);

  useEffect(() => {
    document.body.style.overflow = sidebarOpen ? 'hidden' : '';
    return () => { document.body.style.overflow = ''; };
  }, [sidebarOpen]);

  const navItems = [
    { path: '/', label: t('nav.dashboard'), icon: IconDashboard },
    { path: '/ping', label: t('nav.ping'), icon: IconActivity },
    { path: '/telegram', label: 'Telegram', icon: IconTelegram },
    { path: '/webhooks', label: t('nav.webhooks'), icon: IconWebhook },
    { path: '/worker', label: t('nav.worker'), icon: IconCode },
    { path: '/worker/triggers', label: t('nav.triggers'), icon: IconWebhook },
    { path: '/tokens', label: t('nav.tokens'), icon: IconKey },
    { path: '/users', label: t('nav.users'), icon: IconUsers },
    { path: '/themes', label: t('nav.themes'), icon: IconSettings },
    { path: '/settings', label: t('nav.settings'), icon: IconSettings },
  ];

  const isActive = (path: string) => {
    if (path === '/') return location.pathname === '/';
    if (path === '/worker') return location.pathname === '/worker';
    return location.pathname === path || location.pathname.startsWith(path + '/');
  };

  return (
    <div className="relative flex h-dvh min-h-screen overflow-hidden bg-gray-950 text-gray-100">
      {sidebarOpen && (
        <button
          aria-label="Close navigation overlay"
          className="fixed inset-0 z-30 bg-black/60 backdrop-blur-sm md:hidden"
          onClick={() => setSidebarOpen(false)}
        />
      )}

      {/* Sidebar */}
      <aside
        className={`fixed inset-y-0 left-0 z-40 flex w-72 max-w-[86vw] shrink-0 flex-col overflow-y-auto border-r border-gray-800 bg-gray-900 shadow-2xl shadow-black/40 transition-transform duration-200 ease-out md:static md:z-auto md:w-60 md:max-w-none md:translate-x-0 md:shadow-none ${
          sidebarOpen ? 'translate-x-0' : '-translate-x-full'
        }`}
      >
        <div className="flex items-start justify-between gap-3 border-b border-gray-800 px-5 py-4">
          <div className="min-w-0">
            <h1 className="text-lg font-bold tracking-tight text-white select-none">
              <span className="text-primary-500">Yumi</span> <span>{t('app.title')}</span>
            </h1>
            <p className="mt-0.5 text-xs text-gray-500">{t('app.subtitle')}</p>
          </div>
          <button
            className="rounded-lg p-2 text-gray-500 hover:bg-gray-800 hover:text-white md:hidden"
            onClick={() => setSidebarOpen(false)}
            aria-label="Close navigation"
          >
            <IconX size={18} />
          </button>
        </div>

        <ServerSelector />

        <nav className="flex-1 space-y-0.5 px-3 py-3">
          {navItems.map((item) => (
            <Link
              key={item.path}
              to={item.path}
              onClick={() => setSidebarOpen(false)}
              className={`flex items-center gap-2.5 rounded-lg px-3 py-2 text-sm transition-colors ${
                isActive(item.path)
                  ? 'bg-primary-500/10 text-primary-400 font-medium'
                  : 'text-gray-400 hover:bg-gray-800/50 hover:text-gray-200'
              }`}
            >
              <item.icon size={16} className="shrink-0" />
              <span className="truncate">{item.label}</span>
            </Link>
          ))}
        </nav>

        <div className="flex items-center justify-between gap-3 border-t border-gray-800 px-4 py-3">
          <span className="min-w-0 truncate text-sm text-gray-400">{username}</span>
          <button
            onClick={handleLogout}
            className="shrink-0 text-xs text-gray-500 transition-colors hover:text-red-400"
            title={t('nav.logout')}
          >
            {t('nav.logout')}
          </button>
        </div>
      </aside>

      {/* Main content */}
      <main className="flex min-w-0 flex-1 flex-col overflow-hidden">
        {/* Top bar */}
        <div className="sticky top-0 z-20 flex items-center justify-between gap-2 border-b border-gray-800/50 bg-gray-950/90 px-3 py-2 backdrop-blur lg:px-6">
          <button
            onClick={() => setSidebarOpen(true)}
            className="inline-flex h-9 w-9 items-center justify-center rounded-lg border border-gray-800 bg-gray-900 text-gray-400 transition-colors hover:border-gray-700 hover:text-white md:hidden"
            aria-label="Open navigation"
          >
            <span className="sr-only">Open navigation</span>
            <span className="flex flex-col gap-1.5">
              <span className="block h-0.5 w-4 rounded bg-current" />
              <span className="block h-0.5 w-4 rounded bg-current" />
              <span className="block h-0.5 w-4 rounded bg-current" />
            </span>
          </button>

          <div className="min-w-0 flex-1 md:hidden">
            <span className="text-sm font-semibold text-white">
              <span className="text-primary-500">Yumi</span> {t('app.title')}
            </span>
          </div>

          <div className="ml-auto flex items-center gap-2">
            <button
              onClick={toggleLang}
              className="flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs text-gray-400 transition-colors hover:bg-gray-800 hover:text-white"
              title={t('lang.label')}
            >
              <IconGlobe size={16} />
              <span className="font-semibold tracking-wide">{lang === 'zh-CN' ? 'ZH' : 'EN'}</span>
              <span className="text-gray-600">/</span>
              <span>{lang === 'zh-CN' ? 'EN' : 'ZH'}</span>
            </button>
          </div>
        </div>
        <div className="min-w-0 flex-1 overflow-auto overscroll-contain">
          <Outlet />
        </div>
      </main>
    </div>
  );
}
