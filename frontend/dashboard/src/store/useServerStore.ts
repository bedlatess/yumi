import { create } from 'zustand';
import {
  getStoredServers,
  getCurrentServer,
  setCurrentServer,
  addServerAndLogin,
  removeServer as removeServerStorage,
} from '../services/api';

export interface ServerEntry {
  name: string;
  url: string;
  jwt: string;
}

interface ServerState {
  servers: ServerEntry[];
  current: ServerEntry | null;
  loadServers: () => void;
  addServer: (name: string, url: string, jwt: string) => void;
  removeServer: (name: string) => void;
  switchServer: (s: ServerEntry) => void;
}

export const useServerStore = create<ServerState>((set, get) => ({
  servers: [],
  current: null,

  loadServers: () => {
    const servers = getStoredServers();
    const current = getCurrentServer();
    set({ servers, current });
  },

  addServer: (name, url, jwt) => {
    addServerAndLogin(name, url, jwt);
    const servers = getStoredServers();
    const current = getCurrentServer();
    set({ servers, current });
  },

  removeServer: (name) => {
    removeServerStorage(name);
    const servers = getStoredServers();
    const current = getCurrentServer();
    set({ servers, current });
  },

  switchServer: (s) => {
    setCurrentServer(s);
    set({ current: s });
  },
}));
