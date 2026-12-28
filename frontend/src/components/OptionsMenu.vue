<template>
  <button
    type="button"
    :aria-label="label"
    class="inline-flex items-center gap-1 px-2 py-1 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary font-label text-label-sm transition-colors cursor-pointer"
    @click="menu = true"
  >
    <span class="material-symbols-outlined text-[14px]" aria-hidden="true">tune</span>
    <span>{{ label }}</span>
  </button>
  <ModalShell
    :visible="menu"
    icon="tune"
    :title="label"
    width="xl"
    @close="menu = false"
  >
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <div
        v-for="option in options"
        :key="option.label"
        role="switch"
        tabindex="0"
        :aria-checked="option.on"
        :aria-label="option.label"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="option.set(!option.on)"
        @keydown.enter.prevent="option.set(!option.on)"
        @keydown.space.prevent="option.set(!option.on)"
      >
        <span class="min-w-0 font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ option.label }}</span>
        <ToggleSwitch :model-value="option.on" :label="option.label" @update:model-value="option.set($event)" />
      </div>
    </div>
    <template #footer>
      <button
        type="button"
        class="inline-flex items-center justify-center px-4 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary font-label text-label-lg hover:opacity-90 transition-opacity cursor-pointer"
        @click="menu = false"
      >
        <span class="font-label text-label-lg">{{ $t('actions.close') }}</span>
      </button>
    </template>
  </ModalShell>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import ModalShell from './ModalShell.vue'
import ToggleSwitch from './ToggleSwitch.vue'
import type { FormOption } from '@/plugins/formOptions'

defineProps<{
  label: string
  options: FormOption[]
}>()

const menu = ref(false)
</script>
