import { HugeiconsIcon, type IconSvgElement } from '@hugeicons/react'
import {
  Alert02Icon,
  Cancel01Icon,
  CheckmarkCircle02Icon,
  InformationCircleIcon,
  Search01Icon,
} from '@hugeicons/core-free-icons'
import {
  forwardRef,
  type ButtonHTMLAttributes,
  type InputHTMLAttributes,
  type ReactNode,
  type SelectHTMLAttributes,
  type TextareaHTMLAttributes,
} from 'react'
import { cn } from '../../lib/cn'

/* ---------------------------------- Icon ---------------------------------- */

export function Icon({
  icon,
  size = 18,
  strokeWidth = 1.7,
  className,
}: {
  icon: IconSvgElement
  size?: number
  strokeWidth?: number
  className?: string
}) {
  return <HugeiconsIcon icon={icon} size={size} strokeWidth={strokeWidth} className={cn('shrink-0', className)} />
}

/* --------------------------------- Button --------------------------------- */

type ButtonVariant = 'primary' | 'secondary' | 'soft' | 'ghost' | 'brand' | 'danger'
type ButtonSize = 'xs' | 'sm' | 'md' | 'lg'

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant
  size?: ButtonSize
  icon?: IconSvgElement
  iconRight?: IconSvgElement
  block?: boolean
}

const BUTTON_VARIANTS: Record<ButtonVariant, string> = {
  primary: 'bg-ink text-white hover:bg-black shadow-[0_1px_2px_rgba(0,0,0,0.12)]',
  secondary: 'bg-white text-ink ring-1 ring-line-strong hover:bg-panel shadow-soft',
  soft: 'bg-pill text-ink hover:bg-pill-strong',
  ghost: 'text-ink-2 hover:bg-pill hover:text-ink',
  brand: 'bg-brand-600 text-white hover:bg-brand-700 shadow-[0_1px_2px_rgba(11,95,255,0.3)]',
  danger: 'bg-white text-bad-ink ring-1 ring-[#F1C9C4] hover:bg-bad-bg',
}

const BUTTON_SIZES: Record<ButtonSize, string> = {
  xs: 'h-7 px-2.5 text-[12px] gap-1.5 rounded-[7px]',
  sm: 'h-8 px-3 text-[12.5px] gap-1.5 rounded-lg',
  md: 'h-9 px-3.5 text-[13px] gap-2 rounded-[9px]',
  lg: 'h-11 px-5 text-[14px] gap-2 rounded-[11px]',
}

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(function Button(
  { variant = 'secondary', size = 'md', icon, iconRight, block, className, children, type = 'button', ...rest },
  ref
) {
  const iconSize = size === 'xs' ? 14 : size === 'lg' ? 18 : 16
  return (
    <button
      ref={ref}
      type={type}
      className={cn(
        'inline-flex items-center justify-center font-medium whitespace-nowrap transition-colors disabled:opacity-45',
        BUTTON_VARIANTS[variant],
        BUTTON_SIZES[size],
        block && 'w-full',
        className
      )}
      {...rest}
    >
      {icon && <Icon icon={icon} size={iconSize} />}
      {children}
      {iconRight && <Icon icon={iconRight} size={iconSize} />}
    </button>
  )
})

export function IconButton({
  icon,
  label,
  onClick,
  className,
  size = 34,
  iconSize = 18,
  badge,
  active,
}: {
  icon: IconSvgElement
  label: string
  onClick?: () => void
  className?: string
  size?: number
  iconSize?: number
  badge?: number | boolean
  active?: boolean
}) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      onClick={onClick}
      style={{ width: size, height: size }}
      className={cn(
        'relative inline-grid place-items-center rounded-[9px] text-ink-2 transition-colors hover:bg-pill hover:text-ink',
        active && 'bg-pill text-ink',
        className
      )}
    >
      <Icon icon={icon} size={iconSize} />
      {badge ? (
        <span className="absolute right-1 top-1 grid h-[15px] min-w-[15px] place-items-center rounded-full border-[1.5px] border-frame bg-bad-dot px-[3px] text-[9px] font-semibold leading-none text-white">
          {typeof badge === 'number' ? badge : ''}
        </span>
      ) : null}
    </button>
  )
}

