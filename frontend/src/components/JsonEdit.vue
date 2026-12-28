<template>
  <button
    type="button"
    class="inline-flex items-center gap-1 px-2 py-1 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary font-label text-label-sm transition-colors cursor-pointer"
    @click="open"
  >
    <span class="material-symbols-outlined text-[14px]" aria-hidden="true">code</span>
    <span>JSON</span>
  </button>
  <Editor
    v-model="visible"
    :data="text"
    :visible="visible"
    :title="$t('editor') + ' - JSON'"
    @close="visible = false"
    @save="save"
  />
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { push } from 'notivue'
import Editor from './Editor.vue'
import { i18n } from '@/locales'

type Fields = Record<string, unknown>

// For the sing-box options a form has no input for. It edits what the form
// holds, and hands the result back to it: nothing is saved until the form is.
const props = defineProps<{
  // What the form would save now.
  source: () => object
  // The type picks the form and its defaults, so it is changed there.
  lockType?: boolean
}>()

const emit = defineEmits<{ apply: [data: Fields] }>()

// These identify the row in the panel; they are neither shown nor taken over.
const panelKeys = ['id', 'stamp']

const visible = ref(false)
const text = ref('')
let current: Fields = {}

const open = () => {
  current = JSON.parse(JSON.stringify(props.source()))
  const shown = Object.fromEntries(Object.entries(current).filter(([key]) => !panelKeys.includes(key)))
  text.value = JSON.stringify(shown, null, 2)
  visible.value = true
}

const refuse = (reason: string) => push.error({
  message: i18n.global.t('failed') + ': ' + i18n.global.t(reason),
  duration: 5000,
})

const save = (content: string) => {
  let data: Fields
  try {
    data = JSON.parse(content)
  } catch {
    refuse('error.invalidData')
    return
  }
  if (typeof data != 'object' || data === null || Array.isArray(data)) {
    refuse('error.invalidData')
    return
  }
  if (props.lockType && data.type !== current.type) {
    refuse('error.typeLocked')
    return
  }
  for (const key of panelKeys) {
    if (key in current) data[key] = current[key]
    else delete data[key]
  }
  emit('apply', data)
  visible.value = false
}
</script>
