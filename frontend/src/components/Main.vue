<template>
  <div class="flex flex-col gap-2">
    <!-- Row 1: Micro KPI Strip (4 compact tiles) -->
    <section aria-label="وضعیت سریع منابع" class="grid grid-cols-2 xl:grid-cols-4 gap-2">
      <!-- KPI 1: CPU -->
      <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-1.5">
        <div class="flex items-center justify-between gap-1.5">
          <div class="flex items-center gap-1.5 min-w-0">
            <div class="w-6 h-6 rounded-md bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary shrink-0">
              <span class="material-symbols-outlined text-[15px]" aria-hidden="true">memory</span>
            </div>
            <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('main.kpi.cpu') }}</span>
          </div>
          <span class="font-headline text-title-md text-light-primary dark:text-dark-primary tabular-nums shrink-0" dir="ltr">{{ cpuPct }}%</span>
        </div>
        <div class="w-full h-1 rounded-full bg-light-surface-container dark:bg-dark-surface-container-low overflow-hidden">
          <div class="h-full rounded-full bg-light-primary dark:bg-dark-primary" :style="{ width: cpuPct + '%' }"></div>
        </div>
        <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ cpuHint }}</span>
      </article>

      <!-- KPI 2: RAM -->
      <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-1.5">
        <div class="flex items-center justify-between gap-1.5">
          <div class="flex items-center gap-1.5 min-w-0">
            <div class="w-6 h-6 rounded-md bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary shrink-0">
              <span class="material-symbols-outlined text-[15px]" aria-hidden="true">developer_board</span>
            </div>
            <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('main.kpi.mem') }}</span>
          </div>
          <span class="font-label text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr">{{ memPairText }}</span>
        </div>
        <div class="w-full h-1 rounded-full bg-light-surface-container dark:bg-dark-surface-container-low overflow-hidden">
          <div class="h-full rounded-full bg-light-secondary dark:bg-dark-secondary" :style="{ width: memPct + '%' }"></div>
        </div>
        <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant tabular-nums">{{ $t('main.kpi.memHint', { percent: memPct }) }}</span>
      </article>

      <!-- KPI 3: Disk -->
      <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-1.5">
        <div class="flex items-center justify-between gap-1.5">
          <div class="flex items-center gap-1.5 min-w-0">
            <div class="w-6 h-6 rounded-md bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary shrink-0">
              <span class="material-symbols-outlined text-[15px]" aria-hidden="true">hard_drive</span>
            </div>
            <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('main.kpi.dsk') }}</span>
          </div>
          <span class="font-label text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr">{{ dskPairText }}</span>
        </div>
        <div class="w-full h-1 rounded-full bg-light-surface-container dark:bg-dark-surface-container-low overflow-hidden">
          <div class="h-full rounded-full bg-brand-blue-soft" :style="{ width: dskPct + '%' }"></div>
        </div>
        <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant tabular-nums">{{ $t('main.kpi.diskHint', { percent: dskPct }) }}</span>
      </article>

      <!-- KPI 4: Swap -->
      <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-1.5">
        <div class="flex items-center justify-between gap-1.5">
          <div class="flex items-center gap-1.5 min-w-0">
            <div class="w-6 h-6 rounded-md bg-light-surface-container dark:bg-dark-surface-container-high flex items-center justify-center text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">
              <span class="material-symbols-outlined text-[15px]" aria-hidden="true">swap_horiz</span>
            </div>
            <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('main.kpi.swp') }}</span>
          </div>
          <span class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant tabular-nums shrink-0" dir="ltr">{{ swpHasSpace ? swpPairText : '-/-' }}</span>
        </div>
        <div class="w-full h-1 rounded-full bg-light-surface-container dark:bg-dark-surface-container-low overflow-hidden">
          <div class="h-full rounded-full bg-light-outline dark:bg-dark-outline" :style="{ width: swpPct + '%' }"></div>
        </div>
        <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ swpHasSpace ? $t('main.kpi.swapHint', { percent: swpPct }) : $t('main.kpi.swapEmpty') }}</span>
      </article>
    </section>

    <!-- Row 2: Network Traffic & Packets (Compact 7 + 5 Split) -->
    <section aria-label="تحلیل شبکه" class="grid grid-cols-1 lg:grid-cols-12 gap-2">
      <!-- Chart 1: Network Traffic -->
      <article class="lg:col-span-7 rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2">
        <header class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-1.5">
            <h2 class="font-title text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('main.chart.net') }}</h2>
            <span class="hidden sm:inline font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">(Network Traffic)</span>
          </div>
          <div class="flex items-center gap-2.5 sm:gap-3">
            <div class="flex items-center gap-1">
              <span class="w-2 h-2 rounded-full bg-light-primary dark:bg-dark-primary"></span>
              <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.download') }}</span>
              <span class="font-mono text-label-sm text-light-primary dark:text-dark-primary tabular-nums" dir="ltr">{{ netDownText }}</span>
            </div>
            <div class="flex items-center gap-1">
              <span class="w-2 h-2 rounded-full bg-brand-blue-glow"></span>
              <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.upload') }}</span>
              <span class="font-mono text-label-sm text-light-on-surface dark:text-dark-on-surface tabular-nums" dir="ltr">{{ netUpText }}</span>
            </div>
          </div>
        </header>
        <div class="relative w-full h-24">
          <SparkChart :series="netSeries" :format="sizeTick" />
        </div>
      </article>

      <!-- Chart 2: Network Packets -->
      <article class="lg:col-span-5 rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2">
        <header class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-1.5">
            <h2 class="font-title text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('main.chart.pnet') }}</h2>
            <span class="font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">(Packets)</span>
          </div>
          <span class="font-mono text-mono-sm text-light-primary dark:text-dark-primary tabular-nums" dir="ltr">{{ pktRateText }}</span>
        </header>
        <div class="relative w-full h-24">
          <SparkChart :series="pktSeries" :format="packetTick" scale="decimal" />
        </div>
      </article>
    </section>

    <!-- Row 3: Resource Sparklines (3 compact equal tiles) -->
    <section aria-label="نمودار منابع سیستم" class="grid grid-cols-1 md:grid-cols-3 gap-2">
      <!-- CPU Sparkline -->
      <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-1.5">
        <header class="flex items-center justify-between gap-2">
          <h2 class="font-title text-label-lg text-light-on-surface dark:text-dark-on-surface">{{ $t('main.chart.cpu') }}</h2>
          <span class="font-mono text-mono-sm text-light-primary dark:text-dark-primary tabular-nums" dir="ltr">{{ cpuPct }}%</span>
        </header>
        <div class="relative w-full h-20">
          <SparkChart :series="cpuSeries" :format="percentTick" :max="100" compact />
        </div>
      </article>

      <!-- RAM Sparkline -->
      <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-1.5">
        <header class="flex items-center justify-between gap-2">
          <h2 class="font-title text-label-lg text-light-on-surface dark:text-dark-on-surface">{{ $t('main.chart.mem') }}</h2>
          <span class="font-mono text-mono-sm text-light-primary dark:text-dark-primary tabular-nums" dir="ltr">{{ memPct }}%</span>
        </header>
        <div class="relative w-full h-20">
          <SparkChart :series="memSeries" :format="percentTick" :max="100" compact />
        </div>
      </article>

      <!-- Disk I/O Sparkline -->
      <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-1.5">
        <header class="flex items-center justify-between gap-2">
          <h2 class="font-title text-label-lg text-light-on-surface dark:text-dark-on-surface">{{ $t('main.chart.dio') }}</h2>
          <span class="font-mono text-mono-sm text-light-primary dark:text-dark-primary tabular-nums" dir="ltr">{{ dioRateText }}</span>
        </header>
        <div class="relative w-full h-20">
          <SparkChart :series="dioSeries" :format="sizeTick" compact />
        </div>
      </article>
    </section>

    <!-- Row 4: Dense System & Sing-box Metadata Grid -->
    <section aria-label="اطلاعات سیستم و هسته" class="grid grid-cols-1 lg:grid-cols-2 gap-2">
      <!-- System Data Card -->
      <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2">
        <header class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-1.5">
            <span class="material-symbols-outlined text-[17px] text-light-primary dark:text-dark-primary" aria-hidden="true">dns</span>
            <h2 class="font-title text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('main.info.sys') }}</h2>
          </div>
          <button
            type="button"
            :aria-label="$t('main.infoRefresh')"
            :title="$t('main.infoRefresh')"
            class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-light-surface-container dark:bg-dark-surface-container border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface hover:bg-light-primary-container dark:hover:bg-dark-primary-container hover:text-light-on-primary-container dark:hover:text-dark-on-primary-container font-label text-label-sm transition-colors"
            @click="reloadSys()"
          >
            <span class="material-symbols-outlined text-[14px]" aria-hidden="true">refresh</span>
            <span>{{ $t('main.info.refresh') }}</span>
          </button>
        </header>

        <dl class="grid grid-cols-2 sm:grid-cols-3 gap-1.5">
          <div class="col-span-2 sm:col-span-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex flex-col gap-0.5">
            <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('main.info.host') }}</dt>
            <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr">{{ tilesData.sys?.hostName ?? '-' }}</dd>
          </div>
          <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex flex-col gap-0.5">
            <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('main.info.cpu') }}</dt>
            <dd class="font-label text-label-lg text-light-on-surface dark:text-dark-on-surface" :title="tilesData.sys?.cpuType">{{ tilesData.sys?.cpuCount ?? '-' }} {{ $t('main.info.core') }}</dd>
          </div>
          <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex flex-col gap-0.5">
            <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('main.info.uptime') }}</dt>
            <dd
              class="font-label text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums"
              :title="$t('main.info.startupTime') + ': ' + new Date((tilesData.sys?.bootTime || 0) * 1000).toLocaleString(locale)"
            >{{ HumanReadable.formatSecond((Date.now() / 1000) - (tilesData.sys?.bootTime || 0)) }}</dd>
          </div>
          <div class="col-span-2 sm:col-span-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex items-center justify-between sm:flex-col sm:items-start gap-1">
            <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('main.info.ipSupport') }}</dt>
            <dd class="flex items-center gap-1" dir="ltr">
              <span
                v-if="tilesData.sys?.ipv4?.length"
                class="px-1.5 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-label-sm"
                :title="tilesData.sys?.ipv4?.join('\n')"
              >IPv4</span>
              <span
                v-if="tilesData.sys?.ipv6?.length"
                class="px-1.5 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-label-sm"
                :title="tilesData.sys?.ipv6?.join('\n')"
              >IPv6</span>
            </dd>
          </div>
          <div class="col-span-2 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex items-center justify-between gap-2">
            <div class="flex flex-col gap-0.5">
              <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('version') }} S-UI Plus</dt>
              <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums" dir="ltr">v{{ tilesData.sys?.appVersion ?? '-' }}</dd>
            </div>
            <span
              v-if="Data().update"
              class="px-2 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-label text-label-sm tabular-nums"
              :title="$t('update.hint', { current: Data().update?.current })"
            >{{ $t('update.available', { version: Data().update?.latest }) }}</span>
          </div>
        </dl>
      </article>

      <!-- Sing-box Data Card -->
      <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2">
        <header class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-1.5">
            <span class="material-symbols-outlined text-[17px] text-light-primary dark:text-dark-primary" aria-hidden="true">hub</span>
            <h2 class="font-title text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('main.info.sbd') }}</h2>
          </div>
          <button
            v-if="tilesData.sbd?.running && !loading"
            type="button"
            class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-light-surface-container dark:bg-dark-surface-container border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface hover:bg-light-primary-container dark:hover:bg-dark-primary-container hover:text-light-on-primary-container dark:hover:text-dark-on-primary-container font-label text-label-sm transition-colors"
            :title="$t('actions.restartSb')"
            :aria-label="$t('actions.restartSb')"
            @click="restartSingbox()"
          >
            <span class="material-symbols-outlined text-[14px]" aria-hidden="true">restart_alt</span>
            <span>{{ $t('main.info.restart') }}</span>
          </button>
        </header>

        <dl class="grid grid-cols-2 sm:grid-cols-3 gap-1.5">
          <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex flex-col gap-0.5">
            <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('main.info.runState') }}</dt>
            <dd v-if="tilesData.sbd?.running" role="status" class="inline-flex items-center gap-1 font-label text-label-lg text-light-on-success-container dark:text-dark-success">
              <span class="w-1.5 h-1.5 rounded-full bg-light-success dark:bg-dark-success"></span>
              {{ $t('main.info.active') }} ({{ $t('yes') }})
            </dd>
            <dd v-else-if="tilesData.sbd?.maintenance" role="status" class="inline-flex items-center gap-1 font-label text-label-lg text-light-on-warning-container dark:text-dark-warning">
              <span class="w-1.5 h-1.5 rounded-full bg-light-warning dark:bg-dark-warning"></span>
              {{ $t('setting.maintenance') }}
            </dd>
            <dd v-else role="status" class="inline-flex items-center gap-1 font-label text-label-lg text-light-on-error-container dark:text-dark-error">
              <span class="w-1.5 h-1.5 rounded-full bg-light-error dark:bg-dark-error"></span>
              {{ $t('main.info.inactive') }} ({{ $t('no') }})
            </dd>
          </div>
          <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex flex-col gap-0.5">
            <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('main.info.memory') }}</dt>
            <dd class="font-label text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums">{{ tilesData.sbd?.stats?.Alloc ? HumanReadable.sizeFormat(tilesData.sbd.stats.Alloc) : '-' }}</dd>
          </div>
          <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex flex-col gap-0.5">
            <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('main.info.threads') }}</dt>
            <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums" dir="ltr">{{ tilesData.sbd?.stats?.NumGoroutine ?? '-' }}</dd>
          </div>
          <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex flex-col gap-0.5">
            <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('main.info.uptime') }}</dt>
            <dd class="font-label text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums">{{ HumanReadable.formatSecond(tilesData.sbd?.stats?.Uptime ?? 0) }}</dd>
          </div>
          <div class="col-span-2 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex items-center justify-between gap-2">
            <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('main.onlineUsers') }}</dt>
            <dd class="flex items-center gap-1" dir="ltr">
              <span
                v-if="tilesData.sbd?.running"
                class="px-2 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-label-sm tabular-nums"
                :title="$t('pages.clients') + '\n' + (Data().onlines.user ?? []).join('\n')"
              >{{ Data().onlines.user?.length ?? 0 }}</span>
              <span
                v-if="tilesData.sbd?.running"
                class="px-2 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-label-sm tabular-nums"
                :title="$t('pages.inbounds') + '\n' + (Data().onlines.inbound ?? []).join('\n')"
              >{{ Data().onlines.inbound?.length ?? 0 }}</span>
              <span
                v-if="tilesData.sbd?.running"
                class="px-2 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container-high text-light-on-surface-variant dark:text-dark-on-surface-variant font-mono text-label-sm tabular-nums"
                :title="$t('pages.outbounds') + '\n' + (Data().onlines.outbound ?? []).join('\n')"
              >{{ Data().onlines.outbound?.length ?? 0 }}</span>
            </dd>
          </div>
        </dl>
      </article>
    </section>
  </div>
