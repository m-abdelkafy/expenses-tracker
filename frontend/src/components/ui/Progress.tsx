import { clsx } from 'clsx';

interface ProgressProps {
  value: number;
  max?: number;
  status?: 'safe' | 'warning' | 'danger';
  showLabel?: boolean;
  size?: 'sm' | 'md' | 'lg';
}

export function Progress({
  value,
  max = 100,
  status = 'safe',
  showLabel = false,
  size = 'md',
}: ProgressProps) {
  const percentage = Math.min((value / max) * 100, 100);

  return (
    <div className="w-full">
      <div
        className={clsx('bg-gray-200 rounded-full overflow-hidden', {
          'h-2': size === 'sm',
          'h-3': size === 'md',
          'h-4': size === 'lg',
        })}
      >
        <div
          className={clsx('h-full rounded-full transition-all duration-300', {
            'bg-budget-safe': status === 'safe',
            'bg-budget-warning': status === 'warning',
            'bg-budget-danger': status === 'danger',
          })}
          style={{ width: `${percentage}%` }}
        />
      </div>
      {showLabel && (
        <div className="mt-1 text-xs text-gray-500 text-right">
          {percentage.toFixed(1)}%
        </div>
      )}
    </div>
  );
}
