<template>
  <button
    type="button"
    role="switch"
    :aria-checked="modelValue"
    :aria-label="label"
    :disabled="disabled"
    class="sui-switch relative inline-flex h-4 w-8 shrink-0 items-center rounded-full p-0.5 transition-colors cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    :class="modelValue ? 'bg-light-primary dark:bg-dark-primary' : 'bg-light-outline dark:bg-dark-outline'"
    @click.stop="toggle"
  >
    <span
      class="switch-thumb inline-block h-3 w-3 rounded-full bg-light-surface dark:bg-dark-on-surface transform transition-transform duration-state-change"
      :class="modelValue ? 'ltr:translate-x-4 rtl:-translate-x-4' : 'translate-x-0'"
    />
  </button>
</template>

<script setup lang="ts">
const props = withDefaults(defineProps<{
  modelValue: boolean
  label?: string
  // Kept so existing callers of the larger or toggle variants keep compiling:
  // every switch in the panel now has the one compact shape.
  size?: 'md' | 'sm'
  variant?: 'sui' | 'toggle'
  disabled?: boolean
}>(), {
  label: '',
  size: 'sm',
  variant: 'sui',
  disabled: false,
})

const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>()

const toggle = (): void => {
  if (!props.disabled) emit('update:modelValue', !props.modelValue)
}
</script>
