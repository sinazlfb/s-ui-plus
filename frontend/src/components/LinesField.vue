<template>
  <div class="flex flex-col gap-1" :class="spanClass">
    <div class="flex items-center justify-between gap-2">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ label }}</span>
      <button
        type="button"
        :aria-label="$t('editor') + ' ' + label"
        :title="$t('editor')"
        class="inline-flex items-center justify-center w-6 h-6 rounded-md text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer"
        @click="$emit('expand')"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">open_in_full</span>
      </button>
    </div>
    <textarea
      :value="modelValue"
      rows="4"
      dir="ltr"
      class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm p-2.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary resize-none"
      @input="$emit('update:modelValue', ($event.target as HTMLTextAreaElement).value)"
    ></textarea>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
  modelValue: string
  label: string
  spanClass?: string
}>(), {
  spanClass: '',
})

defineEmits<{
  'update:modelValue': [value: string]
  expand: []
}>()
</script>
