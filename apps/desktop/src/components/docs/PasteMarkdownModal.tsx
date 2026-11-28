import { Upload04Icon } from '@hugeicons/core-free-icons'
import { useRef, useState } from 'react'
import { cn } from '../../lib/cn'
import { titleFrom, wordCount } from '../../lib/markdown'
import { useDocsStore } from '../../store/useDocsStore'
import { useWorkspaceStore } from '../../store/useWorkspaceStore'
import { Button, Field, Icon, Input, Modal, Segmented, Select } from '../ui'
import { Markdown } from './Markdown'

/** Paste or drop markdown, preview it, then save it as a new page or add it to the open one. */
export function PasteMarkdownModal({
  onClose,
  currentDoc,
  onCreated,
}: {
  onClose: () => void
  currentDoc?: { id: string; title: string; folderId: string }
  onCreated: (id: string) => void
}) {
  const folders = useWorkspaceStore((s) => s.folders)
  const { createDoc, appendToDoc } = useDocsStore()
  const [text, setText] = useState('')
  const [title, setTitle] = useState('')
  const [target, setTarget] = useState<'new' | 'append'>('new')
  const [folderId, setFolderId] = useState(currentDoc?.folderId ?? folders[0]?.id ?? 'marketing')
  const [dragging, setDragging] = useState(false)
  const fileRef = useRef<HTMLInputElement>(null)

  const readFile = (file?: File) => {
    if (!file) return
    file.text().then((content) => {
      setText(content)
      setTitle(file.name.replace(/\.(md|markdown|txt)$/i, ''))
    })
  }

  const save = () => {
    if (target === 'append' && currentDoc) appendToDoc(currentDoc.id, text)
    else onCreated(createDoc(folderId, text, title || titleFrom(text)))
    onClose()
  }

  return (
    <Modal
      open
      onClose={onClose}
      title="Paste markdown"
      subtitle="Paste text or drop a .md file. It renders as you type."
      width={980}
      footer={
        <>
          <span className="mr-auto text-[12.5px] text-muted">{wordCount(text)} words</span>
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button variant="primary" disabled={!text.trim()} onClick={save}>
            {target === 'append' ? 'Add to page' : 'Create page'}
          </Button>
        </>
      }
    >
      <div className="mb-4 flex flex-wrap items-end gap-3">
        {currentDoc && (
          <Segmented
            value={target}
            onChange={setTarget}
            options={[
              { value: 'new', label: 'New page' },
              { value: 'append', label: `Add to “${currentDoc.title}”` },
            ]}
          />
        )}
        {target === 'new' && (
          <>
            <div className="w-[240px]">
              <Field label="Title">
                <Input value={title} onChange={(e) => setTitle(e.target.value)} placeholder={text ? titleFrom(text) : 'Taken from the first heading'} className="!h-9" />
              </Field>
            </div>
            <div className="w-[170px]">
              <Field label="Folder">
                <Select value={folderId} onChange={(e) => setFolderId(e.target.value)} className="w-full">
                  {folders.map((f) => (
                    <option key={f.id} value={f.id}>
                      {f.name}
                    </option>
                  ))}
                </Select>
              </Field>
            </div>
          </>
        )}
        <div className="flex-1" />
        <Button variant="secondary" icon={Upload04Icon} onClick={() => fileRef.current?.click()}>
          Choose .md file
        </Button>
        <input ref={fileRef} type="file" accept=".md,.markdown,.txt,text/markdown,text/plain" className="hidden" onChange={(e) => readFile(e.target.files?.[0])} />
      </div>

      <div className="grid h-[400px] grid-cols-2 gap-3">
        <textarea
          autoFocus
          value={text}
          aria-label="Markdown source"
          onChange={(e) => setText(e.target.value)}
          onDragOver={(e) => {
            e.preventDefault()
            setDragging(true)
          }}
          onDragLeave={() => setDragging(false)}
          onDrop={(e) => {
            e.preventDefault()
            setDragging(false)
            readFile(e.dataTransfer.files[0])
          }}
          placeholder={'# Paste markdown here\n\n- [ ] or drop a .md file'}
          className={cn(
            'scroll-thin h-full resize-none rounded-[12px] p-4 font-mono text-[12.5px] leading-relaxed text-ink ring-1 ring-inset placeholder:text-faint focus:outline-none focus:ring-2 focus:ring-brand-400',
            dragging ? 'bg-brand-50 ring-brand-400' : 'bg-card ring-line'
          )}
        />
        <div className="scroll-thin h-full overflow-y-auto rounded-[12px] bg-panel p-4 ring-1 ring-inset ring-line">
          {text.trim() ? (
            <Markdown source={text} />
          ) : (
            <div className="grid h-full place-items-center text-center text-[13px] text-muted">
              <span>
                <Icon icon={Upload04Icon} size={22} className="mx-auto mb-2" />
                The preview appears here
              </span>
            </div>
          )}
        </div>
      </div>
    </Modal>
  )
}