/* ---------------------------------- Card ---------------------------------- */

export function Card({
  children,
  className,
  tone = 'soft',
  onClick,
  padded = true,
}: {
  children: ReactNode
  className?: string
  tone?: 'soft' | 'white' | 'outline'
  onClick?: () => void
  padded?: boolean
}) {
  const Tag = onClick ? 'button' : 'div'
  return (
    <Tag
      type={onClick ? 'button' : undefined}
      onClick={onClick}
      className={cn(
        'relative rounded-[14px] text-left',
        tone === 'soft' && 'bg-card ring-1 ring-inset ring-line',
        tone === 'white' && 'bg-white ring-1 ring-inset ring-line shadow-soft',
        tone === 'outline' && 'ring-1 ring-inset ring-line',
        padded && 'p-5',
        onClick && 'transition-colors hover:bg-card-hover',
        className
      )}
    >
      {children}
    </Tag>
  )
}

export function CardHeader({
  title,
  eyebrow,
  action,
  size = 'lg',
  className,
}: {
  title: ReactNode
  eyebrow?: ReactNode
  action?: ReactNode
  size?: 'lg' | 'md'
  className?: string
}) {
  return (
    <div className={cn('flex items-center justify-between gap-3', className)}>
      <h3 className={cn('font-medium tracking-[-0.02em] text-ink', size === 'lg' ? 'text-[21px]' : 'text-[15px]')}>
        {title}
      </h3>
      <div className="flex items-center gap-2">
        {eyebrow && <span className="eyebrow !text-ink-2 !font-semibold">{eyebrow}</span>}
        {action}
      </div>
    </div>
  )
}

export function Divider({ className }: { className?: string }) {
  return <div className={cn('h-px bg-line-strong/70', className)} />
}

/* ---------------------------------- Badge --------------------------------- */

export type BadgeTone = 'neutral' | 'brand' | 'ok' | 'warn' | 'bad' | 'lav' | 'ink'

const BADGE_TONES: Record<BadgeTone, string> = {
  neutral: 'bg-pill text-ink-2',
  brand: 'bg-brand-100 text-brand-800',
  ok: 'bg-ok-bg text-ok-ink',
  warn: 'bg-warn-bg text-warn-ink',
  bad: 'bg-bad-bg text-bad-ink',
  lav: 'bg-lav-bg text-lav-ink',
  ink: 'bg-ink text-white',
}

export function Badge({
  children,
  tone = 'neutral',
  icon,
  dot,
  className,
}: {
  children: ReactNode
  tone?: BadgeTone
  icon?: IconSvgElement
  dot?: boolean
  className?: string
}) {
  return (
    <span
      className={cn(
        'inline-flex h-[22px] items-center gap-1 whitespace-nowrap rounded-md px-2 text-[11.5px] font-medium',
        BADGE_TONES[tone],
        className
      )}
    >
      {dot && <span className="h-1.5 w-1.5 rounded-full bg-current opacity-80" />}
      {icon && <Icon icon={icon} size={12} strokeWidth={2} />}
      {children}
    </span>
  )
}

export function StatusDot({ tone = 'ok', live }: { tone?: 'ok' | 'idle' | 'warn' | 'bad' | 'brand'; live?: boolean }) {
  const color = {
    ok: 'bg-ok-dot',
    idle: 'bg-faint',
    warn: 'bg-[#E3A33B]',
    bad: 'bg-bad-dot',
    brand: 'bg-brand-600',
  }[tone]
  return <span className={cn('inline-block h-2 w-2 shrink-0 rounded-full', color, live && 'animate-live')} />
}

/* --------------------------------- Inputs --------------------------------- */

const FIELD =
  'w-full rounded-[10px] bg-white text-[13.5px] text-ink placeholder:text-faint ring-1 ring-inset ring-line-strong transition-shadow focus:outline-none focus:ring-2 focus:ring-brand-400'

