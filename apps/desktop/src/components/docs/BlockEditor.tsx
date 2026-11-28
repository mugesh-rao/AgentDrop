import {
  CheckListIcon,
  CodeIcon,
  Heading02Icon,
  LeftToRightListBulletIcon,
  PlusSignIcon,
  QuoteUpIcon,
  Table01Icon,
  TextIcon,
} from '@hugeicons/core-free-icons'
import type { IconSvgElement } from '@hugeicons/react'
import { useLayoutEffect, useRef, useState } from 'react'
import { joinBlocks, splitBlocks, toggleTask } from '../../lib/markdown'
import { Icon, Kbd } from '../ui'
import { MarkdownBlock } from './Markdown'

const INSERTS: Array<{ label: string; icon: IconSvgElement; template: string }> = [
  { label: 'Text', icon: TextIcon, template: '' },
  { label: 'Heading', icon: Heading02Icon, template: '## ' },
  { label: 'To-do', icon: CheckListIcon, template: '- [ ] ' },
  { label: 'Bullets', icon: LeftToRightListBulletIcon, template: '- ' },
  { label: 'Quote', icon: QuoteUpIcon, template: '> ' },
  { label: 'Table', icon: Table01Icon, template: '| Column | Column |\n| :--- | :--- |\n|  |  |' },
  { label: 'Code', icon: CodeIcon, template: '```\n\n```' },
]

function AutoTextarea({
  value,
  onChange,
  onDone,
  onNext,
}: {
  value: string
  onChange: (v: string) => void
  onDone: () => void
  onNext: () => void
}) {
  const ref = useRef<HTMLTextAreaElement>(null)
  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    el.style.height = 'auto'
    el.style.height = `${el.scrollHeight}px`
  }, [value])
  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    el.focus()
    el.setSelectionRange(el.value.length, el.value.length)
  }, [])
  return (
    <textarea
      ref={ref}
      value={value}
      rows={1}
      aria-label="Edit block (markdown)"
      onChange={(e) => onChange(e.target.value)}
      onBlur={onDone}
      onKeyDown={(e) => {
        if (e.key === 'Escape') {
          e.preventDefault()
          onDone()
        } else if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
          e.preventDefault()
          onNext()
        }
      }}
      className="block w-full resize-none overflow-hidden rounded-[10px] bg-white px-3 py-2 font-mono text-[13px] leading-[1.7] text-ink ring-2 ring-brand-300 focus:outline-none"
    />
  )
}

interface Editing {
  /** Changes for every newly opened editor, so a late blur from an old one is ignored. */
  session: number
  index: number
  draft: string
  /** The blocks this draft currently occupies in the saved content. */
  parts: string[]
}

/** An unfinished code fence would swallow every block after it, so close it before saving. */
function closeFence(text: string) {
  const fences = text.split('\n').filter((l) => /^\s*```/.test(l)).length
  return fences % 2 ? `${text}\n\`\`\`` : text
}

/**
 * Find our blocks again in the latest content (someone else may have added text above them).
 * If they are gone, insert instead of replacing, so another person's words are never overwritten.
 */
function locate(blocks: string[], { parts, index }: Editing) {
  const matches = (at: number) => parts.every((p, i) => blocks[at + i] === p)
  if (parts.length && matches(index)) return { at: index, count: parts.length }
  if (parts.length) {
    const at = blocks.findIndex((_, i) => matches(i))
    if (at >= 0) return { at, count: parts.length }
  }
  return { at: Math.min(index, blocks.length), count: 0 }
}

let session = 0

/**
 * Notion-style editing without a rich-text engine: the page is rendered, and clicking a block
 * opens its markdown. Every keystroke is sent to `onChange`, so others see it live.
 */
export function BlockEditor({ content, onChange }: { content: string; onChange: (content: string) => void }) {
  const blocks = splitBlocks(content)
  const [editing, setEditing] = useState<Editing | null>(null)
  const place = editing ? locate(blocks, editing) : null

  const save = (at: number, count: number, parts: string[]) => {
    const next = [...blocks]
    next.splice(at, count, ...parts)
    onChange(joinBlocks(next))
  }

  const open = (index: number, draft: string, parts: string[]) => setEditing({ session: ++session, index, draft, parts })

  const insert = (index: number, template: string) => {
    const parts = template.trim() ? [template] : []
    if (parts.length) save(index, 0, parts)
    open(index, template, parts)
  }

  const update = (draft: string) => {
    if (!editing || !place) return
    if (!draft.trim()) {
      setEditing({ ...editing, draft })
      return
    }
    const parts = splitBlocks(closeFence(draft))
    save(place.at, place.count, parts)
    setEditing({ ...editing, index: place.at, draft, parts })
  }

  const done = (from: number) => {
    if (!editing || !place || editing.session !== from) return
    // An emptied block is removed.
    if (!editing.draft.trim() && place.count) save(place.at, place.count, [])
    setEditing(null)
  }

  const view = (block: string, i: number) => (
    <div
      key={`view-${i}`}
      id={`block-${i}`}
      role="button"
      tabIndex={0}
      aria-label="Edit this block"
      onClick={() => {
        // Let people select text without opening the editor.
        if (!window.getSelection()?.toString()) open(i, block, [block])
      }}
      onKeyDown={(e) => {
        if (e.key === 'Enter' && e.target === e.currentTarget) {
          e.preventDefault()
          open(i, block, [block])
        }
      }}
      className="-mx-3 cursor-text break-words rounded-[10px] px-3 py-1 transition-colors hover:bg-card/70"
    >
      <MarkdownBlock block={block} onToggleTask={(n) => save(i, 1, [toggleTask(block, n)])} />
    </div>
  )

  return (
    <div>
      <div className="space-y-1.5 text-[14.5px] leading-[1.7] text-ink-2">
        {editing && place ? (
          <>
            {blocks.slice(0, place.at).map(view)}
            <AutoTextarea
              key={`edit-${editing.session}`}
              value={editing.draft}
              onChange={update}
              onDone={() => done(editing.session)}
              onNext={() => insert(place.at + place.count, '')}
            />
            {blocks.slice(place.at + place.count).map((b, i) => view(b, place.at + place.count + i))}
          </>
        ) : (
          blocks.map(view)
        )}
      </div>

      <div className="mt-6 flex flex-wrap items-center gap-1.5 border-t border-dashed border-line-strong pt-4">
        <span className="mr-1 flex items-center gap-1.5 text-[12.5px] text-muted">
          <Icon icon={PlusSignIcon} size={14} /> Add
        </span>
        {INSERTS.map((item) => (
          <button
            key={item.label}
            type="button"
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => insert(blocks.length, item.template)}
            className="flex h-7 items-center gap-1.5 rounded-[8px] bg-card px-2.5 text-[12.5px] text-ink-2 ring-1 ring-inset ring-line hover:bg-card-hover hover:text-ink"
          >
            <Icon icon={item.icon} size={14} />
            {item.label}
          </button>
        ))}
        <span className="ml-auto hidden items-center gap-1.5 text-[11.5px] text-faint xl:flex">
          <Kbd>Esc</Kbd> done <Kbd>Ctrl ↵</Kbd> new block
        </span>
      </div>
    </div>
  )
}
