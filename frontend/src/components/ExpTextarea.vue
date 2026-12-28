<template>
  <ModalShell
    :visible="visible"
    icon="edit"
    width="xl"
    @close="closeModal"
  >
    <template #title>
      {{ label }}
    </template>
    <p class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('rule.etaHint') }}</p>
    <label class="flex flex-col gap-1.5">
      <div class="flex items-center justify-between gap-2">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ label }}</span>
        <span class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">{{ $t('count') }}: {{ lineCount }}</span>
      </div>
      <textarea
        v-model="localText"
        rows="14"
        dir="ltr"
        spellcheck="false"
        class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm p-3 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      ></textarea>
    </label>
    <template #footer>
      <button
        type="button"
        class="me-auto inline-flex items-center justify-center px-gutter-md py-2 rounded-lg text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container sui-btn transition-colors cursor-pointer"
        @click="resetChanges"
      >
        <span class="font-label text-label-lg">{{ $t('reset') }}</span>
      </button>
      <button
        type="button"
        class="inline-flex items-center justify-center px-gutter-lg py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer sui-btn"
        @click="closeModal"
      >
        <span class="font-label text-label-lg">{{ $t('actions.close') }}</span>
      </button>
      <button
        type="button"
        class="inline-flex items-center justify-center px-gutter-lg py-2 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer sui-btn"
        @click="saveChanges"
      >
        <span class="font-label text-label-lg">{{ $t('actions.save') }}</span>
      </button>
    </template>
  </ModalShell>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import ModalShell from '@/components/ModalShell.vue'

const props = defineProps<{
  visible: boolean
  label: string
  content: string
}>()

const emit = defineEmits<{
  update: [value: string[]]
  close: []
}>()

const localText = ref('')

const lineCount = computed(() => localText.value.split('\n').filter((l: string) => l.trim().length > 0).length)

watch(() => props.visible, (v) => {
  if (v) {
    localText.value = props.content
  }
})

function saveChanges() {
  const unique = [
    ...new Set(
      localText.value
        .split('\n')
        .map((l: string) => l.trim())
        .filter((l: string) => l.length > 0)
    ),
  ]
  emit('update', unique)
  localText.value = props.content
}

function resetChanges() {
  localText.value = props.content
}

function closeModal() {
  emit('close')
}
</script>
