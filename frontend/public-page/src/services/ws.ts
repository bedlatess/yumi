/* ── WebSocket Client Service ── */

import type { PublicAgent, WsMessage } from '../types/api';

const MAX_BACKOFF = 30000;
const INITIAL_BACKOFF = 1000;
const PING_INTERVAL = 30000;

type MessageHandler = (agents: PublicAgent[], message: WsMessage) => void;
type StatusHandler = (status: 'connected' | 'disconnected' | 'reconnecting') => void;

export class WebSocketClient {
  private ws: WebSocket | null = null;
  private backoff = INITIAL_BACKOFF;
  private pingTimer: ReturnType<typeof setInterval> | null = null;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private destroyed = false;
  private token: string;
  private serverUrl: string;
  private onMessage: MessageHandler;
  private onStatusChange: StatusHandler;

  constructor(
    token: string,
    onMessage: MessageHandler,
    onStatusChange: StatusHandler,
    serverUrl?: string,
  ) {
    this.token = token;
    this.serverUrl = serverUrl || this.buildUrl();
    this.onMessage = onMessage;
    this.onStatusChange = onStatusChange;
  }

  private buildUrl(): string {
    const protocol = window.location.protocol === 'https:' ? 'wss://' : 'ws://';
    return `${protocol}${window.location.host}/ws/public`;
  }

  private urlWithToken(): string {
    const url = new URL(this.serverUrl, window.location.origin);
    url.searchParams.set('token', this.token);
    return url.toString();
  }

  connect(): void {
    if (this.destroyed || this.ws?.readyState === WebSocket.OPEN) return;
    this.cleanup();

    this.ws = new WebSocket(this.urlWithToken());

    this.ws.onopen = () => {
      this.backoff = INITIAL_BACKOFF;
      this.onStatusChange('connected');
      this.startPing();
    };

    this.ws.onmessage = (event: MessageEvent) => {
      try {
        const msg: WsMessage = JSON.parse(event.data);
        if (msg.type === 'status_update' || msg.type === 'full_update') {
          this.onMessage(msg.payload?.agents || [], msg);
        }
      } catch {
        // ignore malformed messages
      }
    };

    this.ws.onclose = () => {
      this.stopPing();
      if (!this.destroyed) {
        this.onStatusChange('reconnecting');
        this.scheduleReconnect();
      }
    };

    this.ws.onerror = () => {
      this.ws?.close();
    };
  }

  disconnect(): void {
    this.destroyed = true;
    this.cleanup();
  }

  private cleanup(): void {
    this.stopPing();
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    if (this.ws) {
      this.ws.onopen = null;
      this.ws.onmessage = null;
      this.ws.onclose = null;
      this.ws.onerror = null;
      this.ws.close();
      this.ws = null;
    }
  }

  private scheduleReconnect(): void {
    if (this.destroyed) return;
    this.reconnectTimer = setTimeout(() => {
      if (!this.destroyed) {
        this.connect();
      }
    }, this.backoff);
    this.backoff = Math.min(this.backoff * 2, MAX_BACKOFF);
  }

  private startPing(): void {
    this.stopPing();
    this.pingTimer = setInterval(() => {
      if (this.ws?.readyState === WebSocket.OPEN) {
        this.ws.send(JSON.stringify({ type: 'ping' }));
      }
    }, PING_INTERVAL);
  }

  private stopPing(): void {
    if (this.pingTimer) {
      clearInterval(this.pingTimer);
      this.pingTimer = null;
    }
  }
}
