<template>
  <div
    v-if="visible"
    role="dialog"
    aria-modal="true"
    :aria-label="ariaLabel"
    class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
    @click.self="$emit('close')"
  >
    <div class="w-full max-h-[90vh] rounded-t-2xl sm:rounded-2xl sheet-animate bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant flex flex-col overflow-hidden" :class="widthClass">
      <div class="w-10 h-1 rounded-full bg-light-outline-variant dark:bg-dark-outline-variant mx-auto mt-2.5 mb-1 shrink-0 sm:hidden" />

      <header class="sui-modal-header shrink-0 px-gutter-lg py-4 border-b border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-between gap-gutter-md">
        <div class="flex items-center gap-2.5 min-w-0">
          <span class="material-symbols-outlined text-[20px] text-light-primary dark:text-dark-primary shrink-0" aria-hidden="true">{{ icon }}</span>
          <h2 class="font-headline text-headline-md text-light-on-surface dark:text-dark-on-surface truncate">
            <slot name="title">{{ title }}</slot>
          </h2>
        </div>
        <div class="flex items-center gap-2 shrink-0">
          <slot name="actions" />
          <button
            v-if="closable"
            type="button"
            :aria-label="$t('actions.close')"
            class="inline-flex items-center justify-center w-8 h-8 rounded-full text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer"
            @click="$emit('close')"
          >
            <span class="material-symbols-outlined text-[18px]" aria-hidden="true">close</span>
          </button>
        </div>
      </header>

      <div class="sui-modal-body p-gutter-lg overflow-y-auto flex-1 flex flex-col gap-gutter-md">
        <slot />
      </div>

      <footer
        v-if="$slots.footer"
        class="sui-modal-footer shrink-0 px-gutter-lg py-3 border-t border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low flex items-center justify-end gap-gutter-sm"
      >
        <slot name="footer" />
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
  width?: 'sm' | 'md' | 'lg' | 'xl' | '2xl' | '3xl' | '4xl' | '5xl'
  closable?: boolean
}>(), {
  icon: 'edit',
  title: '',
  width: '2xl',
  closable: true,
})

defineEmits<{ close: [] }>()

const widths: Record<string, string> = {
  sm: 'max-w-sm',
  md: 'max-w-md',
  lg: 'max-w-lg',
  xl: 'max-w-xl',
  '2xl': 'max-w-2xl',
  '3xl': 'max-w-3xl',
  '4xl': 'max-w-4xl',
  '5xl': 'max-w-5xl',
}
const widthClass = computed((): string => widths[props.width] ?? 'max-w-2xl')

const ariaLabel = computed((): string | undefined => typeof props.title === 'string' && props.title.length > 0 ? props.title : undefined)
</script>
