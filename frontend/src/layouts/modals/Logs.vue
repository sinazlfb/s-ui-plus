<template>
  <ModalShell
    :visible="model.visible"
    icon="description"
    width="5xl"
    @close="model.visible = false"
  >
    <template #title>
      {{ $t('basic.log.title') }}
    </template>

    <div class="grid grid-cols-1 sm:grid-cols-3 gap-gutter-md items-end">
      <label class="flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.log.level') }}</span>
        <select
          :value="logLevel"
          class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @change="setLevel(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="l in logLevels" :key="l.value" :value="l.value">{{ l.title }}</option>
        </select>
      </label>
      <label class="flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('count') }}</span>
        <select
          :value="logCount"
          class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm tabular-nums px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @change="setCount(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="n in logCounts" :key="n" :value="n">{{ n }}</option>
        </select>
      </label>
      <div class="flex items-center sm:justify-start">
        <button
          type="button"
          :aria-label="$t('actions.update')"
          :title="$t('actions.update')"
          :disabled="loading"
          class="inline-flex items-center justify-center w-10 h-[38px] rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-primary dark:text-dark-primary hover:border-light-primary dark:hover:border-dark-primary transition-colors cursor-pointer disabled:opacity-50"
          @click="loadData"
        >
          <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
          <span v-else class="material-symbols-outlined text-[18px]" aria-hidden="true">refresh</span>
        </button>
      </div>
    </div>

    <!-- Text, not v-html. These are sing-box log lines, and they quote
         values that come from whoever connected: a hostname, an SNI, a
         URL. Rendering them as markup let anyone who could reach a proxy
         port put script into the operator's browser. -->
    <div class="rounded-xl border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low overflow-auto max-h-[55vh]" dir="ltr">
      <pre class="log-lines">{{ lines.join('\n') }}</pre>
    </div>
  </ModalShell>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import ModalShell from '@/components/ModalShell.vue'
import HttpUtils from '@/plugins/httputil'

// The dialog handle the parent owns and this modal closes.
interface ModalControl {
  visible: boolean
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<ModalControl>('control', { required: true })

const props = defineProps<{
  visible: boolean
}>()

const loading = ref(false)
const lines = ref<string[]>([])
const logLevel = ref('info')
const logLevels = [
  { title: 'DEBUG', value: 'debug' },
  { title: 'INFO', value: 'info' },
  { title: 'WARNING', value: 'warning' },
  { title: 'ERROR', value: 'err' },
]
const logCount = ref(10)
const logCounts = [10, 20, 30, 50, 100]

watch(() => props.visible, (v) => {
  lines.value = []
  logLevel.value = 'info'
  logCount.value = 10
  if (v) {
    loadData()
  }
})

function setLevel(v: string) {
  logLevel.value = v
  loadData()
}

function setCount(v: string) {
  logCount.value = Number(v)
  loadData()
}

async function loadData() {
  loading.value = true
  const data = await HttpUtils.get<string[]>('api/logs',{ c: logCount.value, l: logLevel.value })
  if (data.success) {
    lines.value = data.obj?? []
  }
  loading.value = false
}
</script>

<style scoped>
.log-lines {
  margin: 0;
  padding: 12px;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font-family: 'Source Code Pro', 'Vazirmatn', monospace;
  font-size: 12px;
  line-height: 18px;
  color: var(--sui-on-surface);
}
</style>
