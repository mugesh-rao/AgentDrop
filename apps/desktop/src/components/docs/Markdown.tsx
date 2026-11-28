import { Copy01Icon, Tick02Icon } from '@hugeicons/core-free-icons'
import { memo, type ReactNode } from 'react'
import { cn } from '../../lib/cn'
import { splitBlocks } from '../../lib/markdown'
import { useWorkspaceStore } from '../../store/useWorkspaceStore'
import { Icon } from '../ui'

/*
 * Renders markdown as React elements only. Raw HTML is shown as text, never executed,
 * and links are limited to safe protocols.
 */

const SAFE_URL = /^(https?:|mailto:)/i

const INLINE =
  /(`[^`\n]+`)|(!\[[^\]]*\]\([^)\s]+\))|(\[[^\]]+\]\([^)\s]+\))|(\*\*[^*]+\*\*|__[^_]+__)|(~~[^~]+~~)|(\*[^*\n]+\*|(?<![\p{L}\p{N}])_[^_\n]+_(?![\p{L}\p{N}]))|((?<![\p{L}\p{N}])@[A-Za-z][\w-]*)|(https?:\/\/[^\s)<>]+)/u

function inline(text: string, key = 'i'): ReactNode[] {
  const out: ReactNode[] = []
  let rest = text
  let n = 0
  while (rest) {
    const m = rest.match(INLINE)
    if (!m || m.index === undefined) {
      out.push(rest)
      break
    }
    if (m.index > 0) out.push(rest.slice(0, m.index))
    const token = m[0]
    const k = `${key}-${n++}`
    if (m[1]) {
      out.push(
        <code key={k} className="rounded-[5px] bg-pill px-1.5 py-0.5 font-mono text-[0.86em] text-ink">
          {token.slice(1, -1)}
        </code>
      )
    } else if (m[2]) {
      const [, alt, url] = token.match(/!\[([^\]]*)\]\(([^)\s]+)\)/)!
      out.push(
        SAFE_URL.test(url) ? <img key={k} src={url} alt={alt} className="my-1 max-w-full rounded-[10px]" /> : <span key={k}>{alt}</span>
      )
    } else if (m[3]) {
      const [, label, url] = token.match(/\[([^\]]+)\]\(([^)\s]+)\)/)!
      out.push(
        SAFE_URL.test(url) ? (
          <a key={k} href={url} target="_blank" rel="noreferrer" onClick={(e) => e.stopPropagation()} className="text-brand-700 underline decoration-brand-300 underline-offset-2">
            {inline(label, k)}
          </a>
        ) : (
          <span key={k}>{label}</span>
        )
      )
    } else if (m[4]) {
      out.push(
        <strong key={k} className="font-semibold text-ink">
          {inline(token.slice(2, -2), k)}
        </strong>
      )
    } else if (m[5]) {
      out.push(
        <del key={k} className="text-muted">
          {inline(token.slice(2, -2), k)}
        </del>
      )
    } else if (m[6]) {
      out.push(<em key={k}>{inline(token.slice(1, -1), k)}</em>)
    } else if (m[7]) {
      out.push(
        <span key={k} className="rounded-[5px] bg-brand-100 px-1 font-medium text-brand-800">
          {token}
        </span>
      )
    } else {
      out.push(
        <a key={k} href={token} target="_blank" rel="noreferrer" onClick={(e) => e.stopPropagation()} className="text-brand-700 underline decoration-brand-300 underline-offset-2">
          {token}
        </a>
      )
    }
    rest = rest.slice(m.index + token.length)
  }
  return out
}

/* ---------------------------------- Lists --------------------------------- */

interface ListNode {
  ordered: boolean
  start: number
  task?: { checked: boolean; index: number }
  text: string
  children: ListNode[]
}

function parseList(block: string): ListNode[] {
  const roots: ListNode[] = []
  const stack: Array<{ indent: number; node: ListNode }> = []
  let taskIndex = 0
  for (const line of block.split('\n')) {
    const m = line.match(/^(\s*)([-*+]|\d+[.)])\s+(.*)$/)
    if (!m) {
      const last = stack[stack.length - 1]
      if (last) last.node.text += ` ${line.trim()}`
      continue
    }
    const indent = m[1].replace(/\t/g, '    ').length
    let text = m[3]
    const task = text.match(/^\[([ xX])\]\s*(.*)$/)
    if (task) text = task[2]
    const node: ListNode = {
      ordered: /\d/.test(m[2]),
      start: parseInt(m[2], 10) || 1,
      task: task ? { checked: task[1] !== ' ', index: taskIndex++ } : undefined,
      text,
      children: [],
    }
    while (stack.length && stack[stack.length - 1].indent >= indent) stack.pop()
    if (stack.length) stack[stack.length - 1].node.children.push(node)
    else roots.push(node)
    stack.push({ indent, node })
  }
  return roots
}

function List({ nodes, onToggle }: { nodes: ListNode[]; onToggle?: (index: number) => void }) {
  if (!nodes.length) return null
  const ordered = nodes[0].ordered
  const isTask = nodes.some((n) => n.task)
  const Tag = ordered ? 'ol' : 'ul'
  return (
    <Tag start={ordered ? nodes[0].start : undefined} className={cn('space-y-1', isTask ? 'list-none' : ordered ? 'list-decimal pl-5' : 'list-disc pl-5', 'marker:text-faint')}>
      {nodes.map((n, i) => (
        <li key={i} className="pl-0.5">
          {n.task ? (
            <span className="flex items-start gap-2.5">
              <button
                type="button"
                role="checkbox"
                aria-checked={n.task.checked}
                aria-label={n.text}
                disabled={!onToggle}
                onClick={(e) => {
                  e.stopPropagation()
                  onToggle?.(n.task!.index)
                }}
                className={cn(
                  'mt-[3px] grid h-[17px] w-[17px] shrink-0 place-items-center rounded-[5px] ring-1 ring-inset transition-colors',
                  n.task.checked ? 'bg-ink text-white ring-ink' : 'bg-white ring-line-strong hover:ring-ink-2'
                )}
              >
                {n.task.checked && <Icon icon={Tick02Icon} size={12} strokeWidth={2.6} />}
              </button>
              <span className={cn(n.task.checked && 'text-muted line-through')}>{inline(n.text)}</span>
            </span>
          ) : (
            inline(n.text)
          )}
          {n.children.length > 0 && (
            <div className={cn('mt-1', isTask && 'pl-6')}>
              <List nodes={n.children} onToggle={onToggle} />
            </div>
          )}
        </li>
      ))}
    </Tag>
  )
}

/* ---------------------------------- Blocks -------------------------------- */

function CodeBlock({ block }: { block: string }) {
  const showToast = useWorkspaceStore((s) => s.showToast)
  const lines = block.split('\n')
  const lang = lines[0].replace(/^\s*(```|~~~)/, '').trim()
  const closed = lines.length > 1 && /^\s*(```|~~~)/.test(lines[lines.length - 1])
  const code = lines.slice(1, closed ? -1 : undefined).join('\n')
  return (
    <div className="overflow-hidden rounded-[12px] bg-ink">
      <div className="flex items-center justify-between px-4 pt-2.5 text-[11px] uppercase tracking-[0.08em] text-[#9C9992]">
        <span>{lang || 'code'}</span>
        <button
          type="button"
          onClick={(e) => {
            e.stopPropagation()
            navigator.clipboard?.writeText(code).then(
              () => showToast('Code copied'),
              () => showToast('Could not copy')
            )
          }}
          className="flex items-center gap-1 normal-case tracking-normal hover:text-white"
        >
          <Icon icon={Copy01Icon} size={13} /> Copy
        </button>
      </div>
      <pre className="scroll-thin overflow-x-auto px-4 pb-3.5 pt-2 font-mono text-[12.5px] leading-relaxed text-[#E8E6E1]">{code}</pre>
    </div>
  )
}

function cells(row: string) {
  return row
    .trim()
    .replace(/^\||\|$/g, '')
    .split(/(?<!\\)\|/)
    .map((c) => c.trim().replace(/\\\|/g, '|'))
}

function Table({ block }: { block: string }) {
  const rows = block.split('\n')
  const hasHead = rows.length > 1 && /^[\s|:-]+$/.test(rows[1])
  const align = hasHead ? cells(rows[1]).map((c) => (c.startsWith(':') && c.endsWith(':') ? 'text-center' : c.endsWith(':') ? 'text-right' : 'text-left')) : []
  const body = rows.slice(hasHead ? 2 : 0)
  return (
    <div className="scroll-thin overflow-x-auto rounded-[12px] bg-white ring-1 ring-line">
      <table className="w-full border-collapse text-[13.5px]">
        {hasHead && (
          <thead className="bg-card">
            <tr>
              {cells(rows[0]).map((c, i) => (
                <th key={i} className={cn('border-b border-line px-3.5 py-2 text-[12px] font-medium text-muted', align[i] ?? 'text-left')}>
                  {inline(c)}
                </th>
              ))}
            </tr>
          </thead>
        )}
        <tbody>
          {body.map((r, ri) => (
            <tr key={ri} className="border-b border-line last:border-0">
              {cells(r).map((c, i) => (
                <td key={i} className={cn('px-3.5 py-2', align[i])}>
                  {inline(c)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

export const MarkdownBlock = memo(function MarkdownBlock({ block, onToggleTask }: { block: string; onToggleTask?: (index: number) => void }) {
  const first = block.split('\n')[0]
  if (/^\s*(```|~~~)/.test(first)) return <CodeBlock block={block} />

  const heading = first.match(/^(#{1,6})\s+(.*)$/)
  if (heading) {
    const level = heading[1].length
    const Tag = `h${level}` as 'h1'
    return (
      <Tag
        className={cn(
          'text-ink',
          level === 1 && 'font-serif text-[30px] font-normal leading-tight tracking-[-0.02em]',
          level === 2 && 'pt-3 text-[20px] font-medium tracking-[-0.02em]',
          level === 3 && 'pt-1 text-[16px] font-semibold',
          level > 3 && 'text-[14px] font-semibold'
        )}
      >
        {inline(heading[2])}
      </Tag>
    )
  }
  if (/^\s*(-{3,}|\*{3,}|_{3,})\s*$/.test(block)) return <hr className="my-2 border-line-strong" />
  if (/^\s*([-*+]|\d+[.)])\s+/.test(first)) return <List nodes={parseList(block)} onToggle={onToggleTask} />
  if (/^\s*\|/.test(first)) return <Table block={block} />
  if (/^\s*>/.test(first)) {
    const inner = block.replace(/^\s*>\s?/gm, '')
    return (
      <blockquote className="space-y-2 rounded-r-[10px] border-l-[3px] border-brand-300 bg-brand-50 px-4 py-2.5">
        {splitBlocks(inner).map((b, i) => (
          <MarkdownBlock key={i} block={b} />
        ))}
      </blockquote>
    )
  }
  return (
    <p>
      {block.split('\n').map((line, i, all) => (
        <span key={i}>
          {inline(line.replace(/ {2}$|\\$/, ''), `p${i}`)}
          {i < all.length - 1 && (/ {2}$|\\$/.test(line) ? <br /> : ' ')}
        </span>
      ))}
    </p>
  )
})

export function Markdown({ source, className }: { source: string; className?: string }) {
  return (
    <div className={cn('space-y-3 break-words text-[14.5px] leading-[1.7] text-ink-2', className)}>
      {splitBlocks(source).map((b, i) => (
        <MarkdownBlock key={i} block={b} />
      ))}
    </div>
  )
}
