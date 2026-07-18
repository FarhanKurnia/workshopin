import { type ReactNode } from 'react'
import { TrendingUp, TrendingDown } from 'lucide-react'
import { cn } from '@/utils/cn'

export interface StatsCardProps {
  icon: ReactNode
  label: string
  value: string
  trend?: { value: string; positive: boolean }
  className?: string
}

export function StatsCard({ icon, label, value, trend, className }: StatsCardProps) {
  return (
    <div className={cn('bg-white rounded-xl border border-border-light p-5', className)}>
      <div className="flex items-start justify-between">
        <div className="p-2 rounded-lg bg-primary-50 text-primary-500">{icon}</div>
        {trend && (
          <span
            className={cn(
              'inline-flex items-center gap-1 text-xs font-medium px-2 py-1 rounded-full',
              trend.positive
                ? 'bg-success-50 text-success-600'
                : 'bg-danger-50 text-danger-600',
            )}
          >
            {trend.positive ? (
              <TrendingUp className="w-3 h-3" />
            ) : (
              <TrendingDown className="w-3 h-3" />
            )}
            {trend.value}
          </span>
        )}
      </div>
      <div className="mt-3">
        <p className="text-2xl font-bold text-text-primary">{value}</p>
        <p className="text-sm text-text-secondary mt-0.5">{label}</p>
      </div>
    </div>
  )
}