</template>

<script lang="ts" setup>
import HttpUtils from '@/plugins/httputil'
import { HumanReadable } from '@/plugins/utils'
import Data from '@/store/modules/data'
import { i18n, locale } from '@/locales'
import SparkChart from '@/components/SparkChart.vue'
import type { SparkSeries } from '@/components/SparkChart.vue'
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'

interface Usage {
  current: number
  total: number
}

interface NetUsage {
  recv: number
  sent: number
  precv: number
  psent: number
}

interface DiskIo {
  read: number
  write: number
}

interface SysInfo {
  hostName: string
  cpuType: string
  cpuCount: number
  ipv4: string[]
  ipv6: string[]
  appVersion: string
  coreVersion?: string
  bootTime: number
}

interface SingBoxInfo {
  running: boolean
  maintenance: boolean
  stats: {
    Alloc: number
    NumGoroutine: number
    Uptime: number
  }
}

interface TilesData {
  cpu?: number
  mem?: Usage
  dsk?: Usage
  swp?: Usage
  net?: NetUsage
  dio?: DiskIo
  sys?: SysInfo
  sbd?: SingBoxInfo
}

const loading = ref(false)
const tilesData = ref<TilesData>({})

// What the panel asks for on every poll: the whole dashboard reads all of
// these at once, so the page shows every resource without the operator having
// to pick the tiles first.
const request = 'cpu,mem,dsk,swp,net,dio,sys,sbd'

