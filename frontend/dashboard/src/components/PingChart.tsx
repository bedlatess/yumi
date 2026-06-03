import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, Legend } from 'recharts';
import type { PingChartPoint } from '../types';

const SOURCE_COLORS = [
  '#6366f1', '#10b981', '#f59e0b', '#3b82f6', '#ef4444',
  '#8b5cf6', '#ec4899', '#14b8a6', '#f97316', '#84cc16',
];

interface Props {
  points: PingChartPoint[];
  height?: number;
}

export default function PingChart({ points, height = 300 }: Props) {
  if (points.length === 0) {
    return (
      <div className="flex items-center justify-center text-gray-500 text-sm" style={{ height }}>
        No chart data available
      </div>
    );
  }

  // Collect all unique source names
  const sourceNames = new Set<string>();
  for (const p of points) {
    Object.keys(p.values).forEach((k) => sourceNames.add(k));
  }
  const sources = Array.from(sourceNames);

  const CustomTooltip = ({ active, payload, label }: any) => {
    if (!active || !payload || payload.length === 0) return null;
    return (
      <div className="bg-gray-800 border border-gray-700 rounded-lg p-3 shadow-xl text-xs">
        <div className="text-gray-400 mb-2 font-mono">{label}</div>
        {payload.map((entry: any, idx: number) => (
          <div key={idx} className="flex items-center justify-between gap-4 py-0.5">
            <div className="flex items-center gap-1.5">
              <span className="w-2 h-2 rounded-full" style={{ backgroundColor: entry.color }} />
              <span className="text-gray-300">{entry.name}</span>
            </div>
            <span className="text-white font-mono font-semibold">{typeof entry.value === 'number' ? entry.value.toFixed(1) : entry.value} ms</span>
          </div>
        ))}
      </div>
    );
  };

  return (
    <ResponsiveContainer width="100%" height={height}>
      <LineChart data={points}>
        <CartesianGrid strokeDasharray="3 3" stroke="#1f2937" />
        <XAxis dataKey="timestamp" tick={{ fontSize: 10, fill: '#6b7280' }} interval="preserveStartEnd" />
        <YAxis tick={{ fontSize: 10, fill: '#6b7280' }} unit="ms" width={50} domain={['auto', 'auto']} />
        <Tooltip content={<CustomTooltip />} />
        <Legend
          wrapperStyle={{ fontSize: '11px', paddingTop: '8px' }}
          iconType="circle"
          iconSize={8}
        />
        {sources.map((source, idx) => (
          <Line
            key={source}
            type="monotone"
            dataKey={(d: PingChartPoint) => d.values[source]}
            name={source}
            stroke={SOURCE_COLORS[idx % SOURCE_COLORS.length]}
            strokeWidth={2}
            dot={false}
            connectNulls={false}
            isAnimationActive={false}
          />
        ))}
      </LineChart>
    </ResponsiveContainer>
  );
}
