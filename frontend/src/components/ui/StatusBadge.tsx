import { Badge, type BadgeProps } from './Badge'

type StatusType =
  | 'upcoming'
  | 'ongoing'
  | 'completed'
  | 'cancelled'
  | 'draft'
  | 'pending'
  | 'received'
  | 'failed'
  | 'processing'
  | 'refunded'
  | 'confirmed'
  | 'held'
  | 'approved'
  | 'rejected'
  | 'paid'
  | 'expired'
  | 'safe'
  | 'review'
  | 'blocked'

const statusConfig: Record<StatusType, { variant: BadgeProps['variant']; label: string }> = {
  upcoming: { variant: 'accent', label: 'Upcoming' },
  ongoing: { variant: 'success', label: 'Ongoing' },
  completed: { variant: 'default', label: 'Completed' },
  cancelled: { variant: 'danger', label: 'Cancelled' },
  draft: { variant: 'default', label: 'Draft' },
  pending: { variant: 'warning', label: 'Pending' },
  received: { variant: 'accent', label: 'Received' },
  failed: { variant: 'danger', label: 'Failed' },
  processing: { variant: 'primary', label: 'Processing' },
  refunded: { variant: 'default', label: 'Refunded' },
  confirmed: { variant: 'success', label: 'Confirmed' },
  held: { variant: 'warning', label: 'Held' },
  approved: { variant: 'success', label: 'Approved' },
  rejected: { variant: 'danger', label: 'Rejected' },
  paid: { variant: 'success', label: 'Paid' },
  expired: { variant: 'default', label: 'Expired' },
  safe: { variant: 'success', label: 'Safe' },
  review: { variant: 'warning', label: 'Review' },
  blocked: { variant: 'danger', label: 'Blocked' },
}

export interface StatusBadgeProps {
  status: StatusType
  size?: BadgeProps['size']
  className?: string
}

export function StatusBadge({ status, size = 'md', className }: StatusBadgeProps) {
  const config = statusConfig[status] || { variant: 'default' as const, label: status }
  return (
    <Badge variant={config.variant} size={size} dot className={className}>
      {config.label}
    </Badge>
  )
}
