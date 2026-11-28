import {
  BotIcon,
  CodeIcon,
  File01Icon,
  Folder01Icon,
  Pdf01Icon,
  Presentation01Icon,
  Table01Icon,
  Video01Icon,
} from '@hugeicons/core-free-icons'
import type { IconSvgElement } from '@hugeicons/react'
import { useId, type ReactNode } from 'react'
import { cn } from '../../lib/cn'
import { SOURCE_SWATCH } from '../../lib/tokens'
import type { FileKind } from '../../types/workspace'
import { Icon } from './primitives'

/* ---------------------------------- Logo ---------------------------------- */

/** The AgentDrop sliced-drop mark: a drop cut into three chunks. */
export function LogoMark({ size = 28, tile = true, className }: { size?: number; tile?: boolean; className?: string }) {
  const id = useId()
  const drop = 'M50 14 C50 14 26 46 26 62 A24 24 0 0 0 74 62 C74 46 50 14 50 14 Z'
  return (
    <svg width={size} height={size} viewBox="0 0 100 100" className={className} aria-hidden>
      <defs>
        <mask id={`${id}-m`}>
          <rect width="100" height="100" fill="white" />
          <rect x="0" y="44" width="100" height="4.5" fill="black" />
          <rect x="0" y="64" width="100" height="4.5" fill="black" />
        </mask>
      </defs>
      {tile && <rect width="100" height="100" rx="24" fill="#0B5FFF" />}
      <path d={drop} fill={tile ? '#FFFFFF' : '#0B5FFF'} mask={`url(#${id}-m)`} />
    </svg>
  )
}

export function Logo({ collapsed }: { collapsed?: boolean }) {
  return (
    <span className="flex items-center gap-2.5">
      <LogoMark size={26} />
      {!collapsed && <span className="text-[17px] font-semibold tracking-[-0.025em] text-ink">AgentDrop</span>}
    </span>
  )
}

/* --------------------------------- Avatars -------------------------------- */

const AVATAR_COLORS = ['#D98B6B', '#6B8FD9', '#B07AD1', '#7AA36B', '#D1A24A', '#5FA3A0', '#C76B8F']

function colorFor(name: string) {
  let h = 0
  for (const c of name) h = (h * 31 + c.charCodeAt(0)) >>> 0
  return AVATAR_COLORS[h % AVATAR_COLORS.length]
}

export function Avatar({
  name,
  initials,
  size = 28,
  online,
  className,
}: {
  name: string
  initials?: string
  size?: number
  online?: boolean
  className?: string
}) {
  const text =
    initials ??
    name
      .split(' ')
      .map((p) => p[0])
      .join('')
      .slice(0, 2)
      .toUpperCase()
  return (
    <span className={cn('relative inline-grid shrink-0 place-items-center rounded-full font-semibold text-white', className)}
      style={{ width: size, height: size, background: colorFor(name), fontSize: Math.max(9, size * 0.38) }}
      title={name}
    >
      {text}
      {online !== undefined && (
        <span
          className={cn(
            'absolute -bottom-px -right-px rounded-full border-2 border-white',
            online ? 'bg-ok-dot' : 'bg-faint'
          )}
          style={{ width: size * 0.36, height: size * 0.36 }}
        />
      )}
    </span>
  )
}

export function AgentAvatar({ size = 28, working, className }: { size?: number; working?: boolean; className?: string }) {
  return (
    <span
      className={cn('relative inline-grid shrink-0 place-items-center rounded-[9px] bg-brand-100 text-brand-700', className)}
      style={{ width: size, height: size, borderRadius: Math.round(size * 0.3) }}
    >
      <Icon icon={BotIcon} size={Math.round(size * 0.58)} />
      {working !== undefined && (
        <span
          className={cn('absolute -bottom-0.5 -right-0.5 rounded-full border-2 border-white', working ? 'bg-ok-dot animate-live' : 'bg-faint')}
          style={{ width: size * 0.34, height: size * 0.34 }}
        />
      )}
    </span>
  )
}

export function ActorAvatar({ name, type, size = 28 }: { name: string; type: 'human' | 'agent'; size?: number }) {
  return type === 'agent' ? <AgentAvatar size={size} /> : <Avatar name={name} size={size} />
}

export function AvatarStack({ people, size = 24, max = 4 }: { people: Array<{ name: string; type: 'human' | 'agent' }>; size?: number; max?: number }) {
  const shown = people.slice(0, max)
  const rest = people.length - shown.length
  return (
    <span className="flex items-center">
      {shown.map((p, i) => (
        <span key={p.name + i} className="rounded-full ring-2 ring-white" style={{ marginLeft: i === 0 ? 0 : -6 }}>
          <ActorAvatar name={p.name} type={p.type} size={size} />
        </span>
      ))}
      {rest > 0 && (
        <span
          className="grid place-items-center rounded-full bg-pill text-[10px] font-semibold text-ink-2 ring-2 ring-white"
          style={{ width: size, height: size, marginLeft: -6 }}
        >
          +{rest}
        </span>
      )}
    </span>
  )
}

