<template>
  <FormSection icon="tune" title="OOM Killer" ltr>
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 items-end">
      <label for="oom-memory-limit" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('types.oomKiller.memoryLimit') }}</span>
        <input
          id="oom-memory-limit"
          :value="data.memory_limit ?? ''"
          type="text"
          dir="ltr"
          placeholder="1gb"
          :class="fieldCls"
          @input="setField('memory_limit', ($event.target as HTMLInputElement).value)"
        >
      </label>
      <label for="oom-safety-margin" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('types.oomKiller.safetyMargin') }}</span>
        <input
          id="oom-safety-margin"
          :value="data.safety_margin ?? ''"
          type="text"
          dir="ltr"
          placeholder="128mb"
          :class="fieldCls"
          @input="setField('safety_margin', ($event.target as HTMLInputElement).value)"
        >
      </label>
      <label for="oom-min-interval" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('types.oomKiller.minInterval') }}</span>
        <input
          id="oom-min-interval"
          :value="data.min_interval ?? ''"
          type="text"
          dir="ltr"
          placeholder="10s"
          :class="fieldCls"
          @input="setField('min_interval', ($event.target as HTMLInputElement).value)"
        >
      </label>
      <label for="oom-max-interval" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('types.oomKiller.maxInterval') }}</span>
        <input
          id="oom-max-interval"
          :value="data.max_interval ?? ''"
          type="text"
          dir="ltr"
          placeholder="1m"
          :class="fieldCls"
          @input="setField('max_interval', ($event.target as HTMLInputElement).value)"
        >
      </label>
    </div>
  </FormSection>
</template>

<script setup lang="ts">
import FormSection from '@/components/FormSection.vue'
import { computed } from 'vue'
import { Srv } from '@/types/services'

type OomField = 'memory_limit' | 'safety_margin' | 'min_interval' | 'max_interval'

// Only the oom-killer fields this form edits.
interface OomKillerData {
  memory_limit?: string
  safety_margin?: string
  min_interval?: string
  max_interval?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Srv>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as OomKillerData)

const labelCls = 'font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant'
const fieldCls = 'w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary'

// A cleared field leaves no trace, as the clearable text fields did before.
function setField(key: OomField, value: string) {
  if (value.length > 0) data.value[key] = value
  else delete data.value[key]
}
</script>