const SAMPLES = 24
const history = reactive({
  cpu: <number[]>[],
  mem: <number[]>[],
  netDown: <number[]>[],
  netUp: <number[]>[],
  pktDown: <number[]>[],
  pktUp: <number[]>[],
  dioRead: <number[]>[],
  dioWrite: <number[]>[],
})

const pushSample = (list: number[], value: number) => {
  list.push(value)
  if (list.length > SAMPLES) list.shift()
}

let lastPoll = 0
let lastNet: NetUsage | null = null
let lastDio: DiskIo | null = null

const reloadData = async () => {
  const now = Date.now()
  const elapsed = lastPoll > 0 ? Math.max(0.5, (now - lastPoll) / 1000) : 2
  const msg = await HttpUtils.get<TilesData>('api/status', { r: request })
  if (!msg.success) return
  tilesData.value = msg.obj
  const d = msg.obj

  pushSample(history.cpu, d.cpu ?? 0)
  if (d.mem && d.mem.total > 0) {
    pushSample(history.mem, Math.ceil(d.mem.current * 100 / d.mem.total))
  }
  if (d.net && lastNet) {
    pushSample(history.netDown, Math.max(0, (d.net.recv - lastNet.recv) / elapsed))
    pushSample(history.netUp, Math.max(0, (d.net.sent - lastNet.sent) / elapsed))
    pushSample(history.pktDown, Math.max(0, (d.net.precv - lastNet.precv) / elapsed))
    pushSample(history.pktUp, Math.max(0, (d.net.psent - lastNet.psent) / elapsed))
  }
  if (d.dio && lastDio) {
    pushSample(history.dioRead, Math.max(0, (d.dio.read - lastDio.read) / elapsed))
    pushSample(history.dioWrite, Math.max(0, (d.dio.write - lastDio.write) / elapsed))
  }
  if (d.net) lastNet = d.net
  if (d.dio) lastDio = d.dio
  lastPoll = now
}

