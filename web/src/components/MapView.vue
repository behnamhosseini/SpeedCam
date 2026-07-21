<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { useSpeedStore } from '../stores/speed'

type XY = { x: number; y: number }
type Point2D = [number, number]

const speedStore = useSpeedStore()
const { meta, cars } = storeToRefs(speedStore)

const canvasRef = ref<HTMLCanvasElement | null>(null)

// Polyline world coordinates (from GeoJSON).
let polyline: Point2D[] = []
let cumDist: number[] = []
let totalDist = 1

let routeChainageStartKm = 0
let routeChainageEndKm = 20

// Cameras derived from geojson.
let cameraPoints: { cameraId: string; chainageKm: number }[] = []

// World -> screen transform.
let minX = 0
let maxX = 1
let minY = 0
let maxY = 1
let scale = 1
let padding = 30

const previewSpeedKmH = 45 // used for smooth movement before we receive exit

function safeNumber(v: any, fallback: number) {
  const n = typeof v === 'number' ? v : Number(v)
  return Number.isFinite(n) ? n : fallback
}

function clamp(n: number, a: number, b: number) {
  return Math.max(a, Math.min(b, n))
}

function hypot(dx: number, dy: number) {
  return Math.sqrt(dx * dx + dy * dy)
}

function worldToScreen(x: number, y: number) {
  const sx = (x - minX) * scale + padding
  // Flip Y so higher y appears “up” visually.
  const sy = (maxY - y) * scale + padding
  return { x: sx, y: sy }
}

function chainageToWorld(chainageKm: number): XY | null {
  if (polyline.length < 2) return null

  const u = (chainageKm - routeChainageStartKm) / (routeChainageEndKm - routeChainageStartKm || 1)
  const targetDist = clamp(u, 0, 1) * totalDist

  // Find segment containing targetDist.
  for (let i = 0; i < polyline.length - 1; i++) {
    const d0 = cumDist[i]
    const d1 = cumDist[i + 1]
    if (targetDist >= d0 && targetDist <= d1) {
      const t = d1 - d0 <= 0.000001 ? 0 : (targetDist - d0) / (d1 - d0)
      const [x0, y0] = polyline[i]
      const [x1, y1] = polyline[i + 1]
      return { x: x0 + (x1 - x0) * t, y: y0 + (y1 - y0) * t }
    }
  }

  // Fallback: end of polyline.
  const [x, y] = polyline[polyline.length - 1]
  return { x, y }
}

function carAngleAtChainage(chainageKm: number) {
  const delta = 0.35
  const p1 = chainageToWorld(chainageKm - delta)
  const p2 = chainageToWorld(chainageKm + delta)
  if (!p1 || !p2) return 0
  return Math.atan2(p2.y - p1.y, p2.x - p1.x)
}

function extractFromMeta() {
  const streets = meta.value?.streets
  const cameras = meta.value?.cameras
  if (!streets || !cameras) return

  // Expect a FeatureCollection with the first LineString being the main route.
  const features = streets.features || []
  const lineFeature = features.find((f: any) => f?.geometry?.type === 'LineString') || features[0]
  if (!lineFeature?.geometry?.coordinates) return

  polyline = (lineFeature.geometry.coordinates as any[]).map((c: any) => [Number(c[0]), Number(c[1])] as Point2D)

  const props = lineFeature.properties || {}
  routeChainageStartKm = safeNumber(props.route_chainage_start_km, routeChainageStartKm)
  routeChainageEndKm = safeNumber(props.route_chainage_end_km, routeChainageEndKm)

  // Compute cumulative distances using Euclidean distance in world units.
  cumDist = [0]
  totalDist = 0
  for (let i = 0; i < polyline.length - 1; i++) {
    const [x0, y0] = polyline[i]
    const [x1, y1] = polyline[i + 1]
    const seg = hypot(x1 - x0, y1 - y0)
    totalDist += seg
    cumDist.push(totalDist)
  }
  if (totalDist <= 0.000001) totalDist = 1

  // Bounds for scaling.
  minX = Math.min(...polyline.map((p) => p[0]))
  maxX = Math.max(...polyline.map((p) => p[0]))
  minY = Math.min(...polyline.map((p) => p[1]))
  maxY = Math.max(...polyline.map((p) => p[1]))
  if (minX === maxX) maxX = minX + 1
  if (minY === maxY) maxY = minY + 1

  cameraPoints = (cameras.features || []).map((f: any) => ({
    cameraId: String(f?.properties?.camera_id || ''),
    chainageKm: safeNumber(f?.properties?.chainage_km, 0),
  }))

  drawOnce()
}

function resizeCanvas() {
  const canvas = canvasRef.value
  if (!canvas) return

  const dpr = window.devicePixelRatio || 1
  const rect = canvas.getBoundingClientRect()
  const w = Math.max(320, rect.width)
  const h = Math.max(240, rect.height)

  canvas.width = Math.floor(w * dpr)
  canvas.height = Math.floor(h * dpr)

  const ctx = canvas.getContext('2d')
  if (!ctx) return
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)

  // update scale using bounds
  const worldW = maxX - minX
  const worldH = maxY - minY
  scale = Math.max(1e-6, Math.min((w - padding * 2) / worldW, (h - padding * 2) / worldH))
}

function roundedRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  const radius = Math.min(r, w / 2, h / 2)
  ctx.beginPath()
  ctx.moveTo(x + radius, y)
  ctx.arcTo(x + w, y, x + w, y + h, radius)
  ctx.arcTo(x + w, y + h, x, y + h, radius)
  ctx.arcTo(x, y + h, x, y, radius)
  ctx.arcTo(x, y, x + w, y, radius)
  ctx.closePath()
}

