import { useCallback, useState, useEffect, useRef } from 'react';
import { fetchSettings, fetchTheme } from '../services/api';
import { adaptSettings } from '../services/adapter';
import type { AppConfig } from '../types/komari';
import type { PublicThemeResponse } from '../types/theme';

const POLL_INTERVAL = 30000;

export function useSettings(token: string) {
  const [config, setConfig] = useState<AppConfig | null>(null);
  const [theme, setTheme] = useState<PublicThemeResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const mountedRef = useRef(false);
  const requestIdRef = useRef(0);

  const load = useCallback(async () => {
    const requestId = ++requestIdRef.current;
    if (!token) {
      setLoading(false);
      return;
    }

    try {
      const [rawSettings, rawTheme] = await Promise.all([
        fetchSettings(token),
        fetchTheme(token),
      ]);
      if (mountedRef.current && requestId === requestIdRef.current) {
        setConfig(adaptSettings(rawSettings));
        setTheme(rawTheme);
        setLoading(false);
        setError(null);
      }
    } catch (err) {
      if (mountedRef.current && requestId === requestIdRef.current) {
        setError(err instanceof Error ? err.message : 'Unknown error');
        setLoading(false);
      }
    }
  }, [token]);

  useEffect(() => {
    mountedRef.current = true;
    load();
    timerRef.current = setInterval(load, POLL_INTERVAL);

    return () => {
      mountedRef.current = false;
      requestIdRef.current += 1;
      if (timerRef.current) {
        clearInterval(timerRef.current);
        timerRef.current = null;
      }
    };
  }, [load]);

  return { config, theme, loading, error, refresh: load };
}