/* ------------------------------- File icons ------------------------------- */

const KIND_META: Record<FileKind, { icon: IconSvgElement; bg: string; fg: string; label: string }> = {
  folder: { icon: Folder01Icon, bg: '#F6EAD3', fg: '#A8741F', label: 'Folder' },
  markdown: { icon: File01Icon, bg: '#EAE7E0', fg: '#4D4A44', label: 'Document' },
  deck: { icon: Presentation01Icon, bg: '#FDEBDD', fg: '#C25E1D', label: 'Presentation' },
  video: { icon: Video01Icon, bg: '#EFE5FB', fg: '#6A3FA3', label: 'Video' },
  csv: { icon: Table01Icon, bg: '#E1F3E7', fg: '#22764A', label: 'Spreadsheet' },
  pdf: { icon: Pdf01Icon, bg: '#FBE4E1', fg: '#B2392F', label: 'PDF' },
  code: { icon: CodeIcon, bg: '#E4ECFF', fg: '#0A4ED6', label: 'Code' },
}

export function FileIcon({ kind, size = 34, className }: { kind: FileKind; size?: number; className?: string }) {
  const m = KIND_META[kind]
  return (
    <span
      className={cn('inline-grid shrink-0 place-items-center', className)}
      style={{ width: size, height: size, background: m.bg, color: m.fg, borderRadius: Math.round(size * 0.28) }}
    >
      <Icon icon={m.icon} size={Math.round(size * 0.52)} />
    </span>
  )
}

/* ------------------------------ Progress bars ----------------------------- */

export function ProgressBar({
  value,
  paused,
  className,
  tone = 'brand',
  height = 6,
}: {
  value: number
  paused?: boolean
  className?: string
  tone?: 'brand' | 'ok' | 'warn' | 'ink'
  height?: number
}) {
  const color = paused
    ? 'bg-faint'
    : { brand: 'bg-brand-600', ok: 'bg-ok-dot', warn: 'bg-[#E3A33B]', ink: 'bg-ink' }[tone]
  return (
    <div className={cn('w-full overflow-hidden rounded-full bg-heat-0', className)} style={{ height }}>
      <div className={cn('h-full rounded-full transition-[width] duration-500', color)} style={{ width: `${Math.max(2, value)}%` }} />
    </div>
  )
}

/** Flow-style usage bar: a filled block with the percentage written inside it, plus a caption. */
export function UsageBar({
  icon,
  percent,
  caption,
  maxWidth = 190,
  shade,
  trailing,
}: {
  icon?: ReactNode
  percent: number
  caption: ReactNode
  maxWidth?: number
  shade?: 'strong' | 'mid' | 'light' | 'pale'
  trailing?: ReactNode
}) {
  const auto = percent >= 60 ? 'strong' : percent >= 25 ? 'mid' : percent >= 8 ? 'light' : 'pale'
  const s = shade ?? auto
  const fill = { strong: 'bg-brand-700 text-white', mid: 'bg-brand-500 text-white', light: 'bg-brand-300 text-white', pale: 'bg-brand-200 text-brand-800' }[s]
  return (
    <div className="flex items-center gap-3">
      {icon && <span className="grid w-6 shrink-0 place-items-center text-ink-2">{icon}</span>}
      <div className="flex min-w-0 flex-1 items-center gap-3">
        <span
          className={cn('grid h-[22px] shrink-0 place-items-center rounded-[5px] text-[11px] font-semibold tabular-nums', fill)}
          style={{ width: Math.max(38, (percent / 100) * maxWidth) }}
        >
          {Math.round(percent)}%
        </span>
        <span className="min-w-0 truncate text-[11px] font-semibold uppercase tracking-[0.07em] text-ink-2">{caption}</span>
      </div>
      {trailing}
    </div>
  )
}

/* ---------------------------------- Gauge --------------------------------- */

export function Gauge({ value, label, sub }: { value: number; label: string; sub: string }) {
  const r = 52
  const c = Math.PI * r
  const filled = (value / 100) * c
  return (
    <div className="relative mx-auto h-[78px] w-[136px]">
      <svg viewBox="0 0 136 78" className="absolute inset-0 h-full w-full">
        <path d="M16 70 A52 52 0 0 1 120 70" fill="none" stroke="var(--color-brand-200)" strokeWidth="14" strokeLinecap="round" />
        <path
          d="M16 70 A52 52 0 0 1 120 70"
          fill="none"
          stroke="var(--color-brand-700)"
          strokeWidth="14"
          strokeLinecap="round"
          strokeDasharray={`${filled} ${c}`}
          className="transition-[stroke-dasharray] duration-700"
        />
      </svg>
      <div className="absolute inset-x-0 bottom-0 text-center">
        <div className="text-[11.5px] text-muted">{label}</div>
        <div className="text-[16px] font-medium tabular-nums text-ink">{sub}</div>
      </div>
    </div>
  )
}

