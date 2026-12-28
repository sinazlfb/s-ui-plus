<template>
  <div class="inline-flex items-center gap-2 px-2.5 py-1.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low">
    <button
      type="button"
      role="switch"
      :aria-checked="enabled"
      :aria-label="$t('urlTest.custom')"
      class="relative inline-flex h-4 w-8 shrink-0 items-center rounded-full p-0.5 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary cursor-pointer"
      :class="enabled ? 'bg-light-primary dark:bg-dark-primary' : 'bg-light-outline dark:bg-dark-outline'"
      @click="enabled = !enabled"
    >
      <span
        class="inline-block h-3 w-3 rounded-full bg-light-surface dark:bg-dark-on-surface transform transition-transform duration-state-change"
        :class="enabled ? 'ltr:translate-x-4 rtl:-translate-x-4' : 'translate-x-0'"
      />
    </button>
    <span
      class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface select-none cursor-pointer"
      @click="enabled = !enabled"
    >{{ $t('urlTest.custom') }}</span>
  </div>
</template>

<script setup lang="ts">
import { useUrlTestTarget } from '@/composables/useUrlTestTarget'

const { enabled } = useUrlTestTarget()
</script>