export const Input = forwardRef<HTMLInputElement, InputHTMLAttributes<HTMLInputElement>>(function Input(
  { className, ...rest },
  ref
) {
  return <input ref={ref} className={cn(FIELD, 'h-10 px-3', className)} {...rest} />
})

export function SearchInput({
  value,
  onChange,
  placeholder = 'Search',
  className,
  autoFocus,
  shortcut,
}: {
  value: string
  onChange: (value: string) => void
  placeholder?: string
  className?: string
  autoFocus?: boolean
  shortcut?: string
}) {
  return (
    <label className={cn('relative block', className)}>
      <Icon icon={Search01Icon} size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
      <input
        value={value}
        autoFocus={autoFocus}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        className={cn(FIELD, 'h-10 pl-9', shortcut ? 'pr-12' : 'pr-8')}
      />
      {value ? (
        <button
          type="button"
          aria-label="Clear search"
          onClick={() => onChange('')}
          className="absolute right-2 top-1/2 grid h-6 w-6 -translate-y-1/2 place-items-center rounded-md text-muted hover:bg-pill"
        >
          <Icon icon={Cancel01Icon} size={13} />
        </button>
      ) : shortcut ? (
        <Kbd className="absolute right-2.5 top-1/2 -translate-y-1/2">{shortcut}</Kbd>
      ) : null}
    </label>
  )
}

export function Textarea({ className, ...rest }: TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return <textarea className={cn(FIELD, 'min-h-[84px] resize-none px-3 py-2.5 leading-relaxed', className)} {...rest} />
}

export function Select({ className, children, ...rest }: SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <div className="relative">
      <select
        className={cn(
          FIELD,
          'h-9 cursor-pointer appearance-none pl-3 pr-8 text-[13px] font-medium',
          className
        )}
        {...rest}
      >
        {children}
      </select>
      <svg
        aria-hidden
        viewBox="0 0 16 16"
        className="pointer-events-none absolute right-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted"
      >
        <path d="M4 6l4 4 4-4" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" />
      </svg>
    </div>
  )
}

export function Field({ label, hint, children }: { label: string; hint?: string; children: ReactNode }) {
  return (
    <label className="block">
      <span className="mb-1.5 block text-[13px] font-medium text-ink">{label}</span>
      {children}
      {hint && <span className="mt-1.5 block text-[12px] text-muted">{hint}</span>}
    </label>
  )
}

export function Kbd({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <kbd
      className={cn(
        'inline-flex h-5 items-center rounded-[5px] bg-white px-1.5 font-sans text-[10.5px] font-medium text-muted ring-1 ring-line-strong',
        className
      )}
    >
      {children}
    </kbd>
  )
}

/* --------------------------------- Switch --------------------------------- */

export function Switch({
  checked,
  onChange,
  label,
  size = 'md',
}: {
  checked: boolean
  onChange: (checked: boolean) => void
  label: string
  size?: 'sm' | 'md'
}) {
  const dims = size === 'sm' ? 'h-5 w-9' : 'h-6 w-[42px]'
  const knob = size === 'sm' ? 'h-4 w-4' : 'h-[18px] w-[18px]'
  const shift = size === 'sm' ? 'translate-x-4' : 'translate-x-[18px]'
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      onClick={() => onChange(!checked)}
      className={cn('relative shrink-0 rounded-full transition-colors', dims, checked ? 'bg-ink' : 'bg-[#D7D3CA]')}
    >
      <span
        className={cn(
          'absolute left-[3px] top-1/2 -translate-y-1/2 rounded-full bg-white shadow-sm transition-transform',
          knob,
          checked && shift
        )}
      />
    </button>
  )
}

/* ---------------------------- Segmented / Tabs ---------------------------- */

