// The sampling API of the sdt-lab server (internal/sampling/http.go).

export type Mode = 'basic' | 'extended'
export type Kind = 'servo' | 'spindle' | 'pmcbit' | 'pmcbyte' | 'pmcword' | 'cnc'
export type TypedKind = 'servo' | 'spindle' | 'cnc'

export interface Unit {
  raw: string
  means: string
  when?: string
}

export interface DataType {
  type: number
  code: string
  name: string // the reference's English name
  nameKo: string
  units: Unit[] // what the raw value means with shift 0
  unit: string // units in one line
  shift: number // right shift the reference suggests
  note?: string
}

export interface Types {
  servo: DataType[]
  spindle: DataType[]
  cnc: DataType[]
  pmcKinds: string
}

export interface ChannelConfig {
  kind: Kind
  axis: number // servo axis 1..32 / spindle 1..8 (logical across paths); cnc: path
  type: number
  shift: number
  signals?: string[] // pmc*: addresses like Y0.4 (bit) or R100 (byte/word)
  unit?: number // pmc*: PMC path
  label: string
}

export interface Trigger {
  seq: number // block number, 0 = none
  signal: string // PMC bit like Y0.4, '' = none
  unit: number
  up: boolean
  down: boolean
}

export interface Config {
  mode: Mode
  servoPeriodUs: number // 1000 or 250
  points: number // 0 = until stopped (basic only)
  path: number
  startSeq: number // basic: start when this block runs
  trigger: Trigger // extended
  channels: ChannelConfig[]
}

export interface Library {
  available: boolean // false: no FOCAS2 library, no sampling (error says why, path is where it looked)
  path: string
  version?: string
  extended?: boolean // has cnc_sdt*2
  error?: string
  windows: boolean // the server runs on Windows
  uploadable?: boolean // none loaded: the page may upload these files (needs)
  needs?: string[]
}

/** What an uploaded library file did. */
export interface LibraryUpload {
  file: string
  version: string
  missing?: string[] // still to upload before it loads
  error?: string // complete, but it did not load
  library: Library
}

export interface MachineInfo {
  machine: string // hub machine_id, or L1, L2... for machines added in sdt-lab
  name: string
  source: 'hub' | 'local'
  axes: string[] // empty when not known
  spindles: string[]
  paths: number // 0 when not known
  error?: string // cannot sample
  note?: string // can sample, something is missing
}

export interface HubState {
  ok: boolean
  off?: boolean // no hub address: sdt-lab runs without deemesh
  error?: string
  syncedAt?: string // when the hub's machine list was last received
}

export type State = 'idle' | 'starting' | 'waiting' | 'running' | 'stopping' | 'stopped' | 'completed' | 'failed'

export interface Event {
  timeUs: number
  bits: number
  at: string
}

export interface Call {
  at: string
  fn: string
  ms: number
  result: string
  cleanup?: boolean // tidying before setup: a refusal is expected
}

export interface ReadStats {
  calls: number
  lastPoints: number[]
  maxPoints: number
  avgMs: number
  maxMs: number
  rate: number
  expected: number
  behind: boolean
}

export interface Status {
  machine: string
  name?: string
  state: State
  error?: string
  session?: number
  startedAt?: string
  firstDataAt?: string
  endedAt?: string
  config?: Config
  samples?: number[]
  reads?: ReadStats
  events?: Event[]
  calls?: Call[]
}

export interface SessionInfo {
  id: number
  machine: string
  machineName: string
  startedAt: string
  endedAt?: string
  status: 'running' | 'stopped' | 'completed' | 'failed' | 'interrupted'
  error?: string
  config: Config
  samples: number[]
  events: number
  file: string // the session's SQLite file name
  size: number // its size in bytes
}

/** The data folder's disk: free space, the session files, the minimum before sampling stops. */
export interface Storage {
  dir: string
  free: number
  total: number
  used: number
  sessions: number
  minFree: number
}

export interface LiveChannel {
  label: string
  kind: Kind
  signals?: string[]
  periodUs: number
  bucketUs: number
  endUs: number
  min: number[] // pmcbit: AND of the words in the bucket
  max: number[] // pmcbit: OR
}

export interface Live {
  channels: LiveChannel[]
  events: Event[]
}

export interface View {
  fromUs: number
  toUs: number
  totalUs: number
  channels: LiveChannel[]
  events: Event[]
}

export interface OneShotResult {
  at: string
  values: number[]
  calls: Call[]
}

// cnc_sdtstartsmpl2 / cnc_sdtreadsmpl2 trigger bits
export const TRG = { seq: 1, up: 2, down: 4, ended: 0x8000 }

export const isPmc = (k: Kind) => k === 'pmcbit' || k === 'pmcbyte' || k === 'pmcword'

/**
 * How long from its first sample an extended sampling's PMC channels may
 * carry the previous sampling's values: 8 ms when it has no PMC bookmark,
 * else 0. Measured on three FANUC CNCs, a 31i-B5 among them (2026-12):
 * without a PMC
 * trigger the first 8 ms (8 points at 1 ms, 32 at 0.25 ms) of a PMC
 * channel repeat what the same io slot held last time; with any PMC
 * trigger, even one that never fires, they are right from the start.
 * sdt-lab keeps the data as received and marks the stretch.
 */
export function pmcStaleUs(c: Config): number {
  return c.mode === 'extended' && !c.trigger?.signal && c.channels.some((ch) => isPmc(ch.kind)) ? 8000 : 0
}

async function get<T>(url: string): Promise<T> {
  const r = await fetch(url)
  if (!r.ok) throw new Error((await r.text()).trim() || `HTTP ${r.status}`)
  return (await r.json()) as T
}

