import { useState, type ReactNode } from 'react'
import { cn } from '@/utils/cn'

export interface TabItem {
  label: string
  value: string
  content?: ReactNode
}

export interface TabsProps {
  items: TabItem[]
  activeTab?: string
  onChange?: (value: string) => void
  className?: string
}

export function Tabs({ items, activeTab, onChange, className }: TabsProps) {
  const [internalActive, setInternalActive] = useState(items[0]?.value)
  const active = activeTab ?? internalActive

  const handleChange = (value: string) => {
    setInternalActive(value)
    onChange?.(value)
  }

  return (
    <div className={className}>
      <div className="flex border-b border-border-light">
        {items.map((item) => (
          <button
            key={item.value}
            onClick={() => handleChange(item.value)}
            className={cn(
              'px-4 py-3 text-sm font-medium transition-colors relative',
              active === item.value
                ? 'text-primary-600'
                : 'text-text-secondary hover:text-text-primary',
            )}
          >
            {item.label}
            {active === item.value && (
              <span className="absolute bottom-0 left-0 right-0 h-0.5 bg-primary-500 rounded-full" />
            )}
          </button>
        ))}
      </div>
      <div className="mt-4">
        {items.find((item) => item.value === active)?.content}
      </div>
    </div>
  )
}
