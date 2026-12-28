<template>
  <div
    v-if="visible"
    role="dialog"
    aria-modal="true"
    aria-labelledby="stats-modal-title"
    class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-4 bg-light-on-background/45 dark:bg-dark-background/75 backdrop-blur-xs"
    @click.self="$emit('close')"
  >
    <div class="w-full max-w-3xl max-h-[92vh] sm:max-h-[90vh] rounded-t-2xl sm:rounded-2xl sheet-animate bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2 shadow-xl overflow-hidden">
      <div class="w-10 h-1 rounded-full bg-light-outline-variant dark:bg-dark-outline-variant mx-auto mb-0.5 shrink-0 sm:hidden" />

      <!-- Compact header -->
      <header class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-light-outline-variant dark:border-dark-outline-variant shrink-0">
        <div class="flex items-center gap-2 min-w-0">
          <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
            <span class="material-symbols-outlined text-[17px]" aria-hidden="true">show_chart</span>
          </div>
          <h2 id="stats-modal-title" class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('stats.graphTitle') }}</h2>
          <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container border border-light-outline-variant dark:border-dark-outline-variant font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate" dir="ltr" data-digits="latin">{{ tag }}</span>
        </div>

        <div class="flex items-center gap-2">
          <!-- Auto-refresh switch -->
          <div class="inline-flex items-center gap-1.5 px-2 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.autoRefresh') }}</span>
            <ToggleSwitch :model-value="autoRefresh" :label="$t('stats.autoRefresh')" @update:model-value="autoRefresh = $event" />
          </div>

          <button
            id="refresh-chart-btn"
            type="button"
            :aria-label="$t('actions.update')"
            :title="$t('actions.update')"
            class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer"
            @click="loadData"
          >
            <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
            <span v-else class="material-symbols-outlined text-[16px]" aria-hidden="true">refresh</span>
          </button>

          <button
            type="button"
            :aria-label="$t('actions.close')"
            :title="$t('actions.close')"
            class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface flex items-center justify-center transition-colors cursor-pointer"
            @click="$emit('close')"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">close</span>
          </button>
        </div>
      </header>

      <!-- Modal body -->
      <div class="overflow-y-auto flex-1 flex flex-col gap-2">
        <!-- Time range selector and summary pills -->
        <section :aria-label="$t('stats.graphTitle')" class="flex flex-col gap-2">
          <div class="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-1.5">
            <div id="stats-ranges" role="tablist" :aria-label="$t('stats.graphTitle')" class="flex flex-wrap items-center gap-1">
              <button
                v-for="p in periods"
                :key="p.value"
                type="button"
                role="tab"
                :aria-selected="limit === p.value"
                class="range-btn px-2.5 py-1 rounded-lg font-label text-label-sm tabular-nums transition-colors cursor-pointer"
                :class="limit === p.value
                  ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
                  : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
                @click="selectPeriod(p.value)"
              >
                {{ p.title }}
              </button>
            </div>
            <button
              id="stats-custom-range"
              type="button"
              :aria-label="$t('stats.custom')"
              :title="$t('stats.custom')"
              :aria-pressed="limit === 0"
              class="w-7 h-7 rounded-lg border bg-light-surface dark:bg-dark-surface hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer"
              :class="limit === 0
                ? 'border-light-primary dark:border-dark-primary text-light-primary dark:text-dark-primary'
                : 'border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary'"
              @click="selectPeriod(0)"
            >
              <span class="material-symbols-outlined text-[16px]" aria-hidden="true">calendar_month</span>
            </button>
          </div>

          <!-- Custom range pickers -->
          <div v-if="limit === 0" class="grid grid-cols-2 gap-2 rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5">
            <DatePick
              :expiry="rangeStart"
              :label="$t('stats.from')"
              input-id="statsFrom"
              @submit="setRangeStart"
            />
            <DatePick
              :expiry="rangeEnd"
              :label="$t('stats.to')"
              input-id="statsTo"
              @submit="setRangeEnd"
            />
          </div>

          <!-- Compact summary stat strip -->
          <div v-if="loaded && !loading" class="grid grid-cols-1 sm:grid-cols-3 gap-1.5 sm:gap-2">
            <div class="rounded-xl bg-light-warning-container dark:bg-dark-warning-container px-2.5 py-1.5 flex items-center justify-between gap-2">
              <div class="flex items-center gap-1.5 min-w-0">
                <span class="material-symbols-outlined text-[15px] text-light-on-warning-container dark:text-dark-on-warning-container shrink-0" aria-hidden="true">arrow_upward</span>
                <span class="font-label text-label-sm text-light-on-warning-container dark:text-dark-on-warning-container">{{ $t('stats.upload') }}:</span>
              </div>
              <span id="stat-upload" class="font-mono text-mono-sm text-light-on-warning-container dark:text-dark-on-warning-container tabular-nums" dir="ltr">{{ fmt(totalUp) }}</span>
            </div>

            <div class="rounded-xl bg-light-success-container dark:bg-dark-success-container px-2.5 py-1.5 flex items-center justify-between gap-2">
              <div class="flex items-center gap-1.5 min-w-0">
                <span class="material-symbols-outlined text-[15px] text-light-on-success-container dark:text-dark-on-success-container shrink-0" aria-hidden="true">arrow_downward</span>
                <span class="font-label text-label-sm text-light-on-success-container dark:text-dark-on-success-container">{{ $t('stats.download') }}:</span>
              </div>
              <span id="stat-download" class="font-mono text-mono-sm text-light-on-success-container dark:text-dark-on-success-container tabular-nums" dir="ltr">{{ fmt(totalDown) }}</span>
            </div>

            <div class="rounded-xl bg-light-primary-container dark:bg-dark-primary-container px-2.5 py-1.5 flex items-center justify-between gap-2">
              <div class="flex items-center gap-1.5 min-w-0">
                <span class="material-symbols-outlined text-[15px] text-light-on-primary-container dark:text-dark-on-primary-container shrink-0" aria-hidden="true">data_usage</span>
                <span class="font-label text-label-sm text-light-on-primary-container dark:text-dark-on-primary-container">{{ $t('main.stats.totalUsage') }}:</span>
              </div>
              <span id="stat-total" class="font-mono text-mono-sm text-light-on-primary-container dark:text-dark-on-primary-container tabular-nums" dir="ltr">{{ fmt(totalUp + totalDown) }}</span>
            </div>
          </div>
        </section>

        <!-- Traffic chart surface -->
        <section :aria-label="$t('stats.graphTitle')" class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2">
          <!-- Interactive legend -->
          <div class="flex items-center justify-center gap-3">
            <button
              id="legend-upload"
              type="button"
              :aria-pressed="showUp"
              class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-md bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-label text-label-sm text-light-on-surface dark:text-dark-on-surface transition-opacity cursor-pointer"
              :style="{ opacity: showUp ? 1 : 0.45 }"
              @click="toggleSeries('up')"
            >
              <span class="w-4 h-2 rounded-sm bg-light-warning-container dark:bg-dark-warning-container border border-light-warning dark:border-dark-warning inline-block"></span>
              <span>{{ $t('stats.upload') }}</span>
            </button>
            <button
              id="legend-download"
              type="button"
              :aria-pressed="showDown"
              class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-md bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-label text-label-sm text-light-on-surface dark:text-dark-on-surface transition-opacity cursor-pointer"
              :style="{ opacity: showDown ? 1 : 0.45 }"
              @click="toggleSeries('down')"
            >
              <span class="w-4 h-2 rounded-sm bg-light-success-container dark:bg-dark-success-container border border-light-success dark:border-dark-success inline-block"></span>
              <span>{{ $t('stats.download') }}</span>
            </button>
          </div>

          <!-- Chart frame -->
          <div class="w-full rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2">
            <div v-if="loading" class="h-56 sm:h-64 rounded-lg bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
            <template v-else>
              <div v-if="alert" class="h-56 sm:h-64 flex flex-col items-center justify-center gap-2 text-center">
                <span class="material-symbols-outlined text-[28px] text-light-warning dark:text-dark-warning" aria-hidden="true">warning</span>
                <span class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('noData') }}</span>
              </div>
              <div v-else-if="loaded" class="relative w-full h-56 sm:h-64">
                <LineChart
                  ref="chartRef"
                  :key="theme.global.name"
                  :data="usage"
                  :options="<any>options"
                />
              </div>
            </template>
          </div>
        </section>
      </div>

      <!-- Compact footer -->
      <footer class="pt-2 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-between gap-2 shrink-0">
        <button
          type="button"
          class="px-3 py-1.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high font-label text-label-lg transition-colors cursor-pointer"
          @click="$emit('close')"
        >
          <span class="font-label text-label-lg">{{ $t('actions.close') }}</span>
        </button>
        <span id="traffic-footer-pill" class="px-2.5 py-1 rounded-full bg-light-surface-container dark:bg-dark-surface-container border border-light-outline-variant dark:border-dark-outline-variant font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant tabular-nums truncate" dir="ltr" data-digits="latin">{{ tag }} · {{ periodLabel }}</span>
      </footer>
    </div>
  </div>