const reloadSys = async () => {
  const msg = await HttpUtils.get<TilesData>('api/status', { r: 'sys' })
  if (msg.success && msg.obj.sys) {
    tilesData.value.sys = msg.obj.sys
  }
}

// The next poll is scheduled only once the previous one has answered. A fixed
// interval fired again while a slow api/status was still in flight, and the
// duplicate cancelled it. The generation stops a poll that was in flight
// across a stop from starting a second chain.
let timerId: ReturnType<typeof setTimeout> | null = null
let pollGen = 0

const startTimer = () => {
  const gen = ++pollGen
  const tick = () => {
    timerId = setTimeout(async () => {
      await reloadData()
      if (gen === pollGen) tick()
    }, 2000)
  }
  tick()
}

const stopTimer = () => {
  pollGen++
  if (timerId) {
    clearTimeout(timerId)
    timerId = null
  }
}

onMounted(async () => {
  loading.value = true
  await reloadData()
  loading.value = false
  startTimer()
})

onBeforeUnmount(() => {
  stopTimer()
})

const percentOf = (u?: Usage): number => {
  if (!u || !u.total) return 0
  return Math.max(0, Math.min(100, Math.ceil(u.current * 100 / u.total)))
}

const BYTE_UNITS = [1024 ** 0, 1024, 1024 ** 2, 1024 ** 3, 1024 ** 4, 1024 ** 5]
const UNIT_NAMES = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']

