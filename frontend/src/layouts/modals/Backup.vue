<template>
  <ModalShell
    :visible="model.visible"
    icon="backup"
    width="xl"
    @close="model.visible = false"
  >
    <template #title>
      {{ $t('main.backup.title') }}
    </template>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-gutter-sm">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="exclude.includes('stats')"
        :aria-label="$t('main.backup.exclStats')"
        class="h-10 flex items-center justify-between gap-2 px-3 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low cursor-pointer"
        @click="setExclude('stats', !exclude.includes('stats'))"
        @keydown.enter.prevent="setExclude('stats', !exclude.includes('stats'))"
        @keydown.space.prevent="setExclude('stats', !exclude.includes('stats'))"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('main.backup.exclStats') }}</span>
        <ToggleSwitch :model-value="exclude.includes('stats')" :label="$t('main.backup.exclStats')" @update:model-value="setExclude('stats', $event)" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="exclude.includes('changes')"
        :aria-label="$t('main.backup.exclChanges')"
        class="h-10 flex items-center justify-between gap-2 px-3 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low cursor-pointer"
        @click="setExclude('changes', !exclude.includes('changes'))"
        @keydown.enter.prevent="setExclude('changes', !exclude.includes('changes'))"
        @keydown.space.prevent="setExclude('changes', !exclude.includes('changes'))"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('main.backup.exclChanges') }}</span>
        <ToggleSwitch :model-value="exclude.includes('changes')" :label="$t('main.backup.exclChanges')" @update:model-value="setExclude('changes', $event)" />
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-gutter-sm">
      <button
        type="button"
        class="inline-flex items-center justify-center gap-2 px-gutter-lg py-2 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer sui-btn"
        @click="backup()"
      >
        <span class="material-symbols-outlined text-[18px]" aria-hidden="true">download</span>
        <span class="font-label text-label-lg">{{ $t('main.backup.backup') }}</span>
      </button>
      <button
        type="button"
        :disabled="restoreState === 'uploading' || restoreState === 'restarting'"
        class="inline-flex items-center justify-center gap-2 px-gutter-lg py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed sui-btn"
        @click="restore()"
      >
        <span class="material-symbols-outlined text-[18px]" aria-hidden="true">upload</span>
        <span class="font-label text-label-lg">{{ $t('main.backup.restore') }}</span>
      </button>
      <button
        type="button"
        class="inline-flex items-center justify-center gap-2 px-gutter-lg py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer sui-btn"
        @click="config()"
      >
        <span class="material-symbols-outlined text-[18px]" aria-hidden="true">description</span>
        <span class="font-label text-label-lg">{{ $t('main.backup.sbConfig') }}</span>
      </button>
    </div>

    <section
      v-if="nodes.length > 0"
      :aria-label="$t('main.backup.nodesTitle')"
      class="rounded-xl border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low p-2.5 flex flex-col gap-2"
    >
      <header class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-2 min-w-0">
          <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">hub</span>
          </div>
          <div class="flex flex-col min-w-0">
            <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">{{ $t('main.backup.nodesTitle') }}</h3>
            <p class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('main.backup.nodesHint') }}</p>
          </div>
        </div>
        <button
          type="button"
          :disabled="nodeBusy !== null"
          class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed shrink-0 sui-btn"
          @click="downloadAllNodes()"
        >
          <svg v-if="nodeBusy === 'all'" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
          <span v-else class="material-symbols-outlined text-[16px]" aria-hidden="true">folder_zip</span>
          <span class="font-label text-label-lg">{{ $t('main.backup.downloadAll') }}</span>
        </button>
      </header>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
        <div
          v-for="node in nodes"
          :key="node.id"
          :data-node-backup="node.name"
          class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60"
        >
          <div class="flex items-center gap-1.5 min-w-0">
            <span class="w-1.5 h-1.5 rounded-full bg-light-success dark:bg-dark-success shrink-0" aria-hidden="true"></span>
            <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr" data-digits="latin">{{ node.name }}</span>
          </div>
          <div class="flex items-center gap-1 shrink-0">
            <button
              type="button"
              :aria-label="$t('main.backup.nodeRestoreTitle') + ' ' + node.name"
              :title="$t('main.backup.nodeRestoreTitle')"
              :disabled="nodeBusy !== null || nodeRestoring"
              class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft disabled:opacity-50 disabled:cursor-not-allowed"
              @click="openNodeRestore(node)"
            >
              <span class="material-symbols-outlined" aria-hidden="true">settings_backup_restore</span>
            </button>
            <button
              type="button"
              :aria-label="$t('main.backup.nodeBackup') + ' ' + node.name"
              :title="$t('main.backup.nodeBackup')"
              :disabled="nodeBusy !== null || nodeRestoring"
              class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft disabled:opacity-50 disabled:cursor-not-allowed"
              @click="downloadNode(node)"
            >
              <svg v-if="nodeBusy === 'node-' + node.id" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
              <span v-else class="material-symbols-outlined" aria-hidden="true">download</span>
            </button>
          </div>
        </div>
      </div>
    </section>

    <div
      v-if="nodeRestoreStatus"
      role="status"
      class="rounded-xl border px-3 py-2 font-body text-body-sm"
      :class="nodeRestoreStatus.ok
        ? 'border-light-success-container dark:border-dark-success-container bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container'
        : 'border-light-warning-container dark:border-dark-warning-container bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container'"
    >
      {{ nodeRestoreStatus.message }}
    </div>

    <template v-if="restoreState !== 'idle'">
      <div v-if="restoreState === 'uploading' || restoreState === 'restarting'" class="flex flex-col gap-2">
        <div class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">
          {{ $t(restoreState === 'uploading' ? 'main.backup.uploading' : 'main.backup.restarting') }}
        </div>
        <v-progress-linear indeterminate color="primary" />
      </div>
      <v-alert
        v-else-if="restoreState === 'timeout'"
        type="error"
        variant="tonal"
        density="compact"
        :text="$t('main.backup.notBack')"
      />
      <template v-else>
        <v-alert
          type="success"
          variant="tonal"
          density="compact"
          :text="$t('main.backup.restored')"
        />
        <v-alert
          v-if="tlsCleared.length > 0"
          type="warning"
          variant="tonal"
          density="compact"
          :text="$t('main.backup.tlsCleared', { servers: tlsCleared.join(', ') })"
        />
        <v-alert
          v-if="panelMoved"
          type="info"
          variant="tonal"
          density="compact"
          :text="$t('main.backup.moved', { url: panelTarget })"
        />
      </template>
      <a
        v-if="restoreState === 'ready' || restoreState === 'timeout'"
        :href="panelTarget"
        class="inline-flex items-center justify-center gap-2 px-gutter-lg py-2 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer self-start"
      >
        <span class="material-symbols-outlined text-[18px]" aria-hidden="true">open_in_new</span>
        <span class="font-label text-label-lg">{{ $t('main.backup.openPanel') }}</span>
      </a>
    </template>

    <div
      v-if="nodeRestoreForm.visible"
      data-node-restore-dialog
      role="dialog"
      aria-modal="true"
      :aria-label="$t('main.backup.nodeRestoreTitle') + ' ' + nodeRestoreForm.nodeName"
      class="fixed inset-0 z-[60] flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
      @click.self="closeNodeRestore()"
    >
      <div class="w-full sm:max-w-lg max-h-[90vh] overflow-y-auto rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-sm shadow-xl">
        <header class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2 min-w-0">
            <div class="w-8 h-8 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
              <span class="material-symbols-outlined text-[18px]" aria-hidden="true">settings_backup_restore</span>
            </div>
            <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">{{ $t('main.backup.nodeRestoreTitle') }} — {{ nodeRestoreForm.nodeName }}</h3>
          </div>
          <button
            type="button"
            :aria-label="$t('actions.close')"
            :disabled="nodeRestoring"
            class="inline-flex items-center justify-center w-8 h-8 rounded-full text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
            @click="closeNodeRestore()"
          >
            <span class="material-symbols-outlined text-[18px]" aria-hidden="true">close</span>
          </button>
        </header>

        <p class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('main.backup.nodeRestoreWarning') }}</p>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
          <label for="node-restore-scheme" class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.scheme') }}</span>
            <select
              id="node-restore-scheme"
              v-model="nodeRestoreForm.scheme"
              dir="ltr"
              data-digits="latin"
              :disabled="nodeRestoring"
              class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary disabled:opacity-60"
            >
              <option value="https">https</option>
              <option value="http">http</option>
            </select>
          </label>
          <label for="node-restore-port" class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.port') }}</span>
            <input
              id="node-restore-port"
              v-model.number="nodeRestoreForm.port"
              type="number"
              dir="ltr"
              min="1"
              max="65535"
              :disabled="nodeRestoring"
              class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary disabled:opacity-60"
            >
          </label>
          <label for="node-restore-address" class="sm:col-span-2 flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.address') }}</span>
            <input
              id="node-restore-address"
              v-model.trim="nodeRestoreForm.address"
              type="text"
              dir="ltr"
              :disabled="nodeRestoring"
              class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary disabled:opacity-60"
            >
          </label>
          <label for="node-restore-basepath" class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.basePath') }}</span>
            <input
              id="node-restore-basepath"
              v-model.trim="nodeRestoreForm.basePath"
              type="text"
              dir="ltr"
              :disabled="nodeRestoring"
              class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary disabled:opacity-60"
            >
          </label>
          <label for="node-restore-token" class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.token') }}</span>
            <div class="flex items-center gap-1">
              <input
                id="node-restore-token"
                v-model.trim="nodeRestoreForm.token"
                :type="nodeRestoreForm.showToken ? 'text' : 'password'"
                dir="ltr"
                autocomplete="off"
                :disabled="nodeRestoring"
                class="w-full min-w-0 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary disabled:opacity-60"
              >
              <button
                type="button"
                :aria-label="$t('node.token')"
                :title="$t('node.token')"
                :disabled="nodeRestoring"
                class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft shrink-0 disabled:opacity-50"
                @click="nodeRestoreForm.showToken = !nodeRestoreForm.showToken"
              >
                <span class="material-symbols-outlined" aria-hidden="true">{{ nodeRestoreForm.showToken ? 'visibility_off' : 'visibility' }}</span>
              </button>
            </div>
          </label>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
          <label class="inline-flex items-center gap-2 min-h-[32px] px-2 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer">
            <input
              type="checkbox"
              class="sui-checkbox"
              :checked="nodeRestoreForm.allowPrivate"
              :disabled="nodeRestoring"
              @change="nodeRestoreForm.allowPrivate = ($event.target as HTMLInputElement).checked"
            >
            <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('node.allowPrivate') }}</span>
          </label>
          <label v-if="restoreAddressChanged" class="inline-flex items-center gap-2 min-h-[32px] px-2 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer">
            <input
              type="checkbox"
              class="sui-checkbox"
              :checked="nodeRestoreForm.updateAddress"
              :disabled="nodeRestoring"
              @change="nodeRestoreForm.updateAddress = ($event.target as HTMLInputElement).checked"
            >
            <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('main.backup.nodeRestoreUpdateAddress') }}</span>
          </label>
        </div>

        <div class="flex items-center gap-2 min-w-0">
          <input
            ref="restoreFileInput"
            type="file"
            accept=".db"
            class="hidden"
            :disabled="nodeRestoring"
            @change="onRestoreFilePicked"
          >
          <button
            type="button"
            :disabled="nodeRestoring"
            class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed shrink-0 sui-btn"
            @click="chooseRestoreFile()"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">folder_open</span>
            <span class="font-label text-label-sm">{{ $t('main.backup.nodeRestoreChoose') }}</span>
          </button>
          <span class="font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate" dir="ltr" data-digits="latin">{{ nodeRestoreForm.fileName || '-' }}</span>
        </div>

        <div v-if="nodeRestoring" class="flex items-center gap-2 font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">
          <svg class="w-4 h-4 animate-spin shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
          <span>{{ $t('main.backup.nodeRestoreRestoring') }}</span>
        </div>

        <footer class="flex items-center justify-end gap-2 pt-1">
          <button
            type="button"
            :disabled="nodeRestoring"
            class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed sui-btn"
            @click="closeNodeRestore()"
          >
            {{ $t('actions.cancel') }}
          </button>
          <button
            type="button"
            data-node-restore-submit
            :disabled="!nodeRestoreForm.file || nodeRestoring"
            class="inline-flex items-center justify-center gap-1.5 px-4 py-2 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed sui-btn"
            @click="submitNodeRestore()"
          >
            <svg v-if="nodeRestoring" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
            <span v-else class="material-symbols-outlined text-[16px]" aria-hidden="true">settings_backup_restore</span>
            <span class="font-label text-label-lg">{{ $t('main.backup.nodeRestoreSubmit') }}</span>
          </button>
        </footer>
      </div>
    </div>
  </ModalShell>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { push } from 'notivue'