</template>

<script lang="ts">
import { i18n } from '@/locales'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import HttpUtils from '@/plugins/httputil'
import { HumanReadable } from '@/plugins/utils'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend,
  Filler,
} from 'chart.js'
import type { ChartData } from 'chart.js'
import { ref } from 'vue'
import { useTheme } from 'vuetify'
import { Line } from 'vue-chartjs'
import DatePick from '@/components/DateTime.vue'
ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend,
  Filler
)
ChartJS.defaults.font.family = 'Vazirmatn'

// api/stats answers with the window it covers and a sparse map of bucket index
// to [upload, download]; buckets with no traffic are simply absent.
interface StatsResponse {
  stats: Record<string, [number, number]>
  startTime: number
  bucketSpan: number
  numBuckets?: number
}

// The query api/stats takes: the resource to chart, plus either a preset span
// or an explicit range.
interface StatsParams {
  resource: string
  tag: string
  limit?: number
  start?: number
  end?: number
  // A client of a node is charted from that node's own history.
  node?: number
}

// vue-chartjs exposes the Chart instance on the component, so the legend
// buttons can ask it to redraw after a dataset is hidden or shown.
interface LineHandle {
  chart?: { update: () => void }
}

export default {
  components: { ToggleSwitch,
    LineChart: Line,
    DatePick
  },
  props: {
    visible: { type: Boolean, required: true },
    resource: { type: String, required: true },
    tag: { type: String, required: true },
    // The node the charted object lives on; 0 for this server.
    node: { type: Number, default: 0 },
  },
  emits: ['close'],
  data() {
    return {
      theme: useTheme(),
      loading: false,
      loaded: false,
      alert: false,
      intervalId: <ReturnType<typeof setInterval> | 0>0,
      autoRefresh: localStorage.getItem('statsAutoRefresh') === 'true',
      // Sum of the loaded window, shown as pills above the chart (#1219)
      totalUp: 0,
      totalDown: 0,
      // The legend buttons above the chart hide or show each series
      showUp: true,
      showDown: true,
      limit: 1,
      rangeStart: 0,
      rangeEnd: 0,
      periods: [
        { value: 1, title: i18n.global.n(1) + i18n.global.t('date.h')},
        { value: 6, title: i18n.global.n(6) + i18n.global.t('date.h')},
        { value: 12, title: i18n.global.n(12) + i18n.global.t('date.h')},
        { value: 24, title: i18n.global.n(1) + i18n.global.t('date.d')},
        { value: 48, title: i18n.global.n(2) + i18n.global.t('date.d')},
        { value: 240, title: i18n.global.n(10) + i18n.global.t('date.d')},
        { value: 480, title: i18n.global.n(20) + i18n.global.t('date.d')},
        { value: 720, title: i18n.global.n(30) + i18n.global.t('date.d')},
      ],
      baseOptions: {
        responsive: true,
        maintainAspectRatio: false,
        interaction: {
          intersect: false,
          mode: 'index',
        },
        elements: {
          point: { pointStyle: 'circle', radius: 0, hitRadius: 10 },
          line: { tension: 0.3, borderWidth: 2 },
        },
        plugins: {
          // The legend above the chart is the panel's own, so the chart's
          // built-in one stays out of the way.
          legend: { display: false },
          tooltip: {
            callbacks: {
              footer: (items: { raw: number | null }[]) => {
                return HumanReadable.sizeFormat(items.reduce((acc, c) => acc + (c.raw ?? 0), 0), 2, true)
              }
            }
          }
        },
        scales: {
          y: {
            grid: {
              color: '#777777',
            },
            beginAtZero: true,
            ticks: {
              callback: function(label: string | number) {
                return label == 0 ? 0 : HumanReadable.sizeFormat(Number(label),0, true)
              },
              count: 10
            }
          }
        }
      },
      usage: ref(<ChartData<'line'>>{}),
    }
  },
  computed: {
    options() {
      const onSurface = this.theme.current.colors['on-surface']
      const dark = this.theme.current.dark
      const text = onSurface
      const gridY = dark ? '#333333' : '#88888850'
      const gridX = dark ? '#333333' : '#88888850'
      return {
        ...this.baseOptions,
        plugins: {
          ...this.baseOptions.plugins,
          legend: { display: false },
        },
        scales: {
          y: {
            ...this.baseOptions.scales.y,
            grid: { color: gridY },
            ticks: { ...this.baseOptions.scales.y.ticks, color: text },
          },
          x: {
            grid: { color: gridX },
            ticks: { color: text },
          },
        },
      }
    },
    // The footer pill names the span the chart is showing.
    periodLabel(): string {
      if (this.limit === 0) return i18n.global.t('stats.custom')
      return this.periods.find(p => p.value === this.limit)?.title ?? ''
    },
  },
  watch: {
    visible(v) {
      if (v) {
        this.limit = 1
        this.rangeStart = 0
        this.rangeEnd = 0
        this.loadData()
        if (this.autoRefresh) this.startAutoRefresh()
      } else {
        this.loaded = false
        this.alert = false
        this.usage.labels = []
        if (this.usage.datasets) {
          this.usage.datasets[0].data = []
          this.usage.datasets[1].data = []
        }
        this.stopAutoRefresh()
      }
    },
    autoRefresh(v) {
      localStorage.setItem('statsAutoRefresh', v ? 'true' : 'false')
      // Live refresh only makes sense on presets, not a fixed custom range
      if (v && this.limit !== 0) this.startAutoRefresh()
      else this.stopAutoRefresh()
    }
  },
  methods: {
    async loadData() {
      this.loading = true
      let params: StatsParams = { resource: this.resource, tag: this.tag }
      if (this.node > 0) params.node = this.node
      let span = this.limit
      if (this.limit === 0) {
        if (!this.rangeStart || !this.rangeEnd || this.rangeEnd <= this.rangeStart) {
          this.alert = true
          this.loaded = false
          this.loading = false
          return
        }
        params.start = this.rangeStart
        params.end = this.rangeEnd
        span = Math.max(1, Math.round((this.rangeEnd - this.rangeStart) / 3600))
      } else {
        params.limit = this.limit
      }
      const data = await HttpUtils.get<StatsResponse>('api/stats', params)
      if (data.success && data.obj.stats) {
        const {stats, bucketSpan, startTime} = data.obj
        const count = data.obj.numBuckets ?? 360
        const l = String(i18n.global.locale) == 'fa' ? "fa-IR" : "en-US"
        const labels = <string[]>[]
        const uplinkData = <(number|null)[]>[]
        const downlinkData = <(number|null)[]>[]
        this.totalUp = 0
        this.totalDown = 0
        for (let i = 0; i<count; i++) {
          const step = startTime + (i*bucketSpan)
          labels.push(this.genLable(step*1000,l,span))
          if (!stats[i]) {
            uplinkData.push(null)
            downlinkData.push(null)
          } else {
            uplinkData.push(stats[i][0])
            downlinkData.push(stats[i][1])
            this.totalUp += stats[i][0] ?? 0
            this.totalDown += stats[i][1] ?? 0
          }
        }
        this.usage = {
          labels: labels,
          datasets: [
            {
              label: i18n.global.t('stats.upload'),
              backgroundColor: 'rgba(255, 165, 0, 0.4)',
              borderColor: 'rgba(255, 165, 0)',
              fill: true,
              hidden: !this.showUp,
              data: uplinkData
            },
            {
              label: i18n.global.t('stats.download'),
              backgroundColor: 'rgba(0, 128, 0, 0.2)',
              borderColor: 'rgba(0, 128, 0)',
              fill: true,
              hidden: !this.showDown,
              data: downlinkData
            }
          ],
        }
        this.loaded = true
        this.alert = false
      } else {
        this.alert = true
        this.loaded = false
      }
      this.loading = false
    },
    // The legend hides a series the way the chart's own legend would: the
    // dataset leaves the canvas without the data being fetched again.
    toggleSeries(series: 'up' | 'down') {
      if (series === 'up') this.showUp = !this.showUp
      else this.showDown = !this.showDown
      const datasets = this.usage.datasets
      if (datasets && datasets.length >= 2) {
        datasets[0].hidden = !this.showUp
        datasets[1].hidden = !this.showDown
      }
      const handle = this.$refs.chartRef as unknown as LineHandle | undefined
      handle?.chart?.update()
    },
    startAutoRefresh() {
      if (!this.intervalId) {
        this.intervalId = setInterval(() => { this.loadData() }, 10000)
      }
    },
    stopAutoRefresh() {
      if (this.intervalId) {
        clearInterval(this.intervalId)
        this.intervalId = 0
      }
    },
    selectPeriod(v: number) {
      this.limit = v
      this.selectPreset(v)
    },
    selectPreset(v:number) {
      if (v === 0) {
        // Custom range mode: default to the last 24h, never live-refresh
        if (!this.rangeStart || !this.rangeEnd) {
          const now = Math.floor(Date.now() / 1000)
          this.rangeEnd = now
          this.rangeStart = now - 86400
        }
        this.stopAutoRefresh()
      } else if (this.autoRefresh) {
        // Back to a preset: resume live mode only when the user opted in
        this.startAutoRefresh()
      }
      this.loadData()
    },
    setRangeStart(v:number) {
      this.rangeStart = v
      this.loadData()
    },
    setRangeEnd(v:number) {
      this.rangeEnd = v
      this.loadData()
    },
    fmt(v: number) {
      return HumanReadable.sizeFormat(v)
    },
    genLable(step:number, locale: string, limit: number) {
      return new Date(step).toLocaleString(locale,{
        month: limit < 480 ? undefined : '2-digit',
        day: limit < 24 ? undefined : '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        hour12: false,
      })
    },
  }
}
</script>
