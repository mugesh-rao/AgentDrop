import {
  CheckmarkCircle02Icon,
  CloudIcon,
  Database01Icon,
  LockIcon,
  SparklesIcon,
} from '@hugeicons/core-free-icons'
import { useEffect, useState } from 'react'
import { getClients } from '../../services/dataSource'
import { useWorkspaceStore } from '../../store/useWorkspaceStore'
import { Badge, Button, Icon, Input, Modal, Select } from '../ui'

interface TestStatus {
  ok: boolean
  message: string
  hint?: string
  latencyMs?: number
}

export function OnboardingWizard({
  open,
  onClose,
}: {
  open: boolean
  onClose: () => void
}) {
  const showToast = useWorkspaceStore((s) => s.showToast)
  const [step, setStep] = useState<0 | 1 | 2>(0)
  const [saving, setSaving] = useState(false)
  const [testing, setTesting] = useState<string | null>(null)
  const [tests, setTests] = useState<Record<string, TestStatus>>({})

  const [mode, setMode] = useState<'local' | 'remote'>('local')
  const [authProvider, setAuthProvider] = useState<'local' | 'clerk' | 'oidc'>('local')
  const [clerkPubKey, setClerkPubKey] = useState('')
  const [clerkJwksUrl, setClerkJwksUrl] = useState('')
  const [clerkSecretKey, setClerkSecretKey] = useState('')
  const [hasClerkSecret, setHasClerkSecret] = useState(false)

  const [oidcIssuer, setOidcIssuer] = useState('')
  const [oidcClientId, setOidcClientId] = useState('')
  const [oidcClientSecret, setOidcClientSecret] = useState('')
  const [hasOidcSecret, setHasOidcSecret] = useState(false)

  const [relayUrl, setRelayUrl] = useState('https://relay.agentdrop.co')
  const [databaseUrl, setDatabaseUrl] = useState('')
  const [hasDatabaseUrl, setHasDatabaseUrl] = useState(false)

  const [storageProvider, setStorageProvider] = useState<'local' | 'r2' | 's3' | 'managed'>('local')
  const [s3Endpoint, setS3Endpoint] = useState('')
  const [s3Region, setS3Region] = useState('auto')
  const [s3Bucket, setS3Bucket] = useState('')
  const [s3AccessKeyId, setS3AccessKeyId] = useState('')
  const [s3SecretAccessKey, setS3SecretAccessKey] = useState('')
  const [hasS3Creds, setHasS3Creds] = useState(false)

  const [aiProvider, setAiProvider] = useState<'ollama' | 'openai' | 'voyage'>('ollama')
  const [ollamaUrl, setOllamaUrl] = useState('http://127.0.0.1:11434')
  const [embeddingModel, setEmbeddingModel] = useState('nomic-embed-text')
  const [aiApiKey, setAiApiKey] = useState('')
  const [hasAiKey, setHasAiKey] = useState(false)

  const [secretBackend, setSecretBackend] = useState('OS Keychain')

  useEffect(() => {
    if (!open) return
    const clients = getClients()
    if (!clients) return
    void clients.settings
      .getInfrastructureConfig({ workspaceId: '' })
      .then((cfg) => {
        setMode(cfg.mode === 'remote' ? 'remote' : 'local')
        setAuthProvider((cfg.authProvider as 'local' | 'clerk' | 'oidc') || 'local')
        setClerkPubKey(cfg.clerkPublishableKey)
        setClerkJwksUrl(cfg.clerkJwksUrl)
        setHasClerkSecret(cfg.hasClerkSecretKey)
        setOidcIssuer(cfg.oidcIssuer)
        setOidcClientId(cfg.oidcClientId)
        setHasOidcSecret(cfg.hasOidcClientSecret)
        setRelayUrl(cfg.relayUrl || 'https://relay.agentdrop.co')
        setHasDatabaseUrl(cfg.hasDatabaseUrl)
        setStorageProvider((cfg.storageProvider as 'local' | 'r2' | 's3' | 'managed') || 'local')
        setS3Endpoint(cfg.s3Endpoint)
        setS3Region(cfg.s3Region || 'auto')
        setS3Bucket(cfg.s3Bucket)
        setHasS3Creds(cfg.hasS3Credentials)
        setAiProvider((cfg.aiProvider as 'ollama' | 'openai' | 'voyage') || 'ollama')
        setOllamaUrl(cfg.ollamaUrl || 'http://127.0.0.1:11434')
        setEmbeddingModel(cfg.embeddingModel || 'nomic-embed-text')
        setHasAiKey(cfg.hasAiApiKey)
        if (cfg.secretStorageBackend) setSecretBackend(cfg.secretStorageBackend)
      })
      .catch(() => {})
  }, [open])

  async function runTest(service: string) {
    const clients = getClients()
    if (!clients) {
      setTests((prev) => ({ ...prev, [service]: { ok: false, message: 'Daemon is not running' } }))
      return
    }
    setTesting(service)
    try {
      const res = await clients.settings.testServiceConnection({
        workspaceId: '',
        service,
        relayUrl,
        authProvider,
        clerkJwksUrl,
        oidcIssuer,
        databaseUrl,
        storageProvider,
        s3Endpoint,
        s3Region,
        s3Bucket,
        s3AccessKeyId,
        s3SecretAccessKey,
        aiProvider,
        ollamaUrl,
        aiApiKey,
      })
      setTests((prev) => ({
        ...prev,
        [service]: {
          ok: res.ok,
          message: res.message,
          hint: res.hint || undefined,
          latencyMs: Number(res.latencyMs),
        },
      }))
    } catch (err) {
      setTests((prev) => ({
        ...prev,
        [service]: { ok: false, message: err instanceof Error ? err.message : 'Test failed' },
      }))
    } finally {
      setTesting(null)
    }
  }

  async function saveAndFinish(completed: boolean) {
    const clients = getClients()
    if (!clients) {
      onClose()
      return
    }
    setSaving(true)
    try {
      await clients.settings.saveInfrastructureConfig({
        workspaceId: '',
        onboardingCompleted: completed,
        mode,
        authProvider,
        clerkPublishableKey: clerkPubKey,
        clerkJwksUrl,
        clerkSecretKey: clerkSecretKey || undefined,
        oidcIssuer,
        oidcClientId,
        oidcClientSecret: oidcClientSecret || undefined,
        relayUrl,
        databaseUrl: databaseUrl || undefined,
        storageProvider,
        s3Endpoint,
        s3Region,
        s3Bucket,
        s3AccessKeyId: s3AccessKeyId || undefined,
        s3SecretAccessKey: s3SecretAccessKey || undefined,
        aiProvider,
        ollamaUrl,
        embeddingModel,
        aiApiKey: aiApiKey || undefined,
      })
      showToast('Configuration saved securely to ' + secretBackend)
      onClose()
    } catch (err) {
      showToast(err instanceof Error ? err.message : 'Failed to save configuration')
    } finally {
      setSaving(false)
    }
  }

  function renderTestBadge(key: string) {
    const t = tests[key]
    if (!t) return null
    return (
      <div className="mt-2 flex items-center gap-2 text-[12px]">
        <Badge tone={t.ok ? 'ok' : 'warn'}>{t.ok ? 'Connected' : 'Check failed'}</Badge>
        <span className="text-ink">{t.message}</span>
        {t.latencyMs ? <span className="text-muted">({t.latencyMs} ms)</span> : null}
        {t.hint ? <span className="text-muted">· {t.hint}</span> : null}
      </div>
    )
  }

  return (
    <Modal open={open} onClose={onClose} title="Set up AgentDrop" width={660}>
      <div className="space-y-5">
        <div className="flex items-center justify-between rounded-[12px] bg-card px-4 py-3">
          <div className="flex items-center gap-2.5 text-[13px] text-ink">
            <Icon icon={LockIcon} size={16} className="text-brand-700" />
            <span>Secrets are encrypted in {secretBackend} — never written to .env files.</span>
          </div>
          <Badge tone="neutral">Step {step + 1} of 3</Badge>
        </div>

        {step === 0 && (
          <div className="space-y-4">
            <div className="text-[13.5px] text-muted">
              Choose how you want to run AgentDrop. You can change any of these later in Settings.
            </div>
            <div className="grid grid-cols-2 gap-3">
              <button
                type="button"
                onClick={() => {
                  setMode('local')
                  setAuthProvider('local')
                  setStorageProvider('local')
                }}
                className={`rounded-[12px] p-4 text-left ring-1 transition ${
                  mode === 'local' ? 'bg-brand-50 ring-brand-500' : 'bg-card ring-line hover:ring-line-strong'
                }`}
              >
                <div className="flex items-center gap-2 text-[14px] font-semibold text-ink">
                  <Icon icon={Database01Icon} size={16} />
                  Local-first (Recommended)
                </div>
                <p className="mt-1.5 text-[12.5px] text-muted">
                  Works immediately offline with local SQLite WAL, encrypted chunk store, P2P sync, and local Ollama search.
                </p>
              </button>
              <button
                type="button"
                onClick={() => setMode('remote')}
                className={`rounded-[12px] p-4 text-left ring-1 transition ${
                  mode === 'remote' ? 'bg-brand-50 ring-brand-500' : 'bg-card ring-line hover:ring-line-strong'
                }`}
              >
                <div className="flex items-center gap-2 text-[14px] font-semibold text-ink">
                  <Icon icon={CloudIcon} size={16} />
                  Team &amp; Remote Infrastructure
                </div>
                <p className="mt-1.5 text-[12.5px] text-muted">
                  Connect Clerk or OIDC sign-in, your Relay server, PostgreSQL, and Cloudflare R2 / AWS S3 storage.
                </p>
              </button>
            </div>
          </div>
        )}

        {step === 1 && (
          <div className="space-y-4">
            <div className="grid grid-cols-2 gap-3">
              <div>
                <div className="mb-1 text-[12.5px] font-medium text-ink">Authentication Provider</div>
                <Select
                  value={authProvider}
                  onChange={(e) => setAuthProvider(e.target.value as 'local' | 'clerk' | 'oidc')}
                >
                  <option value="local">Local Device Keypair</option>
                  <option value="clerk">Clerk</option>
                  <option value="oidc">OIDC (Okta, Google, Keycloak)</option>
                </Select>
              </div>
              <div>
                <div className="mb-1 text-[12.5px] font-medium text-ink">Relay Server URL</div>
                <div className="flex gap-2">
                  <Input value={relayUrl} onChange={(e) => setRelayUrl(e.target.value)} placeholder="https://relay.agentdrop.co" />
                  <Button variant="secondary" size="sm" onClick={() => void runTest('relay')} disabled={testing === 'relay'}>
                    {testing === 'relay' ? 'Testing…' : 'Test'}
                  </Button>
                </div>
              </div>
            </div>
            {renderTestBadge('relay')}

            {authProvider === 'clerk' && (
              <div className="space-y-3 rounded-[12px] bg-card p-4">
                <div className="flex items-center justify-between">
                  <span className="text-[13px] font-semibold text-ink">Clerk Configuration</span>
                  <Button variant="secondary" size="sm" onClick={() => void runTest('clerk')} disabled={testing === 'clerk'}>
                    {testing === 'clerk' ? 'Testing…' : 'Test Clerk'}
                  </Button>
                </div>
                <Input value={clerkPubKey} onChange={(e) => setClerkPubKey(e.target.value)} placeholder="Publishable key (pk_test_...)" />
                <Input value={clerkJwksUrl} onChange={(e) => setClerkJwksUrl(e.target.value)} placeholder="JWKS URL (https://.../.well-known/jwks.json)" />
                <Input
                  type="password"
                  value={clerkSecretKey}
                  onChange={(e) => setClerkSecretKey(e.target.value)}
                  placeholder={hasClerkSecret ? 'Saved in OS Keychain (enter to replace)' : 'Clerk Secret Key (sk_test_...)'}
                />
                {renderTestBadge('clerk')}
              </div>
            )}

            {authProvider === 'oidc' && (
              <div className="space-y-3 rounded-[12px] bg-card p-4">
                <div className="flex items-center justify-between">
                  <span className="text-[13px] font-semibold text-ink">OIDC Configuration</span>
                  <Button variant="secondary" size="sm" onClick={() => void runTest('oidc')} disabled={testing === 'oidc'}>
                    {testing === 'oidc' ? 'Testing…' : 'Test OIDC'}
                  </Button>
                </div>
                <Input value={oidcIssuer} onChange={(e) => setOidcIssuer(e.target.value)} placeholder="Issuer URL (https://accounts.google.com)" />
                <Input value={oidcClientId} onChange={(e) => setOidcClientId(e.target.value)} placeholder="Client ID" />
                <Input
                  type="password"
                  value={oidcClientSecret}
                  onChange={(e) => setOidcClientSecret(e.target.value)}
                  placeholder={hasOidcSecret ? 'Saved in OS Keychain (enter to replace)' : 'Client Secret'}
                />
                {renderTestBadge('oidc')}
              </div>
            )}

            <div className="rounded-[12px] bg-card p-4">
              <div className="mb-2 flex items-center justify-between">
                <span className="text-[13px] font-semibold text-ink">Remote PostgreSQL (Optional)</span>
                <Button variant="secondary" size="sm" onClick={() => void runTest('database')} disabled={testing === 'database'}>
                  {testing === 'database' ? 'Testing…' : 'Test DB'}
                </Button>
              </div>
              <Input
                type="password"
                value={databaseUrl}
                onChange={(e) => setDatabaseUrl(e.target.value)}
                placeholder={hasDatabaseUrl ? 'Saved in OS Keychain (enter to replace)' : 'postgres://user:pass@host:5432/agentdrop (leave blank for local SQLite)'}
              />
              {renderTestBadge('database')}
            </div>
          </div>
        )}

        {step === 2 && (
          <div className="space-y-4">
            <div className="rounded-[12px] bg-card p-4 space-y-3">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2 text-[13px] font-semibold text-ink">
                  <Icon icon={CloudIcon} size={16} />
                  Storage Provider
                </div>
                <Button variant="secondary" size="sm" onClick={() => void runTest('storage')} disabled={testing === 'storage'}>
                  {testing === 'storage' ? 'Testing…' : 'Test Storage'}
                </Button>
              </div>
              <Select
                value={storageProvider}
                onChange={(e) => setStorageProvider(e.target.value as 'local' | 'r2' | 's3' | 'managed')}
              >
                <option value="local">Local + P2P (Zero config)</option>
                <option value="r2">Cloudflare R2</option>
                <option value="s3">AWS S3 / S3-Compatible</option>
                <option value="managed">Managed Relay Cache</option>
              </Select>
              {(storageProvider === 'r2' || storageProvider === 's3') && (
                <div className="grid grid-cols-2 gap-2.5 pt-1">
                  <Input value={s3Endpoint} onChange={(e) => setS3Endpoint(e.target.value)} placeholder="Endpoint URL (https://<id>.r2.cloudflarestorage.com)" />
                  <Input value={s3Bucket} onChange={(e) => setS3Bucket(e.target.value)} placeholder="Bucket name" />
                  <Input value={s3Region} onChange={(e) => setS3Region(e.target.value)} placeholder="Region (auto / us-east-1)" />
                  <Input
                    type="password"
                    value={s3AccessKeyId}
                    onChange={(e) => setS3AccessKeyId(e.target.value)}
                    placeholder={hasS3Creds ? 'Access Key saved (enter to replace)' : 'Access Key ID'}
                  />
                  <div className="col-span-2">
                    <Input
                      type="password"
                      value={s3SecretAccessKey}
                      onChange={(e) => setS3SecretAccessKey(e.target.value)}
                      placeholder={hasS3Creds ? 'Secret Key saved (enter to replace)' : 'Secret Access Key'}
                    />
                  </div>
                </div>
              )}
              {renderTestBadge('storage')}
            </div>

            <div className="rounded-[12px] bg-card p-4 space-y-3">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2 text-[13px] font-semibold text-ink">
                  <Icon icon={SparklesIcon} size={16} />
                  Semantic Search &amp; AI Keys
                </div>
                <Button variant="secondary" size="sm" onClick={() => void runTest('ai')} disabled={testing === 'ai'}>
                  {testing === 'ai' ? 'Testing…' : 'Test AI'}
                </Button>
              </div>
              <div className="grid grid-cols-2 gap-2.5">
                <Select
                  value={aiProvider}
                  onChange={(e) => setAiProvider(e.target.value as 'ollama' | 'openai' | 'voyage')}
                >
                  <option value="ollama">Local Ollama (Private)</option>
                  <option value="openai">OpenAI Embeddings</option>
                  <option value="voyage">Voyage AI</option>
                </Select>
                <Input value={embeddingModel} onChange={(e) => setEmbeddingModel(e.target.value)} placeholder="nomic-embed-text" />
              </div>
              {aiProvider === 'ollama' ? (
                <Input value={ollamaUrl} onChange={(e) => setOllamaUrl(e.target.value)} placeholder="http://127.0.0.1:11434" />
              ) : (
                <Input
                  type="password"
                  value={aiApiKey}
                  onChange={(e) => setAiApiKey(e.target.value)}
                  placeholder={hasAiKey ? 'API key saved in OS Keychain (enter to replace)' : 'Paste API Key'}
                />
              )}
              {renderTestBadge('ai')}
            </div>
          </div>
        )}

        <div className="flex items-center justify-between border-t border-line pt-4">
          <div>
            {step > 0 ? (
              <Button variant="ghost" onClick={() => setStep((s) => (s === 2 ? 1 : 0))}>
                Back
              </Button>
            ) : (
              <Button variant="ghost" onClick={() => void saveAndFinish(true)} disabled={saving}>
                Use local defaults
              </Button>
            )}
          </div>
          <div className="flex items-center gap-2">
            {step < 2 ? (
              <Button variant="primary" onClick={() => setStep((s) => (s === 0 ? 1 : 2))}>
                Continue
              </Button>
            ) : (
              <Button
                variant="primary"
                icon={CheckmarkCircle02Icon}
                onClick={() => void saveAndFinish(true)}
                disabled={saving}
              >
                {saving ? 'Saving…' : 'Save & Start AgentDrop'}
              </Button>
            )}
          </div>
        </div>
      </div>
    </Modal>
  )
}
