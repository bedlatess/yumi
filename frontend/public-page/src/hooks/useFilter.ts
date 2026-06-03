import { useState, useMemo } from 'react';
import type { NodeWithStatus } from '../types/komari';
import type { FilterStatus } from '../types/komari';

export function useFilter(nodes: NodeWithStatus[]) {
  const [search, setSearch] = useState('');
  const [statusFilter, setStatus] = useState<FilterStatus>('all');

  const filteredNodes = useMemo(() => {
    return nodes.filter((node) => {
      // Status filter
      if (statusFilter !== 'all' && node.status !== statusFilter) return false;
      // Search filter
      if (search) {
        const q = search.toLowerCase();
        const matchName = node.name.toLowerCase().includes(q);
        const matchHost = node.ipv4.toLowerCase().includes(q);
        const matchTags = node.tags.toLowerCase().includes(q);
        if (!matchName && !matchHost && !matchTags) return false;
      }
      return true;
    });
  }, [nodes, search, statusFilter]);

  return { search, setSearch, statusFilter, setStatus, filteredNodes };
}
