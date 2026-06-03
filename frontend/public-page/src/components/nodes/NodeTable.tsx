import { useMemo, useState } from 'react';
import {
  useReactTable,
  getCoreRowModel,
  getSortedRowModel,
  flexRender,
  createColumnHelper,
} from '@tanstack/react-table';
import type { SortingState } from '@tanstack/react-table';
import { useTranslation } from 'react-i18next';
import type { NodeWithStatus } from '../../types/komari';
import { StatusDot } from '../ui/StatusDot';
import { RegionFlag } from '../ui/RegionFlag';
import { formatUptime } from '../../lib/utils';

interface NodeTableProps {
  nodes: NodeWithStatus[];
  onNodeClick: (node: NodeWithStatus) => void;
}

const columnHelper = createColumnHelper<NodeWithStatus>();

/* ── Komari-style wide progress strip ── */
function ProgressStrip({ pct, detail, colorVar }: { pct: number; detail: string; colorVar: string }) {
  const barColor = pct > 90 ? 'var(--danger)' : pct > 75 ? 'var(--warning)' : `var(--${colorVar})`;
  const clamped = Math.min(Math.max(pct, 0), 100);
  return (
    <div className="flex items-center gap-3 w-full min-w-[140px]">
      <div className="flex-1 h-1.5 rounded-full bg-[var(--bar-track)] border border-[var(--bar-track-border)] overflow-hidden relative">
        {/* subtle tick marks — dark overlay */}
        <div className="absolute inset-0 flex items-center" aria-hidden>
          {[20, 40, 60, 80].map((x) => (
            <div key={x} className="absolute top-0 bottom-0 w-px bg-[var(--bar-track-border)]" style={{ left: `${x}%` }} />
          ))}
        </div>
        <div className="h-full rounded-full transition-all duration-500 ease-out" style={{ width: `${clamped}%`, background: barColor }} />
      </div>
      <span className="text-[11px] font-mono font-bold tabular-nums w-9 text-right" style={{ color: barColor }}>
        {Math.round(clamped)}%
      </span>
      <span className="text-[10px] font-mono text-text-tertiary w-[90px] text-right hidden lg:inline truncate">
        {detail}
      </span>
    </div>
  );
}

/* ── Network dual-line cell ── */
function NetworkCell({ down, up }: { down: number; up: number }) {
  const fmt = (v: number) => {
    if (v < 1024) return `${v.toFixed(0)} B/s`;
    if (v < 1048576) return `${(v / 1024).toFixed(1)} KB/s`;
    if (v < 1073741824) return `${(v / 1048576).toFixed(1)} MB/s`;
    return `${(v / 1073741824).toFixed(2)} GB/s`;
  };
  return (
    <div className="text-[11px] font-mono space-y-0.5 min-w-[90px]">
      <div className="flex items-center gap-1.5 text-success">
        <span className="text-[9px]">&#8595;</span>
        <span className="tabular-nums">{fmt(down)}</span>
      </div>
      <div className="flex items-center gap-1.5 text-accent">
        <span className="text-[9px]">&#8593;</span>
        <span className="tabular-nums">{fmt(up)}</span>
      </div>
    </div>
  );
}

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
  return `${(bytes / Math.pow(1024, i)).toFixed(1)} ${units[i]}`;
}

