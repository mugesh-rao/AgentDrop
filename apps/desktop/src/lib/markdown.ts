/** Small markdown helpers for the Docs screen. See docs/Tech/Docs-Plan.md: replaced by Tiptap in phase 1. */

const FENCE = /^\s*(```|~~~)/
const HEADING = /^#{1,6}\s/
const LIST = /^\s*([-*+]|\d+[.)])\s+/
const TABLE = /^\s*\|/
const QUOTE = /^\s*>/
const RULE = /^\s*(-{3,}|\*{3,}|_{3,})\s*$/

type Kind = 'heading' | 'list' | 'table' | 'quote' | 'rule' | 'paragraph'

function kindOf(line: string): Kind {
  if (HEADING.test(line)) return 'heading'
  if (RULE.test(line)) return 'rule'
  if (LIST.test(line)) return 'list'
  if (TABLE.test(line)) return 'table'
  if (QUOTE.test(line)) return 'quote'
  return 'paragraph'
}

/** Split markdown into editable blocks. Code fences stay together, including blank lines. */
export function splitBlocks(source: string): string[] {
  const lines = source.replace(/\r\n?/g, '\n').split('\n')
  const blocks: string[] = []
  let current: string[] = []
  let currentKind: Kind | null = null

  const flush = () => {
    if (current.length) blocks.push(current.join('\n'))
    current = []
    currentKind = null
  }

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    const fence = line.match(FENCE)
    if (fence) {
      flush()
      const code = [line]
      while (++i < lines.length) {
        code.push(lines[i])
        if (lines[i].trim().startsWith(fence[1])) break
      }
      blocks.push(code.join('\n'))
      continue
    }
    if (!line.trim()) {
      flush()
      continue
    }
    const kind = kindOf(line)
    const continuesList: boolean = currentKind === 'list' && /^\s+\S/.test(line)
    if (kind === 'heading' || kind === 'rule') {
      flush()
      blocks.push(line)
      continue
    }
    if (currentKind && kind !== currentKind && !continuesList) flush()
    current.push(line)
    currentKind = continuesList ? 'list' : kind
  }
  flush()
  return blocks
}

export function joinBlocks(blocks: string[]): string {
  return blocks.filter((b) => b.trim()).join('\n\n') + '\n'
}

export function headingsOf(source: string): Array<{ level: number; text: string; block: number }> {
  return splitBlocks(source).flatMap((b, block) => {
    const m = b.match(/^(#{1,6})\s+(.*)$/)
    return m ? [{ level: m[1].length, text: m[2].replace(/[*_`]/g, ''), block }] : []
  })
}

export function titleFrom(source: string, fallback = 'Untitled'): string {
  const heading = headingsOf(source)[0]?.text
  const firstLine = source.split('\n').find((l) => l.trim())
  return (heading ?? firstLine?.replace(/^[#>\-*\d.\s[\]x]+/i, '') ?? fallback).trim().slice(0, 60) || fallback
}

/** Flip the n-th task checkbox inside a block. */
export function toggleTask(block: string, index: number): string {
  let seen = -1
  return block.replace(/^(\s*(?:[-*+]|\d+[.)])\s+)\[([ xX])\]/gm, (match, prefix: string, mark: string) => {
    seen += 1
    if (seen !== index) return match
    return `${prefix}[${mark === ' ' ? 'x' : ' '}]`
  })
}

export function wordCount(source: string): number {
  return source.split(/\s+/).filter((w) => /[\p{L}\p{N}]/u.test(w)).length
}
