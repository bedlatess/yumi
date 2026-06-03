import { useState, useEffect, useCallback, useRef } from 'react';
import { fetchStatus } from '../services/api';
import { adaptAgentList } from '../services/adapter';
import { useWebSocket } from './useWebSocket';
import type { NodeWithStatus } from '../types/komari';
import type { ConnectionStatus } from '../types/events';
import type { WsMessage } from '../types/api';

export function useNodes(token: string, onFullUpdate?: () => void) {
  const [nodes, setNodes] = useState<NodeWithStatus[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [lastUpdate, setLastUpdate] = useState<string | null>(null);

  const onFullUpdateRef = useRef(onFullUpdate);
  onFullUpdateRef.current = onFullUpdate;

  const onMessageRef = useRef((agents: any[], message: WsMessage) => {
    setNodes(adaptAgentList(agents));
    setLastUpdate(new Date().toISOString());
    setLoading(false);
    setError(null);
    if (message.type === 'full_update') {
      onFullUpdateRef.current?.();
    }
  });

  const wsStatus = useWebSocket(token, useCallback((agents: any[], message: WsMessage) => {
    onMessageRef.current(agents, message);
  }, []));

  // Initial HTTP fetch
  useEffect(() => {
    if (!token) {
      setLoading(false);
      setError('Missing API token. Append ?token=YOUR_PUBLIC_TOKEN to the URL, or set window.YUMI_CONFIG.token in /yumi.config.js.');
      return;
    }
    let cancelled = false;
    setLoading(true);

    fetchStatus(token)
      .then((agents) => {
        if (!cancelled) {
          setNodes(adaptAgentList(agents));
          setLastUpdate(new Date().toISOString());
          setLoading(false);
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : 'Failed to fetch');
          setLoading(false);
        }
      });

    return () => { cancelled = true; };
  }, [token]);

  const online = nodes.filter((n) => n.status === 'online').length;
  const offline = nodes.filter((n) => n.status === 'offline').length;

  return { nodes, online, offline, total: nodes.length, wsStatus, lastUpdate, loading, error };
}
