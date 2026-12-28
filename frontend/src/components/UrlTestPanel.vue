<template>
  <section
    v-if="enabled"
    :aria-label="$t('urlTest.custom')"
    class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex flex-col sm:flex-row items-stretch sm:items-center gap-2"
  >
    <label for="custom-test-url-input" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('urlTest.label') }}</label>
    <div class="flex-1 flex flex-col gap-1 min-w-0">
      <input
        id="custom-test-url-input"
        v-model.trim="url"
        type="url"
        dir="ltr"
        :aria-label="$t('urlTest.url')"
        placeholder="https://www.gstatic.com/generate_204"
        class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        :class="url != '' && !valid ? 'border-light-error dark:border-dark-error' : ''"
      >
      <span v-if="url != '' && !valid" class="font-body text-body-sm text-light-error dark:text-dark-error">{{ $t('urlTest.invalid') }}</span>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useUrlTestTarget } from '@/composables/useUrlTestTarget'

const { enabled, url, valid } = useUrlTestTarget()
</script>
