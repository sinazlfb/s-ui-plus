<template>
  <ModalShell
    :visible="visible"
    icon="key"
    width="md"
    @close="closeModal"
  >
    <template #title>
      {{ $t('admin.api.title') }}
    </template>

    <div v-if="newToken.token.length > 0" class="rounded-xl border border-light-success-container dark:border-dark-success-container bg-light-success-container dark:bg-dark-success-container p-3 flex flex-col gap-2">
      <div class="flex items-start gap-2 font-body text-label-sm text-light-on-success-container dark:text-dark-on-success-container">
        <span class="material-symbols-outlined text-[16px] shrink-0" aria-hidden="true">info</span>
        <span>{{ $t('admin.api.msg') }}</span>
      </div>
      <div class="flex items-center gap-1.5">
        <input
          :value="newToken.token"
          readonly
          dir="ltr"
          :aria-label="$t('admin.api.token')"
          class="h-10 sui-field flex-1 min-w-0 font-mono text-mono-sm !bg-light-warning-container dark:!bg-dark-warning-container !border-light-warning dark:!border-dark-warning"
        >
        <button
          type="button"
          :aria-label="$t('copyToClipboard')"
          :title="$t('copyToClipboard')"
          class="sui-icon-btn sui-icon-btn-soft shrink-0"
          @click="copyToClipboard(newToken.token)"
        >
          <span class="material-symbols-outlined" aria-hidden="true">content_copy</span>
        </button>
      </div>
    </div>

    <div v-if="showNewToken" class="rounded-xl border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low p-3 flex flex-col gap-2">
      <div class="flex items-center justify-between gap-2">
        <div class="flex items-center gap-1.5">
          <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">key</span>
          <span class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('admin.api.token') }}</span>
        </div>
        <button
          type="button"
          :aria-label="$t('actions.close')"
          :title="$t('actions.close')"
          class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
          @click="showNewToken = false"
        >
          <span class="material-symbols-outlined" aria-hidden="true">close</span>
        </button>
      </div>

      <label class="flex flex-col gap-1.5">
        <span class="sui-field-label">{{ $t('client.desc') }}</span>
        <input v-model="newToken.desc" type="text" dir="ltr" class="w-full h-10 sui-field">
      </label>

      <label class="flex flex-col gap-1.5">
        <span class="sui-field-label">{{ $t('date.expiry') }}</span>
        <div class="flex items-center gap-1.5">
          <input v-model.number="newToken.expiry" type="number" min="0" dir="ltr" class="h-10 sui-field flex-1 min-w-0 tabular-nums">
          <span class="shrink-0 font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('date.d') }}</span>
        </div>
      </label>

      <div class="flex items-center justify-end gap-2">
        <button
          type="button"
          class="inline-flex items-center justify-center px-gutter-md py-1.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer sui-btn sui-btn-sm"
          @click="showNewToken = false"
        >
          <span class="font-label text-label-sm">{{ $t('actions.cancel') }}</span>
        </button>
        <button
          type="button"
          :disabled="loading"
          class="inline-flex items-center justify-center gap-1.5 px-gutter-md py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed sui-btn sui-btn-sm"
          @click="addToken"
        >
          <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
          <span v-else class="material-symbols-outlined text-[15px]" aria-hidden="true">add</span>
          <span class="font-label text-label-sm">{{ $t('actions.add') }}</span>
        </button>
      </div>
    </div>

    <div v-if="tokens.length === 0" id="tokens-empty-msg" class="rounded-xl border border-dashed border-light-outline-variant dark:border-dark-outline-variant px-3 py-4 text-center font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">
      {{ $t('admin.api.empty') }}
    </div>
    <div v-else class="overflow-x-auto rounded-lg border border-light-outline-variant dark:border-dark-outline-variant">
      <table class="w-full text-right border-collapse">
        <thead class="bg-light-surface-container-low dark:bg-dark-surface-container-low border-b border-light-outline-variant dark:border-dark-outline-variant">
          <tr>
            <th class="px-3 py-2 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">#</th>
            <th class="px-3 py-2 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('admin.api.token') }}</th>
            <th class="px-3 py-2 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.desc') }}</th>
            <th class="px-3 py-2 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('date.expiry') }}</th>
            <th class="px-3 py-2 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant text-left">{{ $t('actions.del') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-light-outline-variant dark:divide-dark-outline-variant">
          <tr
            v-for="(token, index) of tokens"
            :key="token.id"
            class="hover:bg-light-surface-container-low/70 dark:hover:bg-dark-surface-container-low/70"
          >
            <td class="px-3 py-2 font-mono text-mono-sm tabular-nums" dir="ltr">{{ token.id }}</td>
            <td class="px-3 py-2 font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr">{{ token.token }}</td>
            <td class="px-3 py-2 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface truncate max-w-[120px]" :title="token.desc">{{ token.desc || '-' }}</td>
            <td class="px-3 py-2 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface tabular-nums">{{ dateFormatted(token.expiry) }}</td>
            <td class="px-3 py-2 text-left">
              <button
                type="button"
                :aria-label="$t('actions.del') + ' ' + token.id"
                :title="$t('actions.del')"
                class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-error"
                @click="delOverlay[index] = true"
              >
                <span class="material-symbols-outlined" aria-hidden="true">delete</span>
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Delete token confirmation -->
    <template v-for="(token, index) of tokens" :key="'del-token-' + token.id">
      <div
        v-if="delOverlay[index]"
        role="dialog"
        aria-modal="true"
        :aria-label="$t('actions.del')"
        class="fixed inset-0 z-[60] flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
        @click.self="delOverlay[index] = false"
      >
        <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
          <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface" data-digits="latin">{{ $t('actions.del') }} — {{ token.desc || token.id }}</h3>
          <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
          <div class="flex items-center justify-end gap-2">
            <button
              type="button"
              class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg cursor-pointer sui-btn"
              @click="deleteToken(token.id)"
            >
              {{ $t('yes') }}
            </button>
            <button
              type="button"
              class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg cursor-pointer sui-btn"
              @click="delOverlay[index] = false"
            >
              {{ $t('no') }}
            </button>
          </div>
        </div>
      </div>
    </template>

    <template #footer>
      <button
        type="button"
        class="inline-flex items-center justify-center px-gutter-lg py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer sui-btn"
        @click="closeModal"
      >
        <span class="font-label text-label-lg">{{ $t('actions.close') }}</span>
      </button>
      <button
        type="button"
        :disabled="loading"
        class="inline-flex items-center justify-center gap-2 px-gutter-lg py-2 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed sui-btn"
        @click="showAddToken"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
        <span class="font-label text-label-lg">{{ $t('actions.add') + ' ' + $t('admin.api.token') }}</span>
      </button>
    </template>
  </ModalShell>
</template>

<script lang="ts">
import { i18n } from '@/locales'
import ModalShell from '@/components/ModalShell.vue'
import HttpUtils from '@/plugins/httputil'
import Clipboard from 'clipboard'
import { push } from 'notivue';
import type { PropType } from 'vue'

// One row of api/tokens, mirroring the backend's Tokens model.
interface ApiToken {
  id: number
  desc: string
  token: string
  expiry: number
  userId?: number
}

// The owning admin, as the parent knows it. Nothing is read from it here.
interface AdminUser {
  id?: number
  username?: string
}

export default {
  components: { ModalShell },
  props: {
    visible: { type: Boolean, required: true },
    user: { type: Object as PropType<AdminUser>, default: () => ({}) },
  },
  emits: ['close', 'updated'],
  data() {
    return {
      loading: false,
      tokens: <ApiToken[]>[],
      showNewToken: false,
      newToken: {
        desc: '',
        token: '',
        expiry: 0,
      },
      delOverlay: new Array<boolean>(0),
    }
  },
  computed: {
    locale() {
      const l = i18n.global.locale.value
      switch (l) {
        case "zhHans":
          return "zh-cn"
        case "zhHant":
          return "zh-tw"
        default:
          return l
      }
    }
  },
  watch: {
    visible(v) {
      if (v) {
        this.resetNewToken()
        this.loadData()
      }
    },
  },
  methods: {
    async loadData() {
      this.loading = true
      const data = await HttpUtils.get<ApiToken[]>('api/tokens')
      if (data.success) {
        this.tokens = data.obj ?? []
        this.delOverlay = new Array<boolean>(this.tokens.length).fill(false)
      }
      this.loading = false
      this.$emit('updated', this.tokens)
    },
    resetNewToken() {
      this.showNewToken = false
      this.newToken={
          desc: '',
          token: '',
          expiry: 30,
        }
    },
    showAddToken() {
      this.resetNewToken()
      this.showNewToken = true
    },
    async addToken() {
      this.loading = true
      this.newToken.expiry = this.newToken.expiry>0 ? this.newToken.expiry : 0
      const response = await HttpUtils.post<string>('api/addToken', { desc: this.newToken.desc, expiry: this.newToken.expiry })
      if (response.success) {
        this.newToken.token = response.obj
        await this.loadData()
        this.showNewToken = false
      }
      this.loading = false
    },
    async deleteToken(id: number) {
      this.loading = true
      const response = await HttpUtils.post('api/deleteToken', { id: id })
      if (response.success) {
        await this.loadData()
      }
      this.loading = false
    },
    dateFormatted(expiry: number) {
      if (expiry == 0) return i18n.global.t('unlimited')
      const date = new Date(expiry*1000)
      return date.toLocaleString(this.locale, {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
      })
    },
    copyToClipboard(txt:string) {
      const hiddenButton = document.createElement('button')
      hiddenButton.className = 'clipboard-btn'
      document.body.appendChild(hiddenButton)

      const clipboard = new Clipboard('.clipboard-btn', {
        text: () => txt,
        container: document.getElementById('qrcode-modal')?? undefined
      });

      clipboard.on('success', () => {
        clipboard.destroy()
        push.success({
          message: i18n.global.t('success') + ": " + i18n.global.t('copyToClipboard'),
          duration: 5000,
        })
      })

      clipboard.on('error', () => {
        clipboard.destroy()
        push.error({
          message: i18n.global.t('failed') + ": " + i18n.global.t('copyToClipboard'),
          duration: 5000,
        })
      })

      // Perform click on hidden button to trigger copy
      hiddenButton.click()
      document.body.removeChild(hiddenButton)
    },
    closeModal() {
      this.$emit('close')
    },
  },
}
</script>
