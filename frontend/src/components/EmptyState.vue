<template>
  <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-dashed border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg py-10 flex flex-col items-center justify-center text-center gap-2">
    <div class="w-10 h-10 rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-center text-light-primary dark:text-dark-primary">
      <span class="material-symbols-outlined text-[20px]" aria-hidden="true">{{ icon }}</span>
    </div>
    <h2 v-if="title" class="font-title text-title-md text-light-on-surface dark:text-dark-on-surface">{{ title }}</h2>
    <p v-if="hint" class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant max-w-md">{{ hint }}</p>
    <slot />
  </article>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
  icon?: string
  title?: string
  hint?: string
}>(), {
  icon: 'inbox',
  title: '',
  hint: '',
})
</script>