import ModalShell from '@/components/ModalShell.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import HttpUtils from '@/plugins/httputil'
import Data from '@/store/modules/data'
import type { Node, NodeRestoreResult } from '@/types/nodes'
import { i18n } from '@/locales'
import { panelURL, waitForPanel, type ImportResult } from '@/plugins/panelRestart'
import { downloadFromPanel, type DownloadResult } from '@/plugins/nodeBackup'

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

const exclude = ref<string[]>(["stats", "changes"])
const nodes = computed((): Node[] => (Data().nodes ?? []).filter(node => node.enable !== false))
const nodeBusy = ref<string | null>(null)

interface NodeRestoreForm {
  visible: boolean
  nodeId: number
  nodeName: string
  oldAddress: string
  scheme: string
  address: string
  port: number
  basePath: string
  token: string
  allowPrivate: boolean
  updateAddress: boolean
  file: File | null
  fileName: string
  showToken: boolean
}

const nodeRestoreForm = ref<NodeRestoreForm>({
  visible: false,
  nodeId: 0,
  nodeName: '',
  oldAddress: '',
  scheme: 'https',
  address: '',
  port: 2095,
  basePath: '/app/',
  token: '',
  allowPrivate: false,
  updateAddress: true,
  file: null,
  fileName: '',
  showToken: false,
})
const nodeRestoring = ref(false)
const nodeRestoreStatus = ref<{ ok: boolean, message: string } | null>(null)
const restoreFileInput = ref<HTMLInputElement | null>(null)
const restoreAddressChanged = computed((): boolean =>
  nodeRestoreForm.value.address.trim().toLowerCase() !== nodeRestoreForm.value.oldAddress.trim().toLowerCase(),
)

