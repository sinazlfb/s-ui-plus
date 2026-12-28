<template>
  <div ref="root" class="relative flex flex-col gap-1">
    <span v-if="label" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ label }}</span>
    <button
      type="button"
      :aria-label="label || undefined"
      :aria-expanded="open"
      class="w-full min-h-[34px] rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface px-2.5 py-1 flex flex-wrap items-center justify-between gap-2 text-start cursor-pointer focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      @click="open = !open"
    >
      <span class="flex flex-wrap items-center gap-1.5 min-w-0">
        <span
          v-for="chip in selectedChips"
          :key="String(chip.value)"
          class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-[12px]"
          dir="ltr"
        >
          <span>{{ chip.title }}</span>
          <span role="button" tabindex="0" class="material-symbols-outlined text-[14px] cursor-pointer" aria-hidden="true" @click.stop="remove(chip.value)" @keydown.enter.stop.prevent="remove(chip.value)">close</span>
        </span>
        <span v-if="selectedChips.length === 0" class="font-body text-body-sm text-light-outline dark:text-dark-outline">{{ placeholder }}</span>
      </span>
      <span class="material-symbols-outlined text-[18px] text-light-on-surface-variant dark:text-dark-on-surface-variant" aria-hidden="true">expand_more</span>
    </button>
    <template v-if="open">
      <div class="fixed inset-0 z-20" @click="open = false" />
      <div class="absolute start-0 top-full mt-1 z-30 w-full max-h-64 overflow-y-auto rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-1.5 flex flex-col gap-1 shadow-lg">
        <button
          v-for="item in items"
          :key="String(item.value)"
          type="button"
          class="w-full text-start flex items-center gap-2 px-3 py-2 rounded-lg font-body text-body-sm transition-colors"
          :class="isSelected(item.value)
            ? 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container'
            : 'text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high'"
          @click="toggle(item.value)"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">{{ isSelected(item.value) ? 'check_box' : 'check_box_outline_blank' }}</span>
          <span class="truncate">{{ item.title }}</span>
        </button>
        <span v-if="items.length === 0" class="px-3 py-2 font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">-</span>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

type Value = string | number

const props = withDefaults(defineProps<{
  modelValue: Value[]
  items: { title: string, value: Value }[]
  label?: string
  placeholder?: string
}>(), {
  label: '',
  placeholder: '',
})

const emit = defineEmits<{ 'update:modelValue': [value: Value[]] }>()

const open = ref(false)
const root = ref<HTMLElement | null>(null)

const selectedChips = computed(() => {
  const chosen = props.modelValue ?? []
  return props.items.filter(item => chosen.includes(item.value))
})

const isSelected = (value: Value): boolean => (props.modelValue ?? []).includes(value)

const toggle = (value: Value) => {
  const chosen = [...(props.modelValue ?? [])]
  const index = chosen.indexOf(value)
  if (index >= 0) chosen.splice(index, 1)
  else chosen.push(value)
  emit('update:modelValue', chosen)
}

const remove = (value: Value) => {
  emit('update:modelValue', (props.modelValue ?? []).filter(v => v !== value))
}

const onDocumentClick = (e: MouseEvent) => {
  if (open.value && root.value && !root.value.contains(e.target as Node)) open.value = false
}

onMounted(() => document.addEventListener('click', onDocumentClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocumentClick))
</script>