function drawOnce() {
  const canvas = canvasRef.value
  if (!canvas) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return

  resizeCanvas()

  // Background.
  ctx.clearRect(0, 0, canvas.width, canvas.height)
  const w = canvas.getBoundingClientRect().width
  const h = canvas.getBoundingClientRect().height
  ctx.fillStyle = 'rgba(10, 14, 20, 1)'
  ctx.fillRect(0, 0, w, h)

  // Route stroke with gentle animation via dash offset.
  const time = Date.now()
  if (polyline.length >= 2) {
    const dash = [12, 10]
    ctx.setLineDash(dash)
    ctx.lineWidth = 6
    ctx.strokeStyle = 'rgba(80, 170, 255, 0.55)'
    ctx.lineCap = 'round'
    ctx.lineJoin = 'round'
    ctx.beginPath()
    for (let i = 0; i < polyline.length; i++) {
      const [x, y] = polyline[i]
      const p = worldToScreen(x, y)
      if (i === 0) ctx.moveTo(p.x, p.y)
      else ctx.lineTo(p.x, p.y)
    }
    ctx.lineDashOffset = -(time * 0.02) % 100
    ctx.stroke()
    ctx.setLineDash([])
  }

  // Cameras.
  for (const cam of cameraPoints) {
    if (!cam.cameraId) continue
    const world = chainageToWorld(cam.chainageKm)
    if (!world) continue
    const p = worldToScreen(world.x, world.y)
    const pulse = 0.5 + 0.5 * Math.sin(time * 0.003 + cam.chainageKm)
    ctx.beginPath()
    ctx.fillStyle = `rgba(255, 220, 80, ${0.25 + pulse * 0.45})`
    ctx.arc(p.x, p.y, 9 + pulse * 6, 0, Math.PI * 2)
    ctx.fill()

    ctx.fillStyle = 'rgba(255, 255, 255, 0.9)'
    ctx.font = '12px system-ui, -apple-system, Segoe UI, Roboto, Arial'
    ctx.textAlign = 'center'
    ctx.fillText(cam.cameraId, p.x, p.y - 14)
  }

  // Cars.
  const carList = Object.values(cars.value)
  for (const car of carList) {
    if (!car.entry) continue

    const now = Date.now()
    let chainageKm = car.entry.chainageKm
    const entryMs = car.entry.timestampMs
    const isDone = Boolean(car.exit)

    if (car.exit) {
      const t0 = entryMs
      const t1 = car.exit.timestampMs
      if (t1 > t0) {
        const u = clamp((now - t0) / (t1 - t0), 0, 1)
        chainageKm = car.entry.chainageKm + (car.exit.chainageKm - car.entry.chainageKm) * u
      } else {
        chainageKm = car.exit.chainageKm
      }
    } else {
      const elapsedHours = (now - entryMs) / (1000 * 60 * 60)
      chainageKm = car.entry.chainageKm + elapsedHours * previewSpeedKmH
    }

    chainageKm = clamp(chainageKm, routeChainageStartKm, routeChainageEndKm)
    const world = chainageToWorld(chainageKm)
    if (!world) continue

    const p = worldToScreen(world.x, world.y)
    const angle = carAngleAtChainage(chainageKm)

    const isOver = car.exit?.isOverspeed || false
    const bodyColor = isOver ? 'rgba(255, 70, 70, 0.95)' : 'rgba(90, 220, 140, 0.95)'

    ctx.save()
    ctx.translate(p.x, p.y)
    ctx.rotate(angle)

    // Car body.
    ctx.fillStyle = bodyColor
    ctx.strokeStyle = 'rgba(0,0,0,0.35)'
    roundedRect(ctx, -14, -8, 28, 16, 6)
    ctx.fill()
    ctx.stroke()

    // Light pulse when overspeeding.
    const t = time * 0.01
    ctx.fillStyle = isOver ? `rgba(255,255,255,${0.55 + 0.35 * Math.sin(t)})` : 'rgba(255,255,255,0.55)'
    roundedRect(ctx, 7, -3, 8, 6, 3)
    ctx.fill()

    // Plate text.
    ctx.fillStyle = 'rgba(0,0,0,0.65)'
    ctx.font = '10px system-ui, -apple-system, Segoe UI, Roboto, Arial'
    ctx.textAlign = 'center'
    ctx.fillText(car.plate.slice(-5), 0, 4)

    ctx.restore()

    // Slight glow behind finished cars.
    if (isDone) {
      const glow = 0.3 + 0.7 * Math.exp(-(now - (car.exit?.timestampMs || now)) / 12000)
      ctx.beginPath()
      ctx.fillStyle = isOver ? `rgba(255,70,70,${0.2 * glow})` : `rgba(90,220,140,${0.15 * glow})`
      ctx.arc(p.x, p.y, 18, 0, Math.PI * 2)
      ctx.fill()
    }
  }
}

let raf: number | null = null
function loop() {
  drawOnce()
  raf = window.requestAnimationFrame(loop)
}

watch(meta, () => {
  if (meta.value) extractFromMeta()
}, { deep: false, immediate: true })

onMounted(() => {
  // We use a perpetual animation loop; it keeps the visualization “alive”.
  if (canvasRef.value) loop()
})

onBeforeUnmount(() => {
  if (raf) window.cancelAnimationFrame(raf)
})
</script>

<template>
  <div class="mapWrap">
    <canvas ref="canvasRef" class="mapCanvas"></canvas>
  </div>
</template>

<style scoped>
.mapWrap {
  position: relative;
  width: 100%;
  height: 100%;
  overflow: hidden;
}
.mapCanvas {
  width: 100%;
  height: 100%;
  display: block;
}
</style>