function openNodeRestore(node: Node) {
  nodeRestoreStatus.value = null
  nodeRestoreForm.value = {
    visible: true,
    nodeId: node.id,
    nodeName: node.name,
    oldAddress: node.address,
    scheme: node.scheme || 'https',
    address: node.address,
    port: node.port,
    basePath: node.basePath,
    token: node.token,
    allowPrivate: node.allowPrivate,
    updateAddress: true,
    file: null,
    fileName: '',
    showToken: false,
  }
}

function closeNodeRestore() {
  if (nodeRestoring.value) return
  nodeRestoreForm.value.visible = false
}

function chooseRestoreFile() {
  if (nodeRestoring.value) return
  restoreFileInput.value?.click()
}

function onRestoreFilePicked(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files && input.files[0] ? input.files[0] : null
  nodeRestoreForm.value.file = file
  nodeRestoreForm.value.fileName = file?.name ?? ''
}

async function submitNodeRestore() {
  const form = nodeRestoreForm.value
  if (nodeRestoring.value || !form.file) return
  nodeRestoring.value = true
  const data = new FormData()
  data.append('node', String(form.nodeId))
  data.append('scheme', form.scheme)
  data.append('address', form.address.trim())
  data.append('port', String(form.port))
  data.append('basePath', form.basePath)
  data.append('token', form.token.trim())
  data.append('allowPrivate', form.allowPrivate ? '1' : '0')
  data.append('updateAddress', form.updateAddress ? '1' : '0')
  data.append('db', form.file)
  let answer
  try {
    answer = await HttpUtils.post<NodeRestoreResult>('api/nodeRestore', data, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  } finally {
    nodeRestoring.value = false
  }
  if (!answer || !answer.success) return
  const result = answer.obj
  form.visible = false
  const updated = result?.node
  if (updated) {
    const at = Data().nodes.findIndex(node => node.id == updated.id)
    if (at >= 0) Data().nodes.splice(at, 1, updated)
  }
  await Data().loadData()
  const t = i18n.global.t
  if (result?.reachable === false) {
    nodeRestoreStatus.value = {
      ok: false,
      message: t('main.backup.nodeRestoreUnconfirmed', { name: form.nodeName, error: result.warning ?? '' }),
    }
  } else if (result?.clearedTls?.length) {
    const cleared = result.clearedTls
    const servers = [
      ...(cleared.includes('webCertFile') ? [t('setting.interface')] : []),
      ...(cleared.includes('subCertFile') ? [t('setting.sub')] : []),
    ].join(', ') || cleared.join(', ')
    nodeRestoreStatus.value = {
      ok: false,
      message: t('main.backup.nodeRestoreTlsCleared', { name: form.nodeName, servers }),
    }
  } else if (result?.panelMoved) {
    nodeRestoreStatus.value = { ok: true, message: t('main.backup.nodeRestoreMoved', { name: form.nodeName }) }
  } else {
    nodeRestoreStatus.value = { ok: true, message: t('main.backup.nodeRestoreDone', { name: form.nodeName }) }
  }
}

function setExclude(value: string, on: boolean) {
  const next = exclude.value.filter(v => v !== value)
  if (on) next.push(value)
  exclude.value = next
}

function backupParams(): Record<string, string> {
  const list = exclude.value.join(',')
  return list ? { exclude: list } : {}
}

function reportDownload(result: DownloadResult) {
  const t = i18n.global.t
  if (!result.ok) {
    push.error({ title: t('failed'), message: result.message ?? '' })
    return
  }
  if ((result.errors ?? 0) > 0) {
    push.error({ title: t('failed'), message: t('main.backup.nodeErrors', { count: result.errors }) })
  }
}

async function downloadNode(node: Node) {
  if (nodeBusy.value !== null) return
  nodeBusy.value = 'node-' + node.id
  try {
    const result = await downloadFromPanel('api/nodeBackup', { node: node.id, ...backupParams() }, `s-ui_${node.name}_backup.db`)
    reportDownload(result)
  } finally {
    nodeBusy.value = null
  }
}

async function downloadAllNodes() {
  if (nodeBusy.value !== null || nodes.value.length === 0) return
  nodeBusy.value = 'all'
  try {
    const result = await downloadFromPanel('api/nodeBackups', backupParams(), 's-ui_backup.zip')
    reportDownload(result)
  } finally {
    nodeBusy.value = null
  }
}

type RestoreState = 'idle' | 'uploading' | 'restarting' | 'ready' | 'timeout'
const restoreState = ref<RestoreState>('idle')
// Where the panel answers after the restart: this page, or the address the
// backup's settings describe when they moved it.
const panelTarget = ref('')
const panelMoved = ref(false)
// The servers that lost HTTPS because the backup's certificate files are not
// usable here.
const tlsCleared = ref<string[]>([])

watch(() => props.visible, (v) => {
  if (v) {
    exclude.value = ["stats", "changes"]
    nodeRestoreStatus.value = null
    if (restoreState.value !== 'uploading' && restoreState.value !== 'restarting') {
      restoreState.value = 'idle'
    }
  } else {
    nodeRestoreForm.value.visible = false
  }
})

const sleep = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

function backup() {
  const excludeOption = exclude.value.length>0 ? '?exclude=' +exclude.value.join(',') : ''
  window.location.href = 'api/getdb' + excludeOption
}

function config() {
  window.location.href = 'api/singbox-config'
}

function restore() {
  const fileInput = document.createElement('input')
  fileInput.type = 'file'

  fileInput.addEventListener('change', async (event: Event) => {
    const inputElement = event.target as HTMLInputElement
    const dbFile = inputElement.files ? inputElement.files[0] : null

    if (dbFile) {
      const formData = new FormData()
      formData.append('db', dbFile)

      restoreState.value = 'uploading'
      const uploadMsg = await HttpUtils.post<ImportResult>('api/importdb', formData, {
          headers: {
              'Content-Type': 'multipart/form-data',
          },
      })
      if (!uploadMsg.success) {
        // HttpUtils has already shown the server's reason.
        restoreState.value = 'idle'
        return
      }
      await followRestart(uploadMsg.obj)
    }
  })

  fileInput.click()
}

async function followRestart(result: ImportResult | null) {
  const t = i18n.global.t
  const cleared = result?.clearedTls ?? []
  tlsCleared.value = [
    ...(cleared.includes('webCertFile') ? [t('setting.interface')] : []),
    ...(cleared.includes('subCertFile') ? [t('setting.sub')] : []),
  ]
  panelMoved.value = !!(result?.panelMoved && result.panel)
  panelTarget.value = panelMoved.value && result?.panel
    ? panelURL(result.panel, window.location.hostname)
    : window.location.href

  restoreState.value = 'restarting'
  // The server restarts three seconds after it answers; probing earlier would
  // only find the old process still up.
  await sleep(4000)
  if (new URL(panelTarget.value).origin === window.location.origin) {
    if (!await waitForPanel(panelTarget.value)) {
      restoreState.value = 'timeout'
      return
    }
  } else {
    // A new origin cannot be probed from this page, so give the restart time.
    await sleep(3000)
  }
  restoreState.value = 'ready'
  // Nothing to read: carry on to the panel, which asks for a login, since the
  // session secret came with the backup.
  if (!panelMoved.value && tlsCleared.value.length === 0) {
    window.location.replace(panelTarget.value)
  }
}
</script>
