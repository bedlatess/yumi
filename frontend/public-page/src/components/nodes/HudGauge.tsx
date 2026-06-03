interface HudGaugeProps {
  percent: number;
  size?: number;
  strokeWidth?: number;
  color: string;
  label: string;
  value?: string;
}

export function HudGauge({
  percent,
  size = 60,
  strokeWidth = 4.5,
  color,
  label,
  value,
}: HudGaugeProps) {
  const r = (size - strokeWidth) / 2;
  const circumference = 2 * Math.PI * r;
  const clampedPercent = Math.min(Math.max(percent, 0), 100);
  const offset = circumference * (1 - clampedPercent / 100);

  return (
    <div className="flex flex-col items-center gap-1 justify-center">
      <svg width={size} height={size} className="transform -rotate-90 flex-shrink-0">
        <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke="oklch(0.22 0.015 255 / 30%)" strokeWidth={strokeWidth} />
        <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke={color} strokeWidth={strokeWidth}
          strokeLinecap="round" strokeDasharray={circumference} strokeDashoffset={offset}
          style={{ transition: 'stroke-dashoffset 0.6s cubic-bezier(0.16, 1, 0.3, 1)' }} />
      </svg>
      <span className="text-xs font-mono font-bold leading-none tabular-nums" style={{ color }}>
        {value ?? `${Math.round(clampedPercent)}%`}
      </span>
      <span className="text-[10px] text-text-tertiary uppercase tracking-widest leading-none font-mono font-semibold">
        {label}
      </span>
    </div>
  );
}