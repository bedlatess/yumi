/* ── Internal event types ── */

export type ConnectionStatus = 'connected' | 'disconnected' | 'reconnecting';

export interface StatusEvent {
  type: ConnectionStatus;
  timestamp: number;
}

export interface FilterChangeEvent {
  search: string;
  status: 'all' | 'online' | 'offline';
}
