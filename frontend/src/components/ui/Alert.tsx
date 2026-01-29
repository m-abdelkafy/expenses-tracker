import { clsx } from 'clsx';
import type { ReactNode } from 'react';

interface AlertProps {
  children: ReactNode;
  variant?: 'info' | 'success' | 'warning' | 'danger';
  className?: string;
}

export function Alert({ children, variant = 'info', className }: AlertProps) {
  return (
    <div
      className={clsx(
        'px-4 py-3 rounded-lg',
        {
          'bg-blue-50 text-blue-800 border border-blue-200': variant === 'info',
          'bg-green-50 text-green-800 border border-green-200': variant === 'success',
          'bg-yellow-50 text-yellow-800 border border-yellow-200': variant === 'warning',
          'bg-red-50 text-red-800 border border-red-200': variant === 'danger',
        },
        className
      )}
    >
      {children}
    </div>
  );
}