/** POST with a JSON body: the server refuses anything else (no cross-site form posts). */
async function post<T>(url: string, body: unknown = {}, method = 'POST'): Promise<T> {
  const r = await fetch(url, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
  if (!r.ok) throw new Error((await r.text()).trim() || `HTTP ${r.status}`)
  return (await r.json()) as T
}

const m = (id: string) => `/api/sampling/${encodeURIComponent(id)}`

/** Which recorded sessions: times are RFC 3339 (a session counts by when it started). */
export interface SessionQuery {
  machine?: string // '' or none: every machine
  since?: string
  until?: string
  status?: string[]
  before?: number // numbers below this: the next part
  limit?: number
}

/** How many sessions started on a day (where the page is), and their size. */
export interface DaySummary {
  day: string // YYYY-MM-DD
  count: number
  size: number
}

/** What a delete of many took. */
export interface Deleted {
  count: number
  size: number
  failed?: Record<string, string>
}

function sessionQuery(q: SessionQuery & { tz?: number }): string {
  const p = new URLSearchParams()
  if (q.machine) p.set('machine', q.machine)
  if (q.since) p.set('since', q.since)
  if (q.until) p.set('until', q.until)
  if (q.status?.length) p.set('status', q.status.join(','))
  if (q.before) p.set('before', String(q.before))
  if (q.limit) p.set('limit', String(q.limit))
  if (q.tz !== undefined) p.set('tz', String(q.tz))
  return p.toString()
}

export const api = {
  types: () => get<Types>('/api/sampling/types'),
  machines: () => get<{ library?: Library; hub: HubState; machines: MachineInfo[] }>('/api/sampling/machines'),
  addMachine: (name: string, host: string, port: number) =>
    post<{ machine: string }>('/api/sampling/machines', { name, host, port }),
  /** What the page stored under key in sdt-lab.db, null when nothing yet. */
  ui: <T>(key: string) => get<T | null>(`/api/ui/${encodeURIComponent(key)}`),
  /** Stores value under key; keepalive lets it finish while the page is being left. */
  setUI: async (key: string, value: unknown) => {
    await fetch(`/api/ui/${encodeURIComponent(key)}`, {
      method: 'PUT',
      keepalive: true,
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(value),
    })
  },
  /** Renames a machine added here; a host or port (empty, 0: as it is) moves it there. */
  updateMachine: (id: string, name: string, host: string, port: number) =>
    post<{ ok: boolean }>(`/api/sampling/machines/${encodeURIComponent(id)}`, { name, host, port }, 'PATCH'),
  deleteMachine: (id: string) => post<{ ok: boolean }>(`/api/sampling/machines/${encodeURIComponent(id)}`, {}, 'DELETE'),
  readNames: (id: string) => post<{ ok: boolean }>(`/api/sampling/machines/${encodeURIComponent(id)}/names`),
  status: () => get<Status[]>('/api/sampling/status'),
  start: (id: string, cfg: Config) => post<Status>(`${m(id)}/start`, cfg),
  stop: (id: string) => post<Status>(`${m(id)}/stop`),
  oneshot: (id: string, servoPeriodUs: number, channels: ChannelConfig[]) =>
    post<OneShotResult>(`${m(id)}/oneshot`, { servoPeriodUs, channels }),
  live: (id: string) => get<Live>(`${m(id)}/live?window=3s&buckets=600`),
  /** Uploads one FOCAS2 library file (only the FANUC files sdt-lab knows are taken). */
  uploadLibrary: async (file: File): Promise<LibraryUpload> => {
    const r = await fetch('/api/sampling/library', {
      method: 'POST',
      headers: { 'Content-Type': 'application/octet-stream' },
      body: file,
    })
    if (!r.ok) throw new Error((await r.text()).trim() || `HTTP ${r.status}`)
    return (await r.json()) as LibraryUpload
  },
  sessions: (id: string) => get<SessionInfo[]>(`/api/sampling/sessions?machine=${encodeURIComponent(id)}&limit=50`),
  sessionList: (q: SessionQuery) => get<SessionInfo[]>(`/api/sampling/sessions?${sessionQuery(q)}`),
  /** Per day, newest first, in this browser's time zone. */
  sessionDays: (q: SessionQuery) =>
    get<{ days: DaySummary[]; count: number; size: number }>(
      `/api/sampling/sessions/days?${sessionQuery({ ...q, tz: -new Date().getTimezoneOffset() })}`,
    ),
  session: (id: number) => get<SessionInfo>(`/api/sampling/sessions/${id}/info`),
  /** Deletes finished sessions: these, or (no ids) those the filters select; dryRun only counts them. */
  deleteSessions: (body: { ids?: number[]; machine?: string; until?: string; dryRun?: boolean }) =>
    post<Deleted>('/api/sampling/sessions/delete', body),
  zipUrl: (ids: number[]) => `/api/sampling/sessions/zip?ids=${ids.join(',')}`,
  view: (id: number, fromUs = 0, toUs = 0) =>
    get<View>(`/api/sampling/sessions/${id}/view?from=${Math.round(fromUs)}&to=${Math.round(toUs)}&buckets=600`),
  csvUrl: (id: number) => `/api/sampling/sessions/${id}/csv`,
  dbUrl: (id: number) => `/api/sampling/sessions/${id}/db`,
  deleteSession: (id: number) => post<{ ok: boolean }>(`/api/sampling/sessions/${id}`, {}, 'DELETE'),
  storage: () => get<Storage>('/api/sampling/storage'),
}
