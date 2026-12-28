<template>
  <div ref="box" class="w-full relative" :class="compact ? 'h-20' : 'h-24'" dir="ltr">
    <svg v-if="size.width > 0 && size.height > 0" :viewBox="`0 0 ${size.width} ${size.height}`" class="w-full h-full overflow-visible" aria-hidden="true">
      <defs v-for="(s, si) in chartSeries" :key="'g' + si">
        <linearGradient :id="gradId(si)" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" :style="{ stopColor: s.color, stopOpacity: 0.22 }" />
          <stop offset="100%" :style="{ stopColor: s.color, stopOpacity: 0 }" />
        </linearGradient>
      </defs>
      <!-- Horizontal grid lines -->
      <g stroke="currentColor" class="text-light-outline-variant dark:text-dark-outline-variant" stroke-width="1" stroke-dasharray="3 3" opacity="0.55">
        <line v-for="y in gridY" :key="y" :x1="left" :y1="y" :x2="right" :y2="y" />
      </g>
      <!-- Y-axis labels -->
      <g class="fill-light-on-surface-variant dark:fill-dark-on-surface-variant font-mono" :style="{ fontSize: compact ? '9px' : '10px' }">
        <text v-for="(label, li) in tickLabels" :key="li" x="0" :y="labelY[li]">{{ label }}</text>
      </g>
      <!-- Series -->
      <template v-for="(s, si) in chartSeries" :key="si">
        <path v-if="s.fill && s.path" :d="s.area" :fill="'url(#' + gradId(si) + ')'" />
        <path v-if="s.path" :d="s.path" fill="none" :style="{ stroke: s.color }" stroke-width="2" stroke-linecap="round" />
      </template>
    </svg>
  </div>
</template>

<script lang="ts" setup>
import { computed, getCurrentInstance, onBeforeUnmount, onMounted, reactive, ref } from 'vue'

export interface SparkSeries {
  data: number[]
  // A CSS colour: the panel's own variables follow the light and dark themes.
  color: string
  fill?: boolean
}

const props = withDefaults(defineProps<{
  series: SparkSeries[]
  format: (value: number) => string
  // Fixed top of the axis; 0 sizes the axis to the data.
  max?: number
  samples?: number
  // The units the axis and its labels are shown in: sizes are binary
  // (1024 B to a KB) and packet counts decimal (1000 to a K).
  scale?: 'binary' | 'decimal'
  // The shorter chart the resource tiles use.
  compact?: boolean
}>(), {
  max: 0,
  samples: 24,
  scale: 'binary',
  compact: false,
})

const uid = getCurrentInstance()?.uid ?? 0
const gradId = (index: number) => `sui-spark-${uid}-${index}`

// The chart is drawn in the container's own pixels rather than scaled from a
// fixed viewBox: the tiles are not all the same width, so a stretched viewBox
// would smear the axis labels and thicken the curves on the narrower cards.
const box = ref<HTMLElement | null>(null)
const size = reactive({ width: 0, height: 0 })
let observer: ResizeObserver | null = null

const measure = (): void => {
  const el = box.value
  if (!el) return
  const width = Math.round(el.clientWidth)
  const height = Math.round(el.clientHeight)
  if (width > 0 && height > 0 && (width !== size.width || height !== size.height)) {
    size.width = width
    size.height = height
  }
}

onMounted(() => {
  measure()
  if (typeof ResizeObserver !== 'undefined') {
    observer = new ResizeObserver(measure)
    if (box.value) observer.observe(box.value)
  }
  window.addEventListener('resize', measure)
})

onBeforeUnmount(() => {
  observer?.disconnect()
  observer = null
  window.removeEventListener('resize', measure)
})

const left = 36
const top = 14

const right = computed((): number => Math.max(left + 1, size.width - 8))
const bottom = computed((): number => Math.max(top + 1, size.height - 20))

const gridY = computed((): number[] => {
  const ys: number[] = []
  for (let i = 0; i <= 2; i++) {
    ys.push(+(top + (bottom.value - top) * i / 2).toFixed(1))
  }
  return ys
})
const labelY = computed((): number[] => gridY.value.map(y => +(y + 4).toFixed(1)))

const axisMax = computed((): number => {
  if (props.max > 0) return props.max
  let raw = 0
  for (const s of props.series) {
    for (const v of s.data) {
      if (v > raw) raw = v
    }
  }
  if (props.scale === 'decimal') {
    // A packet-rate axis never shrinks below a thousand: an idle chart shows
    // kilo-packets, not a fraction of one.
    if (raw < 1000) return 1000
    const magnitude = Math.pow(10, Math.floor(Math.log10(raw)))
    for (const m of [1, 2, 5, 10]) {
      if (raw <= m * magnitude) return m * magnitude
    }
    return 10 * magnitude
  }
  // A byte-rate axis never shrinks below a kilobyte, and it rounds up in the
  // same binary steps the labels are written in (1, 2, 4 … 128 of a unit), so
  // every tick reads as a round figure: 8, 6, 4, 2 MB, not 5, 4, 2, 1.
  if (raw < 1024) return 1024
  let unit = 1
  while (raw / unit >= 1024) unit *= 1024
  let mult = 1
  while (raw / unit > mult) mult *= 2
  return mult * unit
})

const tickLabels = computed((): string[] => {
  const max = axisMax.value
  return [max, max * 0.5, 0].map(v => props.format(v))
})

interface ChartSeries {
  color: string
  fill: boolean
  path: string
  area: string
}

// The points of one series across the whole plot. Only the samples the panel
// has actually read are drawn, spread over the full width, so a freshly opened
// dashboard shows its first reading from the start instead of a line that runs
// flat along zero and jumps up at the far edge.
const seriesPath = (values: number[], max: number): string => {
  const vals = values.slice(-props.samples)
  if (vals.length === 0) return ''
  const xLeft = left
  const xRight = right.value
  const yTop = top
  const yBottom = bottom.value
  const yOf = (v: number): number => {
    const ratio = Math.max(0, Math.min(1, (v || 0) / max))
    return yBottom - ratio * (yBottom - yTop)
  }
  if (vals.length === 1) {
    const y = yOf(vals[0]).toFixed(1)
    return `M${xLeft},${y} L${xRight},${y}`
  }
  const stepX = (xRight - xLeft) / (vals.length - 1)
  let path = ''
  for (let i = 0; i < vals.length; i++) {
    const x = xLeft + i * stepX
    const y = yOf(vals[i])
    if (i === 0) {
      path += `M${x.toFixed(1)},${y.toFixed(1)}`
    } else {
      const prev = yOf(vals[i - 1])
      const midX = (xLeft + (i - 0.5) * stepX).toFixed(1)
      path += ` C${midX},${prev.toFixed(1)} ${midX},${y.toFixed(1)} ${x.toFixed(1)},${y.toFixed(1)}`
    }
  }
  return path
}

const chartSeries = computed((): ChartSeries[] => {
  const max = axisMax.value
  return props.series.map(s => {
    const path = seriesPath(s.data, max)
    const area = path ? `${path} L${right.value},${bottom.value} L${left},${bottom.value} Z` : ''
    return { color: s.color, fill: !!s.fill, path, area }
  })
})
</script>
