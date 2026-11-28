import { Cancel01Icon, CheckmarkCircle02Icon } from '@hugeicons/core-free-icons'
import { useEffect, useRef, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { cn } from '../../lib/cn'
import { useWorkspaceStore } from '../../store/useWorkspaceStore'
import { Icon, IconButton } from './primitives'

function useEscape(active: boolean, onClose: () => void) {
  useEffect(() => {
    if (!active) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [active, onClose])
}

/* ---------------------------------- Modal --------------------------------- */

export function Modal({
  open,
  onClose,
  title,
  subtitle,
  children,
  footer,
  width = 520,
  bare,
  className,
}: {
  open: boolean
  onClose: () => void
  title?: ReactNode
  subtitle?: ReactNode
  children: ReactNode
  footer?: ReactNode
  width?: number
  /** No header/padding: the child controls the whole layout (used by Settings). */
  bare?: boolean
  className?: string
}) {
  useEscape(open, onClose)
  if (!open) return null
  return createPortal(
    <div className="fixed inset-0 z-50 grid place-items-center p-6">
      <div className="animate-fade absolute inset-0 bg-[#1C1A16]/30 backdrop-blur-[2px]" onClick={onClose} />
      <div
        role="dialog"
        aria-modal="true"
        className={cn(
          'animate-pop relative flex max-h-[calc(100vh-48px)] w-full flex-col overflow-hidden rounded-[18px] bg-white shadow-pop',
          className
        )}
        style={{ maxWidth: width }}
      >
        {bare ? (
          children
        ) : (
          <>
            <div className="flex items-start justify-between gap-4 px-6 pb-1 pt-5">
              <div>
                {title && <h2 className="text-[19px] font-medium tracking-[-0.02em] text-ink">{title}</h2>}
                {subtitle && <p className="mt-1 text-[13.5px] text-muted">{subtitle}</p>}
              </div>
              <IconButton icon={Cancel01Icon} label="Close" onClick={onClose} className="-mr-2 -mt-1" />
            </div>
            <div className="scroll-thin overflow-y-auto px-6 pb-5 pt-4">{children}</div>
            {footer && <div className="flex items-center justify-end gap-2 border-t border-line bg-panel px-6 py-3.5">{footer}</div>}
          </>
        )}
      </div>
    </div>,
    document.body
  )
}

/* --------------------------------- Popover -------------------------------- */

export function Popover({
  open,
  onClose,
  anchor,
  children,
  align = 'right',
  width = 320,
  className,
}: {
  open: boolean
  onClose: () => void
  anchor: ReactNode
  children: ReactNode
  align?: 'left' | 'right'
  width?: number
  className?: string
}) {
  const ref = useRef<HTMLDivElement>(null)
  useEscape(open, onClose)
  useEffect(() => {
    if (!open) return
    const onDown = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) onClose()
    }
    window.addEventListener('mousedown', onDown)
    return () => window.removeEventListener('mousedown', onDown)
  }, [open, onClose])
  return (
    <div ref={ref} className="relative">
      {anchor}
      {open && (
        <div
          className={cn(
            'animate-pop absolute top-[calc(100%+8px)] z-40 overflow-hidden rounded-[14px] bg-white shadow-pop',
            align === 'right' ? 'right-0' : 'left-0',
            className
          )}
          style={{ width }}
        >
          {children}
        </div>
      )}
    </div>
  )
}

export function MenuItem({
  icon,
  children,
  onClick,
  trailing,
  danger,
}: {
  icon?: Parameters<typeof Icon>[0]['icon']
  children: ReactNode
  onClick?: () => void
  trailing?: ReactNode
  danger?: boolean
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        'flex w-full items-center gap-3 px-4 py-2.5 text-left text-[13.5px] transition-colors hover:bg-panel',
        danger ? 'text-bad-ink' : 'text-ink'
      )}
    >
      {icon && <Icon icon={icon} size={17} className={danger ? '' : 'text-ink-2'} />}
      <span className="flex-1">{children}</span>
      {trailing}
    </button>
  )
}

/* ---------------------------------- Toast --------------------------------- */

export function Toaster() {
  const toast = useWorkspaceStore((s) => s.toast)
  const clearToast = useWorkspaceStore((s) => s.clearToast)
  useEffect(() => {
    if (!toast) return
    const t = window.setTimeout(clearToast, 3200)
    return () => window.clearTimeout(t)
  }, [toast, clearToast])
  if (!toast) return null
  return createPortal(
    <div className="pointer-events-none fixed inset-x-0 bottom-6 z-[60] flex justify-center">
      <div
        key={toast.id}
        role="status"
        className="animate-pop pointer-events-auto flex items-center gap-2.5 rounded-full bg-ink py-2.5 pl-3.5 pr-4 text-[13px] font-medium text-white shadow-pop"
      >
        <Icon icon={CheckmarkCircle02Icon} size={17} className="text-[#7FD4A0]" />
        {toast.message}
      </div>
    </div>,
    document.body
  )
}
