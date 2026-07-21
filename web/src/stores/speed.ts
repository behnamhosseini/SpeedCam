import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

export type CameraEvent = {
  id: string
  camera_id: string
  plate: string
  timestamp: string
  location_km: number
  event_type: 'entry' | 'exit'
}

export type Report = {
  id: string
  plate: string
  entry_camera_id: string
  exit_camera_id: string
  entry_timestamp: string
  exit_timestamp: string
  entry_location_km: number
  exit_location_km: number
  avg_speed_km_h: number
  is_overspeed: boolean
  threshold_km_h: number
  computed_at: string
}

type CarState = {
  plate: string

  entry?: {
    eventId: string
    cameraId: string
    timestampMs: number
    chainageKm: number
  }
  exit?: {
    eventId: string
    cameraId: string
    timestampMs: number
    chainageKm: number
    avgSpeedKmH: number
    isOverspeed: boolean
    thresholdKmH: number
  }

  // Used by the map to draw different effects while it’s moving/finished.
  status: 'moving' | 'done'

  // Most recent update timestamp in ms.
  updatedAtMs: number
}

type MetaResponse = {
  streets: any
  cameras: any
}

const DEFAULT_LIMIT = 100
const MAX_EVENTS = 300
const MAX_REPORTS = 200

export const useSpeedStore = defineStore('speed', () => {
  const apiBase = computed(() => (import.meta as any).env?.VITE_API_BASE || 'http://localhost:8080')

  const meta = ref<MetaResponse | null>(null)
  const events = ref<CameraEvent[]>([])
  const reports = ref<Report[]>([])
  const cars = ref<Record<string, CarState>>({})

  const sseStatus = ref<'disconnected' | 'connecting' | 'connected' | 'error'>('disconnected')
  const lastError = ref<string | null>(null)

  let es: EventSource | null = null
  let retryDelayMs = 1000
  let retryTimer: number | null = null

  function parseNumber(v: any, fallback = 0) {
    const n = typeof v === 'number' ? v : Number(v)
    return Number.isFinite(n) ? n : fallback
  }

  function parseBool(v: any) {
    if (typeof v === 'boolean') return v
    const s = String(v ?? '').toLowerCase().trim()
    if (s === 'true' || s === '1' || s === 'yes' || s === 'y') return true
    if (s === 'false' || s === '0' || s === 'no' || s === 'n' || s === '') return false
    return Boolean(v)
  }

  function toMs(ts: any) {
    const t = typeof ts === 'string' ? ts : String(ts)
    const ms = Date.parse(t)
    return Number.isFinite(ms) ? ms : 0
  }

  function upsertCarFromEntry(payload: any) {
    const plate = String(payload.plate)
    const nowMs = Date.now()
    const entryMs = toMs(payload.timestamp)
    const chainageKm = parseNumber(payload.location_km)

    const current = cars.value[plate] || {
      plate,
      status: 'moving' as const,
      updatedAtMs: nowMs,
    }

    cars.value = {
      ...cars.value,
      [plate]: {
        ...current,
        plate,
        status: 'moving',
        updatedAtMs: nowMs,
        entry: {
          eventId: String(payload.id),
          cameraId: String(payload.camera_id),
          timestampMs: entryMs,
          chainageKm,
        },
        // On new entry, clear any stale exit.
        exit: current.exit ? undefined : undefined,
      },
    }
  }

  function finalizeCarFromExit(payload: any) {
    const plate = String(payload.plate)
    const nowMs = Date.now()

    const current = cars.value[plate] || {
      plate,
      status: 'moving' as const,
      updatedAtMs: nowMs,
    }

    const exitMs = toMs(payload.timestamp)
    const chainageKm = parseNumber(payload.location_km)

    const entryMs = payload.entry_timestamp ? toMs(payload.entry_timestamp) : undefined
    const entryChainageKm = payload.entry_location_km !== undefined ? parseNumber(payload.entry_location_km) : undefined
    const entryCameraId = payload.entry_camera_id ? String(payload.entry_camera_id) : undefined

    cars.value = {
      ...cars.value,
      [plate]: {
        ...current,
        plate,
        status: 'done',
        updatedAtMs: nowMs,
        entry:
          current.entry ||
          (entryMs !== undefined && entryChainageKm !== undefined
            ? {
                eventId: String(payload.entry_timestamp),
                cameraId: entryCameraId || String(payload.camera_id),
                timestampMs: entryMs,
                chainageKm: entryChainageKm,
              }
            : undefined),
        exit: {
          eventId: String(payload.id),
          cameraId: String(payload.camera_id),
          timestampMs: exitMs,
          chainageKm,
          avgSpeedKmH: parseNumber(payload.avg_speed_km_h),
          isOverspeed: parseBool(payload.is_overspeed),
          thresholdKmH: parseNumber(payload.threshold_km_h),
        },
      },
    }
  }

  function prependEvent(evt: CameraEvent) {
    events.value = [evt, ...events.value].slice(0, MAX_EVENTS)
  }

  function prependReport(r: Report) {
    reports.value = [r, ...reports.value].slice(0, MAX_REPORTS)
  }

  async function init() {
    await Promise.all([fetchMeta(), fetchRecentEvents(DEFAULT_LIMIT), fetchRecentReports(50)])
  }

  async function fetchMeta() {
    const res = await fetch(`${apiBase.value}/meta`)
    if (!res.ok) throw new Error(`GET /meta failed: ${res.status}`)
    const json = await res.json()
    meta.value = { streets: json.streets, cameras: json.cameras }
  }

  async function fetchRecentEvents(limit: number) {
    const res = await fetch(`${apiBase.value}/events/recent?limit=${limit}`)
    if (!res.ok) return
    const json = await res.json()
    events.value = (json.events || []).map((e: any) => ({
      id: String(e.id),
      camera_id: String(e.camera_id),
      plate: String(e.plate),
      timestamp: String(e.timestamp),
      location_km: parseNumber(e.location_km),
      event_type: e.event_type,
    }))
  }

  async function fetchRecentReports(limit: number) {
    const res = await fetch(`${apiBase.value}/reports/recent?limit=${limit}`)
    if (!res.ok) return
    const json = await res.json()
    reports.value = (json.reports || []).map((r: any) => ({
      id: String(r.id),
      plate: String(r.plate),
      entry_camera_id: String(r.entry_camera_id),
      exit_camera_id: String(r.exit_camera_id),
      entry_timestamp: String(r.entry_timestamp),
      exit_timestamp: String(r.exit_timestamp),
      entry_location_km: parseNumber(r.entry_location_km),
      exit_location_km: parseNumber(r.exit_location_km),
      avg_speed_km_h: parseNumber(r.avg_speed_km_h),
      is_overspeed: Boolean(r.is_overspeed),
      threshold_km_h: parseNumber(r.threshold_km_h),
      computed_at: String(r.computed_at),
    }))
  }

  function connectSSE() {
    if (es) return

    sseStatus.value = 'connecting'
    lastError.value = null

    es = new EventSource(`${apiBase.value}/events/stream`)

    es.onopen = () => {
      sseStatus.value = 'connected'
      retryDelayMs = 1000
    }

    es.onmessage = (ev) => {
      if (!ev.data) return
      const payload = JSON.parse(ev.data)

      const eventType = payload.event_type

      const camEvent: CameraEvent = {
        id: String(payload.id),
        camera_id: String(payload.camera_id),
        plate: String(payload.plate),
        timestamp: String(payload.timestamp),
        location_km: parseNumber(payload.location_km),
        event_type: eventType,
      }

      if (eventType === 'entry') {
        upsertCarFromEntry(payload)
        prependEvent(camEvent)
      } else if (eventType === 'exit') {
        // Update car state first.
        finalizeCarFromExit(payload)
        prependEvent(camEvent)

        // Build a report from the exit payload (consumer saved the same report already).
        const report: Report = {
          id: String(payload.report_id || payload.id),
          plate: String(payload.plate),
          entry_camera_id: String(payload.entry_camera_id || camEvent.camera_id),
          exit_camera_id: String(payload.camera_id),
          entry_timestamp: String(payload.entry_timestamp || payload.timestamp),
          exit_timestamp: String(payload.timestamp),
          entry_location_km: parseNumber(payload.entry_location_km),
          exit_location_km: parseNumber(payload.location_km),
          avg_speed_km_h: parseNumber(payload.avg_speed_km_h),
          is_overspeed: parseBool(payload.is_overspeed),
          threshold_km_h: parseNumber(payload.threshold_km_h),
          computed_at: new Date().toISOString(),
        }

        prependReport(report)
      }
    }

    es.onerror = () => {
      sseStatus.value = 'error'
      lastError.value = 'SSE disconnected. Reconnecting...'

      try {
        es?.close()
      } catch {}
      es = null

      if (retryTimer) window.clearTimeout(retryTimer)
      retryTimer = window.setTimeout(() => {
        connectSSE()
      }, retryDelayMs)
      retryDelayMs = Math.min(10000, retryDelayMs * 1.6)
    }
  }

  return {
    apiBase,
    meta,
    events,
    reports,
    cars,
    sseStatus,
    lastError,
    init,
    connectSSE,
    fetchRecentEvents,
    fetchRecentReports,
  }
})

