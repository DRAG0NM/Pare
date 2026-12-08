// Shared state of the AI investigation, so it survives page and tab switches.
import { backend, onEvent, type AIConsent, type AIEvent, type AIFinished, type Finding, type InvestigationDepth } from './api'

export const inv = $state({
  scope: '',
  note: '',
  running: false,
  status: 'idle' as 'idle' | 'running' | 'completed' | 'cancelled' | 'error',
  finished: false,
  events: [] as AIEvent[],
  findings: [] as Finding[],
  summary: '',
  error: '',
  tokens: 0,
  step: 0,
  run: 0,
  maxSteps: 0,
  totalSteps: 0,
  totalTokens: 0,
  runElapsedMs: 0,
  totalElapsedMs: 0,
  runSeconds: 0,
  totalSeconds: 0,
  pendingConsent: null as AIConsent | null,
  chosen: {} as Record<string, number>,
  // Findings already executed (fully or partly); kept across continued runs.
  handled: {} as Record<string, 'done' | 'partial'>,
  depth: 'standard' as InvestigationDepth,
  continuing: false,
  isLocal: false,
})

// The option a finding starts with. Only low-risk findings get one preselected, and only
// a quarantine, which can be restored; templates and commands cannot be undone, and
// careful or system findings need the user's own judgement, so they start as "skip" (-1).
export function defaultChoice(f: Finding): number {
  if (f.risk !== 'safe' && f.risk !== 'rebuildable') return -1
  return f.actions.findIndex((a) => a.kind === 'quarantine')
}

// The option currently chosen for a finding.
export function choiceOf(f: Finding): number {
  return inv.chosen[f.id] ?? defaultChoice(f)
}

let initialized = false
let runClientStartMs = 0
let timer: ReturnType<typeof setInterval> | undefined

function syncClock() {
  if (!inv.running || !runClientStartMs) return
  const elapsed = Date.now() - runClientStartMs
  inv.runElapsedMs = Math.max(inv.runElapsedMs, elapsed)
  inv.totalElapsedMs = Math.max(inv.totalElapsedMs, inv.totalSeconds * 1000 + elapsed)
}

export async function refreshInvestigationSettings() {
  const settings = await backend.GetAISettings()
  inv.isLocal = settings.isLocal
}

export function initInvestigation() {
  if (initialized) return
  initialized = true
  void refreshInvestigationSettings().catch(() => {})
  onEvent<AIEvent>('ai:event', (e) => {
    inv.events.push(e)
    if (e.kind === 'run_start') { inv.run = e.run ?? inv.run; inv.maxSteps = e.maxSteps ?? inv.maxSteps; inv.totalSteps = e.totalSteps ?? inv.totalSteps; inv.totalTokens = e.totalTokens ?? inv.totalTokens; inv.totalElapsedMs = e.totalElapsedMs ?? inv.totalElapsedMs; inv.step = 0; inv.runElapsedMs = 0; runClientStartMs = Date.now(); return }
    if (e.totalSteps !== undefined) inv.totalSteps = e.totalSteps
    if (e.totalTokens !== undefined) inv.totalTokens = e.totalTokens
    if (e.elapsedMs !== undefined) inv.runElapsedMs = Math.max(inv.runElapsedMs, e.elapsedMs)
    if (e.totalElapsedMs !== undefined) inv.totalElapsedMs = Math.max(inv.totalElapsedMs, e.totalElapsedMs)
    if (e.step > inv.step) inv.step = e.step
    if (e.tokens !== undefined) inv.tokens = e.tokens
    if (e.kind === 'finding' && e.finding) {
      inv.findings.push(e.finding)
      inv.chosen[e.finding.id] = defaultChoice(e.finding)
    } else if (e.kind === 'message' && e.text) {
      inv.summary = e.text
    } else if (e.kind === 'error' && e.text) {
      inv.error = e.text
    }
  })
  onEvent<AIConsent>('ai:consent', (c) => (inv.pendingConsent = c))
  onEvent<AIFinished>('ai:finished', (f) => {
    inv.running = false
    inv.status = f.status || (f.cancelled ? 'cancelled' : f.error ? 'error' : 'completed')
    inv.finished = true
    inv.run = f.run ?? inv.run
    inv.maxSteps = f.maxSteps ?? inv.maxSteps
    inv.totalSteps = f.totalSteps ?? inv.totalSteps
    inv.totalTokens = f.totalTokens ?? inv.totalTokens
    inv.tokens = f.tokens ?? inv.tokens
    inv.runSeconds = f.seconds ?? 0
    inv.totalSeconds = f.totalSeconds ?? 0
    inv.runElapsedMs = inv.runSeconds * 1000
    inv.totalElapsedMs = inv.totalSeconds * 1000
    runClientStartMs = 0
    inv.pendingConsent = null
    if (inv.status === 'cancelled') inv.error = ''
    else if (f.error) inv.error = f.error
    // The final list from the backend is authoritative.
    if (f.findings?.length) {
      inv.findings = f.findings
      for (const x of f.findings) if (!(x.id in inv.chosen)) inv.chosen[x.id] = defaultChoice(x)
    }
    inv.continuing = false
  })
}

export function resetInvestigation() {
  inv.handled = {}
  inv.continuing = false
  inv.events = []
  inv.findings = []
  inv.summary = ''
  inv.error = ''
  inv.tokens = 0
  inv.step = 0
  inv.run = 0; inv.maxSteps = 0; inv.totalSteps = 0; inv.totalTokens = 0; inv.runElapsedMs = 0; inv.totalElapsedMs = 0; inv.runSeconds = 0; inv.totalSeconds = 0; inv.status = 'idle'
  inv.finished = false
  inv.pendingConsent = null
  inv.chosen = {}
}

export async function startInvestigation(continueRun = false) {
  if (continueRun) {
    inv.summary = ''
    inv.error = ''
    inv.step = 0
    inv.runElapsedMs = 0
    inv.runSeconds = 0
    inv.finished = false
    inv.pendingConsent = null
  } else {
    resetInvestigation()
  }
  inv.continuing = continueRun
  inv.running = true
  inv.status = 'running'
  runClientStartMs = Date.now()
  if (!timer) timer = setInterval(syncClock, 200)
  try {
    await backend.StartInvestigation(inv.scope, inv.note, inv.depth, continueRun)
  } catch (e) {
    inv.running = false
    inv.continuing = false
    inv.error = String(e).replace(/^Error:\s*/, '')
    inv.status = 'error'; inv.finished = true
  }
}

export async function stopInvestigation() {
  try {
    await backend.StopInvestigation()
  } catch (e) {
    inv.error = String(e)
  }
}

export async function answerConsent(allow: boolean) {
  const c = inv.pendingConsent
  if (!c) return
  inv.pendingConsent = null
  try {
    await backend.AnswerConsent(c.id, allow)
  } catch (e) {
    inv.error = String(e)
  }
}
