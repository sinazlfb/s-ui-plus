<template>
  <FormSection icon="tune" title="Hysteria Realm" ltr>
    <template #actions>
      <button
        type="button"
        :aria-label="$t('actions.add')"
        :title="$t('actions.add')"
        class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer"
        @click="addUser"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
      </button>
    </template>

    <span :class="labelCls">{{ $t('types.hysteriaRealm.users') }}</span>
    <div v-if="(data.users || []).length == 0" class="px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">-</div>
    <div
      v-for="(user, index) in (data.users || [])"
      :key="index"
      class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 grid grid-cols-1 sm:grid-cols-12 gap-2 items-end"
    >
      <label :for="'hy-user-name-' + index" class="sm:col-span-3 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('types.hysteriaRealm.userName') }}</span>
        <input
          :id="'hy-user-name-' + index"
          v-model="user.name"
          type="text"
          dir="ltr"
          :class="fieldCls"
        >
      </label>
      <label :for="'hy-user-token-' + index" class="sm:col-span-5 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('types.hysteriaRealm.userToken') }}</span>
        <div class="flex items-center gap-1">
          <input
            :id="'hy-user-token-' + index"
            v-model="user.token"
            type="text"
            dir="ltr"
            :class="fieldCls"
          >
          <button
            type="button"
            :aria-label="$t('actions.generate')"
            :title="$t('actions.generate')"
            class="w-7 h-7 shrink-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer"
            @click="user.token = RandomUtil.randomSeq(32)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">refresh</span>
          </button>
        </div>
      </label>
      <label :for="'hy-user-realms-' + index" class="sm:col-span-3 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('types.hy.maxRealms') }}</span>
        <input
          :id="'hy-user-realms-' + index"
          v-model.number="user.max_realms"
          type="number"
          dir="ltr"
          min="0"
          :class="fieldCls + ' tabular-nums'"
        >
      </label>
      <div class="sm:col-span-1 flex justify-end">
        <button
          type="button"
          :aria-label="$t('actions.del')"
          :title="$t('actions.del')"
          class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container flex items-center justify-center transition-colors cursor-pointer"
          @click="delUser(index)"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">delete</span>
        </button>
      </div>
    </div>
  </FormSection>
</template>

<script setup lang="ts">
import FormSection from '@/components/FormSection.vue'
import { computed } from 'vue'
import RandomUtil from '@/plugins/randomUtil'
import { HysteriaRealm, Srv } from '@/types/services'

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Srv>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as HysteriaRealm)

const labelCls = 'font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant'
const fieldCls = 'w-full min-w-0 px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary'

function addUser() {
  if (!data.value.users) data.value.users = []
  data.value.users.push({ name: '', token: RandomUtil.randomSeq(32) })
}

function delUser(i: number | string) {
  data.value.users?.splice(Number(i), 1)
}
</script>
