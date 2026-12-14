// Shared helpers for Tool 2 (Device Monitor)

// Heartbeat status codes from the backend
export const BEAT_DOWN = 0
export const BEAT_UP = 1
export const BEAT_PENDING = 2

export const STATUS_META = {
  up: { label: 'Up', dot: 'bg-on-accent', pill: 'bg-on-accent text-on-accent-fg', text: 'text-on-accent-text' },
  down: { label: 'Down', dot: 'bg-red-500', pill: 'bg-red-500 text-white', text: 'text-red-500' },
  pending: { label: 'Pending', dot: 'bg-amber-400', pill: 'bg-amber-400 text-black', text: 'text-amber-500' },
  paused: { label: 'Paused', dot: 'bg-on-subtle', pill: 'bg-on-elevated text-on-muted', text: 'text-on-muted' },
  unknown: { label: 'Waiting', dot: 'bg-on-border', pill: 'bg-on-elevated text-on-muted', text: 'text-on-muted' }
}

export function statusMeta(status) {
  return STATUS_META[status] || STATUS_META.unknown
}

export function beatClass(status) {
  if (status === BEAT_UP) return 'bg-on-accent'
  if (status === BEAT_DOWN) return 'bg-red-500'
  if (status === BEAT_PENDING) return 'bg-amber-400'
  return 'bg-on-border'
}

export function formatUptime(v) {
  if (v === null || v === undefined) return '—'
  if (v >= 99.995) return '100%'
  return `${v.toFixed(2)}%`
}

export function formatLatency(v) {
  if (v === null || v === undefined) return '—'
  return v < 10 ? `${v.toFixed(2)} ms` : `${Math.round(v)} ms`
}

export function formatDateTime(iso) {
  if (!iso) return '—'
  const d = new Date(iso)
  return d.toLocaleString([], { year: 'numeric', month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

export function timeAgo(iso) {
  if (!iso) return 'never'
  const s = Math.max(0, Math.floor((Date.now() - new Date(iso).getTime()) / 1000))
  if (s < 60) return `${s}s ago`
  if (s < 3600) return `${Math.floor(s / 60)}m ago`
  if (s < 86400) return `${Math.floor(s / 3600)}h ago`
  return `${Math.floor(s / 86400)}d ago`
}

export function formatInterval(sec) {
  if (!sec) return '—'
  if (sec < 60) return `${sec}s`
  if (sec % 3600 === 0) return `${sec / 3600}h`
  if (sec % 60 === 0) return `${sec / 60}m`
  return `${sec}s`
}
