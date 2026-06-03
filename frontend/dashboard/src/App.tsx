import { Routes, Route, Navigate } from 'react-router-dom';
import { useServerStore } from './store/useServerStore';
import { useEffect } from 'react';
import { I18nProvider } from './i18n/I18nContext';
import Layout from './components/Layout';
import Login from './pages/Login';
import Dashboard from './pages/Dashboard';
import AgentDetail from './pages/AgentDetail';
import Tokens from './pages/Tokens';
import Users from './pages/Users';
import Settings from './pages/Settings';
import PingTargets from './pages/PingTargets';
import ThemeEngine from './pages/ThemeEngine';
import TelegramBots from './pages/TelegramBots';
import Webhooks from './pages/Webhooks';
import WorkerJobs from './pages/WorkerJobs';
import WorkerTriggers from './pages/WorkerTriggers';
import OAuthCallback from './pages/OAuthCallback';
import ProtectedRoute from './components/ProtectedRoute';

export default function App() {
  const loadServers = useServerStore((s) => s.loadServers);

  useEffect(() => {
    loadServers();
  }, [loadServers]);

  return (
    <I18nProvider>
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route path="/auth/callback" element={<OAuthCallback />} />
        <Route
          path="/"
          element={
            <ProtectedRoute>
              <Layout />
            </ProtectedRoute>
          }
        >
          <Route index element={<Dashboard />} />
          <Route path="agent/:id" element={<AgentDetail />} />
          <Route path="tokens" element={<Tokens />} />
          <Route path="users" element={<Users />} />
          <Route path="settings" element={<Settings />} />
          <Route path="ping" element={<PingTargets />} />
          <Route path="telegram" element={<TelegramBots />} />
          <Route path="webhooks" element={<Webhooks />} />
          <Route path="worker" element={<WorkerJobs />} />
          <Route path="worker/triggers" element={<WorkerTriggers />} />
          <Route path="themes" element={<ThemeEngine />} />
        </Route>
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </I18nProvider>
  );
}
