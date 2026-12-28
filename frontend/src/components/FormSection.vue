<template>
  <section class="shrink-0 rounded-xl border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low p-2.5 flex flex-col gap-2">
    <div
      v-if="title || $slots.actions"
      class="flex items-center justify-between gap-2 pb-1.5 border-b border-light-outline-variant dark:border-dark-outline-variant"
    >
      <div class="flex items-center gap-1.5 min-w-0">
        <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary shrink-0" aria-hidden="true">{{ icon }}</span>
        <div class="flex flex-col min-w-0">
          <h3 class="font-headline text-label-lg text-light-on-surface dark:text-dark-on-surface" :dir="ltr ? 'ltr' : undefined" :data-digits="ltr ? 'latin' : undefined">{{ title }}</h3>
          <span v-if="subtitle" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ subtitle }}</span>
        </div>
      </div>
      <slot name="actions" />
    </div>
    <slot />
  </section>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
  icon?: string
  title?: string
  subtitle?: string
  // Protocol names are written in Latin, so they keep their left-to-right shape.
  ltr?: boolean
}>(), {
  icon: 'tune',
  title: '',
  subtitle: '',
  ltr: false,
})
</script>