/* --------------------------------- Heatmap -------------------------------- */

const HEAT = ['bg-heat-0', 'bg-brand-200', 'bg-brand-400', 'bg-brand-600', 'bg-brand-800']
const DAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']

export function Heatmap({ weeks, months, streakFrom }: { weeks: number[][]; months: string[]; streakFrom: number }) {
  const cols = weeks.length
  return (
    <div>
      <div className="mb-2 grid items-center gap-[4px] pl-[38px]" style={{ gridTemplateColumns: `repeat(${cols}, minmax(0,1fr))` }}>
        {months.map((m, i) => (
          <span key={m} className="text-[11px] text-muted" style={{ gridColumn: `${Math.floor((i * cols) / months.length) + 1} / span 3` }}>
            {m}
          </span>
        ))}
      </div>
      <div className="flex gap-[4px]">
        <div className="flex w-[34px] shrink-0 flex-col gap-[4px]">
          {DAYS.map((d) => (
            <span key={d} className="flex flex-1 items-center text-[10.5px] text-muted">
              {d}
            </span>
          ))}
        </div>
        <div className="grid flex-1 gap-[4px]" style={{ gridTemplateColumns: `repeat(${cols}, minmax(0,1fr))` }}>
          {weeks.map((days, w) => (
            <div key={w} className="flex flex-col gap-[4px]">
              {days.map((v, d) => (
                <span
                  key={d}
                  title={`${v === 0 ? 'No' : ['', 'Light', 'Steady', 'Busy', 'Heavy'][v]} sync activity`}
                  className={cn(
                    'aspect-square w-full rounded-[3px]',
                    HEAT[v],
                    w >= streakFrom && v > 0 && 'ring-[1.5px] ring-streak'
                  )}
                />
              ))}
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}

export function HeatLegend() {
  return (
    <div className="flex items-center gap-1.5 text-[11.5px] text-muted">
      More
      {[4, 3, 2, 1].map((v) => (
        <span key={v} className={cn('h-3 w-3 rounded-[3px]', HEAT[v])} />
      ))}
      Less
    </div>
  )
}

/* ------------------------------- Chunk grid ------------------------------- */

/** Visualises a file's chunks and where each one came from (LAN, WAN, S3, pending). */
export function ChunkGrid({ progress, shares, cells = 96 }: { progress: number; shares: number[]; cells?: number }) {
  const done = Math.round((progress / 100) * cells)
  const colors = SOURCE_SWATCH
  const out: string[] = []
  for (let i = 0; i < cells; i++) {
    if (i >= done) {
      out.push('bg-heat-0')
      continue
    }
    const seed = Math.sin((i + 1) * 91.17) * 1000
    const r = (seed - Math.floor(seed)) * 100
    let acc = 0
    let pick = 0
    for (let s = 0; s < shares.length; s++) {
      acc += shares[s]
      if (r < acc) {
        pick = s
        break
      }
    }
    out.push(colors[pick] ?? colors[0])
  }
  return (
    <div className="grid grid-cols-16 gap-[3px]" style={{ gridTemplateColumns: 'repeat(16, minmax(0,1fr))' }}>
      {out.map((c, i) => (
        <span key={i} className={cn('aspect-square rounded-[3px] transition-colors duration-500', c)} />
      ))}
    </div>
  )
}

/* ------------------------------- Live stamp ------------------------------- */

/** Circular rotating text stamp, like Flow's "SHARE" badge. */
export function LiveStamp({ text = 'LIVE · P2P · LIVE · P2P · ', children }: { text?: string; children: ReactNode }) {
  const id = useId()
  return (
    <div className="relative grid h-[68px] w-[68px] place-items-center rounded-full bg-white ring-1 ring-line">
      <svg viewBox="0 0 100 100" className="absolute inset-0 h-full w-full animate-[spin_18s_linear_infinite] motion-reduce:animate-none">
        <defs>
          <path id={id} d="M50 50 m-37 0 a37 37 0 1 1 74 0 a37 37 0 1 1 -74 0" />
        </defs>
        <text className="fill-brand-700" style={{ fontSize: 10.5, letterSpacing: 2.4, fontWeight: 600 }}>
          <textPath href={`#${id}`}>{text}</textPath>
        </text>
      </svg>
      <span className="relative text-ink">{children}</span>
    </div>
  )
}

/* ---------------------------------- Stat ---------------------------------- */

export function Stat({ value, label, hint }: { value: ReactNode; label: ReactNode; hint?: ReactNode }) {
  return (
    <div>
      <div className="text-[27px] font-medium leading-none tracking-[-0.035em] tabular-nums text-ink">{value}</div>
      <div className="eyebrow mt-2 flex items-center gap-1.5">
        {label}
        {hint}
      </div>
    </div>
  )
}