// The volume cards write their pair the way the design does: both figures in
// one unit (the larger figure's), named once at the end, as "1/2 GB".
const pairText = (current?: number, total?: number): string => {
  const big = Math.max(current ?? 0, total ?? 0)
  let u = 0
  while (u < BYTE_UNITS.length - 1 && big >= BYTE_UNITS[u + 1]) u++
  const figure = (v: number): string => {
    const n = v / BYTE_UNITS[u]
    if (n >= 10) return String(Math.round(n))
    const fixed = n.toFixed(1)
    return fixed.endsWith('.0') ? fixed.slice(0, -2) : fixed
  }
  return `${figure(current ?? 0)}/${figure(total ?? 0)} ${UNIT_NAMES[u]}`
}

const cpuPct = computed((): number => Math.max(0, Math.min(100, Math.ceil(tilesData.value.cpu ?? 0))))
const memPct = computed((): number => percentOf(tilesData.value.mem))
const dskPct = computed((): number => percentOf(tilesData.value.dsk))
const swpPct = computed((): number => percentOf(tilesData.value.swp))

const cpuStateKey = computed((): 'light' | 'balanced' | 'heavy' => {
  if (cpuPct.value < 15) return 'light'
  if (cpuPct.value > 70) return 'heavy'
  return 'balanced'
})
const cpuHint = computed((): string => {
  const cores = i18n.global.t('main.kpi.cores', { count: tilesData.value.sys?.cpuCount ?? '-' })
  return cores + ' • ' + i18n.global.t('main.kpi.cpuLoad.' + cpuStateKey.value)
})