function useColumns(t: (key: string) => string) {
  return useMemo(() => [
    columnHelper.accessor('status', {
      header: '',
      cell: (info) => <StatusDot status={info.getValue()} pulse={info.getValue() === 'online'} />,
      enableSorting: true,
      size: 36,
    }),
    columnHelper.accessor('name', {
      header: t('list.name'),
      cell: (info) => (
        <div className="flex items-center gap-2 min-w-0">
          <RegionFlag country={info.row.original.country} />
          <div className="min-w-0">
            <div className="font-semibold text-[13px] text-text-primary truncate font-mono">
              {info.getValue()}
            </div>
            <div className="text-[10px] text-text-tertiary font-mono truncate">
              {info.row.original.ipv4}
            </div>
          </div>
        </div>
      ),
      size: 220,
    }),
    columnHelper.accessor('country', {
      header: 'REGION',
      cell: (info) => (
        <span className="text-[11px] font-mono text-text-secondary uppercase tracking-wider">
          {info.getValue() || '--'}
        </span>
      ),
      enableSorting: true,
      size: 80,
    }),
    columnHelper.accessor('os', {
      header: 'OS/ARCH',
      cell: (info) => (
        <div className="flex items-center gap-1.5">
          <span className="text-[11px] font-mono px-1.5 py-0.5 rounded-md bg-[var(--chip-bg)] border border-[var(--chip-border)]
            text-text-secondary whitespace-nowrap">
            {info.getValue() || '--'}
          </span>
          <span className="text-[10px] font-mono text-text-tertiary hidden md:inline">
            {info.row.original.arch || '--'}
          </span>
        </div>
      ),
      enableSorting: true,
      size: 120,
    }),
    columnHelper.accessor((row) => ({
      pid: row.stats?.cpu.usage ?? -1,
      detail: ' ',
    }), {
      id: 'cpu',
      header: t('list.cpu'),
      cell: (info) => info.getValue().pid >= 0
        ? <ProgressStrip pct={info.getValue().pid} detail="" colorVar="bar-cpu" />
        : <span className="text-[11px] text-text-tertiary font-mono">--</span>,
      enableSorting: true,
      size: 180,
    }),
    columnHelper.accessor((row) => ({
      pid: row.stats?.ram.used_percent ?? -1,
      detail: row.stats && row.stats.ram.total > 0
        ? `${formatBytes(row.stats.ram.used)} / ${formatBytes(row.stats.ram.total)}`
        : '--',
    }), {
      id: 'mem',
      header: t('list.ram'),
      cell: (info) => info.getValue().pid >= 0
        ? <ProgressStrip pct={info.getValue().pid} detail={info.getValue().detail} colorVar="bar-mem" />
        : <span className="text-[11px] text-text-tertiary font-mono">--</span>,
      enableSorting: true,
      size: 220,
    }),
    columnHelper.accessor((row) => ({
      pid: row.stats?.disk.used_percent ?? -1,
      detail: row.stats && row.stats.disk.total > 0
        ? `${formatBytes(row.stats.disk.used)} / ${formatBytes(row.stats.disk.total)}`
        : '--',
    }), {
      id: 'disk',
      header: t('list.disk'),
      cell: (info) => info.getValue().pid >= 0
        ? <ProgressStrip pct={info.getValue().pid} detail={info.getValue().detail} colorVar="bar-disk" />
        : <span className="text-[11px] text-text-tertiary font-mono">--</span>,
      enableSorting: true,
      size: 220,
    }),
    columnHelper.accessor((row) => ({
      down: row.stats?.network.down ?? 0,
      up: row.stats?.network.up ?? 0,
    }), {
      id: 'net',
      header: t('list.network'),
      cell: (info) => <NetworkCell down={info.getValue().down} up={info.getValue().up} />,
      enableSorting: false,
      size: 110,
    }),
    columnHelper.accessor('uptime', {
      header: t('list.uptime'),
      cell: (info) => (
        <span className="text-[12px] font-mono font-bold tabular-nums text-text-primary whitespace-nowrap">
          {formatUptime(info.getValue())}
        </span>
      ),
      enableSorting: true,
      size: 90,
    }),
    columnHelper.accessor('group', {
      header: t('list.group'),
      cell: (info) => (
        <span className="text-[11px] font-mono text-text-secondary">
          {info.getValue() || '--'}
        </span>
      ),
      enableSorting: true,
      size: 80,
    }),
  ], [t]);
}

export function NodeTable({ nodes, onNodeClick }: NodeTableProps) {
  const { t } = useTranslation();
  const columns = useColumns(t);
  const [sorting, setSorting] = useState<SortingState>([]);
  const data = useMemo(() => nodes, [nodes]);

  const table = useReactTable({
    data,
    columns,
    state: { sorting },
    onSortingChange: setSorting,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
  });

  if (nodes.length === 0) return null;

  return (
    <div className="glass rounded-2xl overflow-hidden w-full">
      <div className="overflow-x-auto">
        <table className="w-full font-mono text-sm">
          <thead>
            {table.getHeaderGroups().map((headerGroup) => (
              <tr key={headerGroup.id} className="border-b border-[var(--border-subtle)]">
                {headerGroup.headers.map((header) => (
                  <th key={header.id} onClick={header.column.getToggleSortingHandler()}
                    className={`px-3 sm:px-4 py-3 text-left text-[10px] font-semibold uppercase tracking-[0.1em] whitespace-nowrap select-none
                      text-text-tertiary
                      ${header.column.getCanSort() ? 'cursor-pointer hover:text-text-secondary transition-colors' : ''}`}
                    style={{ width: header.column.getSize() !== 150 ? header.column.getSize() : undefined }}
                  >
                    {flexRender(header.column.columnDef.header, header.getContext())}
                    {{ asc: ' ▲', desc: ' ▼' }[header.column.getIsSorted() as string] ?? ''}
                  </th>
                ))}
              </tr>
            ))}
          </thead>
          <tbody>
            {table.getRowModel().rows.map((row) => (
              <tr key={row.id}
                onClick={() => onNodeClick(row.original)}
                className={`border-b border-[var(--border-subtle)] last:border-b-0 transition-colors cursor-pointer
                  ${row.original.status === 'online'
                    ? 'hover:bg-success/5'
                    : 'hover:bg-white/[0.02]'
                  }`}
              >
                {row.getVisibleCells().map((cell) => (
                  <td key={cell.id} className="px-3 sm:px-4 py-3 text-[13px]">
                    {flexRender(cell.column.columnDef.cell, cell.getContext())}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}