export function Segmented<T extends string>({
  options,
  value,
  onChange,
  size = 'md',
  className,
}: {
  options: Array<{ value: T; label: string; count?: number; icon?: IconSvgElement }>
  value: T
  onChange: (value: T) => void
  size?: 'sm' | 'md'
  className?: string
}) {
  return (
    <div className={cn('inline-flex rounded-[10px] bg-pill p-[3px]', className)} role="tablist">
      {options.map((o) => {
        const active = o.value === value
        return (
          <button
            key={o.value}
            type="button"
            role="tab"
            aria-selected={active}
            onClick={() => onChange(o.value)}
            className={cn(
              'inline-flex items-center gap-1.5 whitespace-nowrap rounded-[8px] font-medium transition-all',
              size === 'sm' ? 'h-7 px-2.5 text-[12px]' : 'h-8 px-3 text-[13px]',
              active ? 'bg-white text-ink shadow-[0_1px_2px_rgba(0,0,0,0.08)]' : 'text-ink-2 hover:text-ink'
            )}
          >
            {o.icon && <Icon icon={o.icon} size={14} />}
            {o.label}
            {o.count !== undefined && (
              <span className={cn('text-[11px] tabular-nums', active ? 'text-muted' : 'text-faint')}>{o.count}</span>
            )}
          </button>
        )
      })}
    </div>
  )
}

export function Tabs<T extends string>({
  tabs,
  value,
  onChange,
  className,
}: {
  tabs: Array<{ value: T; label: string; count?: number }>
  value: T
  onChange: (value: T) => void
  className?: string
}) {
  return (
    <div className={cn('flex gap-6 border-b border-line', className)} role="tablist">
      {tabs.map((t) => {
        const active = t.value === value
        return (
          <button
            key={t.value}
            type="button"
            role="tab"
            aria-selected={active}
            onClick={() => onChange(t.value)}
            className={cn(
              'relative -mb-px flex items-center gap-1.5 pb-2.5 text-[13.5px] transition-colors',
              active ? 'font-medium text-ink' : 'text-ink-2 hover:text-ink'
            )}
          >
            {t.label}
            {t.count !== undefined && <span className="text-[11.5px] tabular-nums text-muted">{t.count}</span>}
            {active && <span className="absolute inset-x-0 -bottom-px h-[2px] rounded-full bg-ink" />}
          </button>
        )
      })}
    </div>
  )
}

/* -------------------------------- Callout --------------------------------- */

export function Callout({
  tone = 'warn',
  title,
  children,
  action,
  className,
}: {
  tone?: 'warn' | 'info' | 'ok' | 'bad'
  title?: ReactNode
  children?: ReactNode
  action?: ReactNode
  className?: string
}) {
  const styles = {
    warn: 'bg-warn-bg ring-warn-line text-warn-ink',
    info: 'bg-brand-50 ring-brand-200 text-brand-800',
    ok: 'bg-ok-bg ring-[#BFE3CC] text-ok-ink',
    bad: 'bg-bad-bg ring-[#F1C9C4] text-bad-ink',
  }[tone]
  const icon = tone === 'ok' ? CheckmarkCircle02Icon : tone === 'info' ? InformationCircleIcon : Alert02Icon
  return (
    <div className={cn('flex items-start gap-3 rounded-[12px] px-4 py-3 ring-1 ring-inset', styles, className)}>
      <Icon icon={icon} size={18} className="mt-px" />
      <div className="min-w-0 flex-1 text-[13px] leading-relaxed">
        {title && <div className="font-semibold">{title}</div>}
        {children && <div className={title ? 'opacity-90' : undefined}>{children}</div>}
      </div>
      {action && <div className="shrink-0 self-center">{action}</div>}
    </div>
  )
}

/* ------------------------------- Empty state ------------------------------ */

export function EmptyState({
  icon,
  title,
  body,
  action,
  className,
}: {
  icon: IconSvgElement
  title: string
  body?: string
  action?: ReactNode
  className?: string
}) {
  return (
    <div className={cn('flex flex-col items-center justify-center px-6 py-12 text-center', className)}>
      <div className="mb-4 grid h-12 w-12 place-items-center rounded-[14px] bg-pill text-ink-2">
        <Icon icon={icon} size={22} />
      </div>
      <div className="text-[15px] font-medium text-ink">{title}</div>
      {body && <p className="mt-1 max-w-[340px] text-[13px] leading-relaxed text-muted">{body}</p>}
      {action && <div className="mt-4">{action}</div>}
    </div>
  )
}
