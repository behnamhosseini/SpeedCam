<script setup lang="ts">
import { computed } from 'vue'
import { storeToRefs } from 'pinia'
import { useSpeedStore } from '../stores/speed'

const speedStore = useSpeedStore()
const { events, reports, sseStatus, lastError } = storeToRefs(speedStore)

const overspeedCount = computed(() => reports.value.filter((r) => r.is_overspeed).length)

function formatTs(ts: string) {
  const ms = Date.parse(ts)
  if (!Number.isFinite(ms)) return ts
  const d = new Date(ms)
  return d.toLocaleTimeString()
}
</script>

<template>
  <div>
    <div style="display: flex; justify-content: space-between; align-items: baseline;">
      <h2 style="margin: 0; font-size: 16px;">SpeedCam Dashboard</h2>
      <div style="font-size: 12px; opacity: 0.9;">
        SSE: <b>{{ sseStatus }}</b>
      </div>
    </div>

    <div v-if="lastError" style="margin-top: 8px; padding: 8px; border-radius: 8px; background: rgba(255,70,70,0.12);">
      {{ lastError }}
    </div>

    <div style="margin-top: 12px; display: flex; gap: 12px;">
      <div style="flex: 1; padding: 10px; border-radius: 10px; background: rgba(90,220,140,0.10);">
        <div style="font-size: 12px; opacity: 0.85;">Cars / Reports</div>
        <div style="font-size: 20px; font-weight: 700; margin-top: 4px;">{{ reports.length }}</div>
        <div style="font-size: 12px; opacity: 0.85;">Overspeed: {{ overspeedCount }}</div>
      </div>
      <div style="flex: 1; padding: 10px; border-radius: 10px; background: rgba(80,170,255,0.10);">
        <div style="font-size: 12px; opacity: 0.85;">Events (recent)</div>
        <div style="font-size: 20px; font-weight: 700; margin-top: 4px;">{{ events.length }}</div>
      </div>
    </div>

    <div style="margin-top: 14px;">
      <h3 style="margin: 10px 0 6px 0; font-size: 14px;">Reports (recent)</h3>
      <div v-if="reports.length === 0" style="opacity: 0.7; font-size: 13px; padding: 10px; border: 1px dashed rgba(255,255,255,0.18); border-radius: 10px;">
        No reports yet. Open the speedcam producer/API and send entry/exit events.
      </div>

      <div v-else style="display: flex; flex-direction: column; gap: 10px;">
        <div
          v-for="r in reports"
          :key="r.id"
          style="padding: 10px; border-radius: 10px; border: 1px solid rgba(255,255,255,0.12); background: rgba(0,0,0,0.10);"
        >
          <div style="display: flex; justify-content: space-between;">
            <div style="font-weight: 700;">
              {{ r.plate }}
              <span v-if="r.is_overspeed" style="margin-left: 8px; color: rgba(255,70,70,0.95);">OVERSPEED</span>
            </div>
            <div style="font-size: 12px; opacity: 0.9;">{{ formatTs(r.computed_at) }}</div>
          </div>
          <div style="font-size: 13px; margin-top: 6px;">
            Avg: <b>{{ r.avg_speed_km_h.toFixed(1) }}</b> km/h (limit {{ r.threshold_km_h.toFixed(0) }})
          </div>
          <div style="font-size: 12px; opacity: 0.85; margin-top: 4px;">
            Route: {{ r.entry_location_km.toFixed(1) }} → {{ r.exit_location_km.toFixed(1) }} km
          </div>
        </div>
      </div>
    </div>

    <div style="margin-top: 18px;">
      <h3 style="margin: 10px 0 6px 0; font-size: 14px;">Event history (recent)</h3>
      <div v-if="events.length === 0" style="opacity: 0.7; font-size: 13px; padding: 10px; border: 1px dashed rgba(255,255,255,0.18); border-radius: 10px;">
        No events yet.
      </div>
      <div v-else style="display: flex; flex-direction: column; gap: 8px;">
        <div
          v-for="e in events.slice(0, 80)"
          :key="e.id"
          style="padding: 8px 10px; border-radius: 10px; border: 1px solid rgba(255,255,255,0.10);"
        >
          <div style="display: flex; justify-content: space-between;">
            <div style="font-weight: 650;">
              {{ e.plate }}
              <span style="margin-left: 8px; opacity: 0.85;">{{ e.event_type }}</span>
            </div>
            <div style="font-size: 12px; opacity: 0.9;">{{ formatTs(e.timestamp) }}</div>
          </div>
          <div style="font-size: 12px; opacity: 0.85; margin-top: 4px;">
            Camera: {{ e.camera_id }} · Location: {{ e.location_km.toFixed(1) }} km
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

