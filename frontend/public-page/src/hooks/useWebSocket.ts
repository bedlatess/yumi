import { useEffect, useRef, useState } from 'react';
import type { ConnectionStatus } from '../types/events';
import type { WsMessage } from '../types/api';
import { getConfig } from '../lib/utils';
import { WebSocketClient } from '../services/ws';

export function useWebSocket(
  token: string,
  onMessage: (agents: any[], message: WsMessage) => void,
): ConnectionStatus {
  const [status, setStatus] = useState<ConnectionStatus>('disconnected');
  const clientRef = useRef<WebSocketClient | null>(null);

  useEffect(() => {
    if (!token) return;

    const client = new WebSocketClient(
      token,
      onMessage,
      setStatus,
      getConfig().serverUrl,
    );
    clientRef.current = client;
    client.connect();

    return () => {
      client.disconnect();
      clientRef.current = null;
    };
  }, [token, onMessage]);

  return status;
}
