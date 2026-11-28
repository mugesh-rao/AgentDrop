import type { ReactNode } from 'react'
import { cn } from '../../lib/cn'

/** Scrollable page body inside the rounded main panel. */
export function Page({ children, className, wide }: { children: ReactNode; className?: string; wide?: boolean }) {
  return (
    <div className="scroll-thin h-full overflow-y-auto">
      <div className={cn('mx-auto w-full px-10 pb-12 pt-8', wide ? 'max-w-[1440px]' : 'max-w-[1240px]', className)}>
        {children}
      </div>
    </div>
  )
}

export function PageHeader({
  title,
  subtitle,
  actions,
  tabs,
  aside,
}: {
  title: ReactNode
  subtitle?: ReactNode
  actions?: ReactNode
  tabs?: ReactNode
  aside?: ReactNode
}) {
  return (
    <div className="mb-7">
      <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-3">
        <div className="min-w-[300px] flex-1">
          <h1 className="text-[22px] font-medium tracking-[-0.025em] text-ink">{title}</h1>
          {subtitle && <p className="mt-1 text-[13.5px] text-muted">{subtitle}</p>}
        </div>
        <div className="flex shrink-0 items-center gap-2">
          {actions}
          {aside}
        </div>
      </div>
      {tabs && <div className="mt-5">{tabs}</div>}
    </div>
  )
}

/** Two-pane layout: list on the left, sticky detail panel on the right. */
export function SplitView({ list, detail }: { list: ReactNode; detail?: ReactNode }) {
  return (
    <div className="flex h-full min-h-0">
      <div className="scroll-thin min-w-0 flex-1 overflow-y-auto">{list}</div>
      {detail && (
        <aside className="animate-fade scroll-thin w-[400px] shrink-0 overflow-y-auto border-l border-line bg-white/60">
          {detail}
        </aside>
      )}
    </div>
  )
}
