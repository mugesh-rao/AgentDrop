import { BotIcon, File01Icon, Folder01Icon, Search01Icon, ZapIcon } from '@hugeicons/core-free-icons'
import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Page } from '../components/layout/Page'
import { AgentAvatar, Avatar, Badge, EmptyState, FileIcon, Icon, Segmented, Switch } from '../components/ui'
import { getClients } from '../services/dataSource'
import { mapSearchHit } from '../services/mappers'
import { useWorkspaceStore } from '../store/useWorkspaceStore'
import { FILE_STATUS_TONE } from '../lib/tokens'
import type { SearchHit } from '../types/workspace'

function Highlight({ text, term }: { text: string; term: string }) {
  if (!term) return <>{text}</>
  const idx = text.toLowerCase().indexOf(term.toLowerCase())
  if (idx < 0) return <>{text}</>
  return (
    <>
      {text.slice(0, idx)}
      <mark className="rounded-[3px] bg-brand-200 px-0.5 text-brand-900">{text.slice(idx, idx + term.length)}</mark>
      {text.slice(idx + term.length)}
    </>
  )
}

const SUGGESTIONS = ['pricing', 'launch', 'cloudflare']

export function SearchPage() {
  const navigate = useNavigate()
  const { files, agents, teammates, folders, settings, updateSettings } = useWorkspaceStore()
  const [query, setQuery] = useState('')
  const [scope, setScope] = useState<'everything' | 'content' | 'files' | 'people'>('everything')

  const term = query.trim().toLowerCase()
  const [rawHits, setRawHits] = useState<SearchHit[]>([])

  useEffect(() => {
    const q = query.trim()
    if (!q) return
    const clients = getClients()
    if (!clients) return
    let cancelled = false
    void clients.search
      .search({ workspaceId: '', query: q, folderId: '', mode: 'hybrid', limit: 30 })
      .then((res) => {
        if (!cancelled) {
          setRawHits(res.hits.map(mapSearchHit))
        }
      })
      .catch(() => {})
    return () => {
      cancelled = true
    }
  }, [query])

  const contentHits = term ? rawHits.filter((h) => !settings.hideSuperseded || h.status !== 'Superseded') : []
  const fileHits = files.filter((f) => term && f.name.toLowerCase().includes(term))
  const folderHits = folders.filter((f) => term && f.name.toLowerCase().includes(term))
  const agentHits = agents.filter((a) => term && `${a.name} ${a.handle} ${a.tool}`.toLowerCase().includes(term))
  const peopleHits = teammates.filter((t) => term && `${t.name} ${t.role}`.toLowerCase().includes(term))
  const hiddenSuperseded = term ? rawHits.filter((h) => h.status === 'Superseded').length : 0

  const total = contentHits.length + fileHits.length + folderHits.length + agentHits.length + peopleHits.length

  return (
    <Page className="max-w-[920px]">
      <div className="pt-6 text-center">
        <h1 className="font-serif text-[34px] font-normal tracking-[-0.02em] text-ink">Search everything</h1>
        <p className="mt-1.5 text-[13.5px] text-muted">Find a line inside any file in under 100 ms, without downloading it.</p>
      </div>

      <label className="relative mx-auto mt-6 block">
        <Icon icon={Search01Icon} size={20} className="pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-muted" />
        <input
          autoFocus
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Search for words, file names, agents or people"
          className="h-14 w-full rounded-[16px] bg-white pl-12 pr-4 text-[16px] text-ink shadow-soft ring-1 ring-line-strong placeholder:text-faint focus:outline-none focus:ring-2 focus:ring-brand-400"
        />
      </label>

      <div className="mt-4 flex items-center justify-between">
        <Segmented
          size="sm"
          value={scope}
          onChange={setScope}
          options={[
            { value: 'everything', label: 'Everything' },
            { value: 'content', label: 'Inside files', count: term ? contentHits.length : undefined },
            { value: 'files', label: 'Files & folders', count: term ? fileHits.length + folderHits.length : undefined },
            { value: 'people', label: 'Agents & people', count: term ? agentHits.length + peopleHits.length : undefined },
          ]}
        />
        <label className="flex items-center gap-2 text-[12.5px] text-ink-2">
          Current files only
          <Switch size="sm" label="Current files only" checked={settings.hideSuperseded} onChange={(v) => updateSettings({ hideSuperseded: v })} />
        </label>
      </div>

      {!term && (
        <div className="mt-10 text-center">
          <div className="eyebrow mb-3">Try</div>
          <div className="flex justify-center gap-2">
            {SUGGESTIONS.map((s) => (
              <button key={s} type="button" onClick={() => setQuery(s)} className="rounded-full bg-card px-3.5 py-1.5 text-[13px] text-ink-2 ring-1 ring-line hover:bg-card-hover">
                {s}
              </button>
            ))}
          </div>
          <div className="mx-auto mt-10 flex max-w-[520px] items-start gap-3 rounded-[14px] bg-card p-4 text-left ring-1 ring-inset ring-line">
            <Icon icon={ZapIcon} size={18} className="mt-0.5 text-brand-600" />
            <p className="text-[12.5px] leading-relaxed text-muted">
              Agents use the same search through <span className="font-mono text-ink-2">drive_search</span>. They get only the matching lines, which
              saves tokens compared with reading whole files.
            </p>
          </div>
        </div>
      )}

      {term && total === 0 && <EmptyState icon={Search01Icon} title={`No results for “${query}”`} body="Try a shorter word, or turn off “Current files only”." className="mt-6" />}

      {term && total > 0 && (
        <div className="mt-6 space-y-8">
          {(scope === 'everything' || scope === 'content') && contentHits.length > 0 && (
            <section>
              <div className="eyebrow mb-3">Inside files · {contentHits.length} lines</div>
              <div className="space-y-2">
                {contentHits.map((h) => {
                  const folder = folders.find((f) => h.path.startsWith(f.name))
                  return (
                    <button
                      key={h.id}
                      type="button"
                      onClick={() => folder && navigate(`/files/${folder.id}`)}
                      className="block w-full rounded-[13px] bg-white p-4 text-left ring-1 ring-line transition-shadow hover:shadow-soft hover:ring-line-strong"
                    >
                      <div className="flex items-center gap-2.5">
                        <FileIcon kind={h.kind} size={26} />
                        <span className="text-[13.5px] font-medium text-ink">{h.fileName}</span>
                        <span className="text-[12px] text-muted">{h.path}</span>
                        <div className="flex-1" />
                        <Badge tone={FILE_STATUS_TONE[h.status]}>{h.status}</Badge>
                      </div>
                      <div className="mt-2.5 flex gap-3 rounded-[9px] bg-card px-3 py-2 font-mono text-[12.5px] leading-relaxed text-ink-2">
                        <span className="select-none text-faint">{h.line}</span>
                        <span>
                          <Highlight text={h.snippet} term={term} />
                        </span>
                      </div>
                    </button>
                  )
                })}
              </div>
              {settings.hideSuperseded && hiddenSuperseded > 0 && (
                <p className="mt-2 text-[12px] text-muted">{hiddenSuperseded} result from an outdated file is hidden.</p>
              )}
            </section>
          )}

          {(scope === 'everything' || scope === 'files') && fileHits.length + folderHits.length > 0 && (
            <section>
              <div className="eyebrow mb-3">Files & folders</div>
              <div className="overflow-hidden rounded-[13px] bg-white ring-1 ring-line">
                {folderHits.map((f) => (
                  <button key={f.id} type="button" onClick={() => navigate(`/files/${f.id}`)} className="flex w-full items-center gap-3 border-b border-line px-4 py-2.5 text-left last:border-0 hover:bg-panel">
                    <Icon icon={Folder01Icon} size={18} className="text-[#A8741F]" />
                    <span className="flex-1 text-[13.5px] text-ink">
                      <Highlight text={f.name} term={term} />
                    </span>
                    <span className="text-[12px] text-muted">Folder</span>
                  </button>
                ))}
                {fileHits.map((f) => (
                  <button key={f.id} type="button" onClick={() => navigate(`/files/${f.folderId}`)} className="flex w-full items-center gap-3 border-b border-line px-4 py-2.5 text-left last:border-0 hover:bg-panel">
                    <FileIcon kind={f.kind} size={24} />
                    <span className="flex-1 text-[13.5px] text-ink">
                      <Highlight text={f.name} term={term} />
                    </span>
                    <span className="text-[12px] text-muted">{f.size}</span>
                  </button>
                ))}
              </div>
            </section>
          )}

          {(scope === 'everything' || scope === 'people') && agentHits.length + peopleHits.length > 0 && (
            <section>
              <div className="eyebrow mb-3">Agents & people</div>
              <div className="grid grid-cols-2 gap-2">
                {agentHits.map((a) => (
                  <button key={a.id} type="button" onClick={() => navigate('/agents')} className="flex items-center gap-3 rounded-[12px] bg-white p-3 text-left ring-1 ring-line hover:ring-line-strong">
                    <AgentAvatar size={32} />
                    <span>
                      <span className="block text-[13.5px] font-medium text-ink">{a.name}</span>
                      <span className="block text-[12px] text-muted">{a.handle}</span>
                    </span>
                    <Icon icon={BotIcon} size={14} className="ml-auto text-faint" />
                  </button>
                ))}
                {peopleHits.map((t) => (
                  <div key={t.id} className="flex items-center gap-3 rounded-[12px] bg-white p-3 ring-1 ring-line">
                    <Avatar name={t.name} size={32} online={t.online} />
                    <span>
                      <span className="block text-[13.5px] font-medium text-ink">{t.name}</span>
                      <span className="block text-[12px] text-muted">{t.role}</span>
                    </span>
                    <Icon icon={File01Icon} size={14} className="ml-auto text-faint" />
                  </div>
                ))}
              </div>
            </section>
          )}
        </div>
      )}
    </Page>
  )
}