const memPairText = computed(() => pairText(tilesData.value.mem?.current, tilesData.value.mem?.total))
const dskPairText = computed(() => pairText(tilesData.value.dsk?.current, tilesData.value.dsk?.total))
const swpPairText = computed(() => pairText(tilesData.value.swp?.current, tilesData.value.swp?.total))
const swpHasSpace = computed((): boolean => (tilesData.value.swp?.total ?? 0) > 0)

const lastOf = (list: number[]): number => list.length > 0 ? list[list.length - 1] : 0
const netDownText = computed((): string => {
  const v = lastOf(history.netDown)
  return v > 0 ? HumanReadable.sizeFormat(v, 1, true) : '-'
})
const netUpText = computed((): string => {
  const v = lastOf(history.netUp)
  return v > 0 ? HumanReadable.sizeFormat(v, 1, true) : '-'
})
const pktRateText = computed((): string => {
  const total = lastOf(history.pktDown) + lastOf(history.pktUp)
  return total > 0 ? HumanReadable.packetFormat(total, 1, true) + '/s' : '-'
})
const dioRateText = computed((): string => {
  const total = lastOf(history.dioRead) + lastOf(history.dioWrite)
  return total > 0 ? HumanReadable.sizeFormat(total, 1, true) + '/s' : '-'
})

const sizeTick = (v: number): string => v <= 0 ? '0' : HumanReadable.sizeFormat(v, 0, true)
const packetTick = (v: number): string => v <= 0 ? '0' : HumanReadable.packetFormat(v, 0, true)
const percentTick = (v: number): string => Math.round(v) + '%'

const netSeries = computed((): SparkSeries[] => [
  { data: history.netDown, color: 'var(--sui-primary)', fill: true },
  { data: history.netUp, color: '#60A5FA', fill: true },
])
const pktTotal = computed((): number[] => history.pktDown.map((v, i) => v + (history.pktUp[i] ?? 0)))
const pktSeries = computed((): SparkSeries[] => [
  { data: pktTotal.value, color: 'var(--sui-primary)', fill: true },
])
const cpuSeries = computed((): SparkSeries[] => [
  { data: history.cpu, color: 'var(--sui-primary)', fill: true },
])
const memSeries = computed((): SparkSeries[] => [
  { data: history.mem, color: 'var(--sui-secondary)', fill: true },
])
const dioTotal = computed((): number[] => history.dioRead.map((v, i) => v + (history.dioWrite[i] ?? 0)))
const dioSeries = computed((): SparkSeries[] => [
  { data: dioTotal.value, color: '#60A5FA', fill: true },
])

const restartSingbox = async () => {
  loading.value = true
  await HttpUtils.post('api/restartSb', {})
  loading.value = false
}
</script>
