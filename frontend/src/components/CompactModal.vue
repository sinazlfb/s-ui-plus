<template>
  <div
    v-if="visible"
    role="dialog"
    aria-modal="true"
    :aria-labelledby="titleId"
    class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-4 bg-light-on-background/45 dark:bg-dark-background/75 backdrop-blur-xs"
    @click.self="$emit('close')"
  >
    <div class="w-full max-h-[92vh] sm:max-h-[90vh] rounded-t-2xl sm:rounded-2xl sheet-animate bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2 shadow-xl overflow-hidden" :class="widthClass">
      <div class="w-10 h-1 rounded-full bg-light-outline-variant dark:bg-dark-outline-variant mx-auto mb-0.5 shrink-0 sm:hidden" />

      <!-- Compact modal header -->
      <header class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-light-outline-variant dark:border-dark-outline-variant shrink-0">
        <div class="flex items-center gap-2 min-w-0">
          <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
            <span class="material-symbols-outlined text-[17px]" aria-hidden="true">{{ icon }}</span>
          </div>
          <h2 :id="titleId" class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">
            <slot name="title">{{ title }}</slot>
          </h2>
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            :aria-label="$t('docs')"
            :title="$t('docs')"
            class="w-6 h-6 shrink-0 rounded-full text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">info</span>
          </a>
          <slot name="title-extra" />
        </div>

        <div class="flex items-center gap-2">
          <slot name="header-actions" />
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
        <slot />
      </div>

      <!-- Compact footer -->
      <footer v-if="$slots.footer || summary" class="pt-2 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-between gap-2 shrink-0">
        <div class="flex flex-wrap items-center gap-2">
          <slot name="footer" />
        </div>
        <span
          v-if="summary"
          id="modal-summary-pill"
          class="px-2.5 py-1 rounded-full bg-light-surface-container dark:bg-dark-surface-container border border-light-outline-variant dark:border-dark-outline-variant font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant tabular-nums truncate"
          dir="ltr"
          data-digits="latin"
        >{{ summary }}</span>
      </footer>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  visible: boolean
  icon?: string
  title?: string
  titleId?: string
  docUrl?: string
  width?: 'md' | 'lg' | 'xl' | '2xl' | '3xl'
  summary?: string
}>(), {
  icon: 'edit',
  title: '',
  titleId: 'compact-modal-title',
  docUrl: '',
  width: '3xl',
  summary: '',
})

defineEmits<{ close: [] }>()

const widths: Record<string, string> = {
  md: 'max-w-md',
  lg: 'max-w-lg',
  xl: 'max-w-xl',
  '2xl': 'max-w-2xl',
  '3xl': 'max-w-3xl',
}
const widthClass = computed((): string => widths[props.width] ?? 'max-w-3xl')
</script>
