<template>
  <div class="flex flex-col gap-1">
    <span v-if="label" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ label }}</span>
    <div class="min-h-[34px] flex flex-wrap items-center gap-1.5 px-2.5 py-1 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface focus-within:ring-2 focus-within:ring-light-primary dark:focus-within:ring-dark-primary">
      <span
        v-for="(chip, index) in modelValue"
        :key="String(chip) + index"
        class="inline-flex items-center gap-1 ps-2.5 pe-1 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-mono-sm"
        dir="ltr"
      >
        <span class="break-all">{{ chip }}</span>
        <button
          type="button"
          :aria-label="$t('actions.del') + ' ' + chip"
          :title="$t('actions.del')"
          class="inline-flex items-center justify-center rounded-full text-light-on-primary-container dark:text-dark-on-primary-container hover:bg-light-primary dark:hover:bg-dark-primary hover:text-light-on-primary dark:hover:text-dark-on-primary transition-colors cursor-pointer"
          @click="remove(index)"
        >
          <span class="material-symbols-outlined text-[14px]" aria-hidden="true">close</span>
        </button>
      </span>
      <input
        v-model="draft"
        type="text"
        dir="ltr"
        :placeholder="placeholder"
        class="flex-1 min-w-[120px] h-6 bg-transparent border-0 outline-none px-1 text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm focus:outline-none"
        @keydown="onKeydown"
        @blur="commit"
      >
    </div>
    <span v-if="hint" class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ hint }}</span>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const props = withDefaults(defineProps<{
  modelValue: string[]
  label?: string
  hint?: string
  placeholder?: string
}>(), {
  label: '',
  hint: '',
  placeholder: '',
})

const emit = defineEmits<{ 'update:modelValue': [value: string[]] }>()

const draft = ref('')

function commit() {
  const text = draft.value.trim()
  if (text.length === 0) return
  const parts = text.split(',').map(s => s.trim()).filter(s => s.length > 0)
  const next = [...props.modelValue]
  for (const part of parts) {
    if (!next.includes(part)) next.push(part)
  }
  draft.value = ''
  emit('update:modelValue', next)
}

function remove(index: number) {
  const next = [...props.modelValue]
  next.splice(index, 1)
  emit('update:modelValue', next)
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' || e.key === ',') {
    e.preventDefault()
    commit()
  }
}
</script>
