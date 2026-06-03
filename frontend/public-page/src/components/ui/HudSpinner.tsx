interface HudSpinnerProps {
  size?: 'sm' | 'md' | 'lg';
  className?: string;
}

const sizeMap = {
  sm: 'w-4 h-4 border-2',
  md: 'w-8 h-8 border-[2.5px]',
  lg: 'w-12 h-12 border-[3px]',
};

export function HudSpinner({ size = 'md', className = '' }: HudSpinnerProps) {
  return (
    <div
      className={`rounded-full animate-spin border-border-subtle ${sizeMap[size]} ${className}`}
      style={{ borderTopColor: 'var(--accent)' }}
    />
  );
}