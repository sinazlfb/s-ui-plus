<template>
  <ModalShell
    :visible="visible"
    icon="library_add"
    width="xl"
    @close="closeModal"
  >
    <template #title>
      {{ $t('actions.addbulk') }} {{ $t('objects.outbound') }}
    </template>

    <div v-if="outbounds.length == 0" class="flex flex-col gap-gutter-md">
      <label class="flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.sub') }}</span>
        <input
          v-model="link"
          type="text"
          dir="ltr"
          placeholder="http[s]://<domain>[:]<port>/<path>"
          class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @keydown.enter="linkCheck"
        >
      </label>
      <div class="flex items-center justify-between gap-2 px-3 py-2.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low">
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('out.addUrlTest') }}</span>
        <ToggleSwitch
          :model-value="addUrlTest"
          :label="$t('out.addUrlTest')"
          @update:model-value="addUrlTest = $event"
        />
      </div>
      <button
        type="button"
        :disabled="loading || link.trim() == ''"
        class="inline-flex items-center justify-center gap-1.5 sui-btn bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 disabled:opacity-55"
        @click="linkCheck"
      >
        <span v-if="loading" class="material-symbols-outlined animate-spin" aria-hidden="true">progress_activity</span>
        <span v-else class="material-symbols-outlined" aria-hidden="true">download</span>
        <span class="font-label text-label-lg">{{ $t('submit') }}</span>
      </button>
    </div>

    <div v-else class="rounded-xl border border-light-outline-variant dark:border-dark-outline-variant overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full text-start border-collapse whitespace-nowrap">
          <thead>
            <tr class="bg-light-surface-container-low dark:bg-dark-surface-container-low border-b border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm">
              <th scope="col" class="py-2 px-3 w-10 text-center">
                <span class="sr-only">{{ $t('type') }}</span>
              </th>
              <th scope="col" class="py-2 px-3">{{ $t('type') }}</th>
              <th scope="col" class="py-2 px-3">{{ $t('objects.tag') }}</th>
              <th scope="col" class="py-2 px-3">{{ $t('out.addr') }}</th>
              <th scope="col" class="py-2 px-3">{{ $t('objects.tls') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-light-outline-variant dark:divide-dark-outline-variant font-body text-body-sm">
            <tr
              v-for="(item, index) in outbounds"
              :key="index"
              class="hover:bg-light-surface-container-low/60 dark:hover:bg-dark-surface-container-low/60 transition-colors"
            >
              <td class="py-2 px-3 text-center">
                <span v-if="outChecks[index] == 1" class="material-symbols-outlined text-[18px] text-light-success dark:text-dark-success" aria-hidden="true">check_circle</span>
                <span v-else-if="outChecks[index] == 2" class="material-symbols-outlined text-[18px] text-light-error dark:text-dark-error" aria-hidden="true">cancel</span>
                <span v-else-if="outChecks[index] == 3" class="material-symbols-outlined text-[18px] animate-spin text-light-primary dark:text-dark-primary" aria-hidden="true">progress_activity</span>
                <span v-else class="material-symbols-outlined text-[18px] text-light-on-surface-variant dark:text-dark-on-surface-variant" aria-hidden="true">help</span>
              </td>
              <td class="py-2 px-3 font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr">{{ item.type }}</td>
              <td class="py-2 px-3 font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr">{{ item.tag }}</td>
              <td class="py-2 px-3 font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">{{ item.server }}{{ item.server_port ? ':' + item.server_port : '' }}</td>
              <td class="py-2 px-3 text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ Object.hasOwn(item, 'tls') ? $t(item.tls?.enabled ? 'enable' : 'disable') : '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <template #footer>
      <button
        type="button"
        class="inline-flex items-center justify-center sui-btn border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high"
        @click="closeModal"
      >
        <span class="font-label text-label-lg">{{ $t('actions.close') }}</span>
      </button>
      <button
        type="button"
        :disabled="loading || outbounds.length == 0"
        class="inline-flex items-center justify-center gap-1.5 sui-btn bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 disabled:opacity-55"
        @click="saveChanges"
      >
        <span v-if="loading" class="material-symbols-outlined animate-spin" aria-hidden="true">progress_activity</span>
        <span class="font-label text-label-lg">{{ $t('actions.save') }}</span>
      </button>
    </template>
  </ModalShell>
</template>

<script lang="ts">
import HttpUtils from '@/plugins/httputil'
import ModalShell from '@/components/ModalShell.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import RandomUtil from '@/plugins/randomUtil';
import Data from '@/store/modules/data'
import { createOutbound, Outbound } from '@/types/outbounds'
import type { PropType } from 'vue'

export default {
  components: { ModalShell, ToggleSwitch },
  props: {
    visible: { type: Boolean, required: true },
    outboundTags: { type: Array as PropType<string[]>, required: true },
  },
  emits: ['close'],
  data() {
    return {
      loading: false,
      link: "",
      outbounds: <Outbound[]>[],
      outChecks: <number[]>[],
      addUrlTest: false,
    }
  },
  computed: {
    newOutboundTags(): string[] {
      return this.outbounds.map((o:Outbound) => o.tag)
    }
  },
  watch: {
    visible(v) {
      if (v) {
        this.resetData()
      }
    },
  },
  methods: {
    resetData() {
      this.outbounds = []
      this.outChecks = []
      this.link = ""
      this.addUrlTest = false
      this.loading = false
    },
    closeModal() {
      this.resetData()
      this.$emit('close')
    },
    async linkCheck() {
      this.loading = true
      this.outbounds = []
      const msg = await HttpUtils.post<Outbound[]>('api/subConvert', { link: this.link })
      if (msg.success) {
        if (msg.obj?.length>0) {
          msg.obj.forEach((o:Outbound, index:number) => {
            if (this.newOutboundTags.includes(o.tag)) o.tag = o.tag + "-" + (index+1)
            this.outbounds.push(createOutbound(o.type, o))
            this.outChecks.push(0)
          })
          if (this.addUrlTest) {
            const urlTestTsg = "urltest-" + RandomUtil.randomSeq(3)
            this.outbounds.push(createOutbound("urltest", {
              tag: urlTestTsg,
              outbounds: this.outbounds.map((o:Outbound) => o.tag),
              interrupt_exist_connections: false,
              interval: "30s"
            }))
          }
        }
      }
      this.loading = false
    },
    async saveChanges() {
      if (!this.$props.visible) return
      // check duplicate tag
      this.outbounds.forEach((o:Outbound, index:number) => {
        const isDuplicatedTag = Data().checkTag("outbound",0, o.tag)
        this.outChecks[index] = isDuplicatedTag ? 2 : 0
      })

      // save data
      this.loading = true
      this.outbounds.forEach(async (o:Outbound, index:number) => {
        if (this.outChecks[index] == 2) return
        this.outChecks[index] = 3
        const success = await Data().save("outbounds",  "new", o)
        if (success) this.outChecks[index] = 1
        else this.outChecks[index] = 2
      })
      this.loading = false
    }
  },
}
</script>
