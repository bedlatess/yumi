interface StatusDotProps {
  status: 'online' | 'offline' | 'error' | 'pending';
  pulse?: boolean;
  className?: string;
}

const styles: Record<string, string> = {
  online: 'bg-[oklch(0.72_0.14_152)] shadow-[0_0_6px_oklch(0.72_0.14_152/50%)]',
  offline: 'bg-[oklch(0.62_0.19_22)] shadow-[0_0_6px_oklch(0.62_0.19_22/50%)]',
  error: 'bg-[oklch(0.62_0.19_22)] shadow-[0_0_6px_oklch(0.62_0.19_22/50%)]',
  pending: 'bg-[oklch(0.78_0.12_82)] shadow-[0_0_6px_oklch(0.78_0.12_82/50%)]',
};

export function StatusDot({ status, pulse = false, className = '' }: StatusDotProps) {
  return (
    <span
      className={`inline-block w-2 h-2 rounded-full ${styles[status]} ${className} ${
        pulse && status === 'online' ? 'animate-pulse-dot' : ''
      }`}
    />
  );
}