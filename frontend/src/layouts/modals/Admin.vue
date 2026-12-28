<template>
  <ModalShell
    :visible="visible"
    icon="manage_accounts"
    width="md"
    @close="closeModal"
  >
    <template #title>
      {{ $t('admin.changeCred') + " " + user.username }}
    </template>

    <label class="flex flex-col gap-1.5">
      <span class="sui-field-label">{{ $t('admin.oldPass') }}</span>
      <input
        v-model="newData.oldPass"
        type="password"
        autocomplete="current-password"
        required
        :class="oldPassError.length > 0 ? 'border-light-error dark:border-dark-error' : 'border-light-outline-variant dark:border-dark-outline-variant'"
        class="w-full h-10 rounded-lg border bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        @blur="touched.oldPass = true"
      >
      <p v-if="oldPassError.length > 0" class="font-body text-label-sm text-light-error dark:text-dark-error">{{ oldPassError }}</p>
    </label>

    <label class="flex flex-col gap-1.5">
      <span class="sui-field-label">{{ $t('admin.newUname') }}</span>
      <input
        v-model="newData.newUsername"
        type="text"
        dir="ltr"
        autocomplete="username"
        required
        :class="newUsernameError.length > 0 ? 'border-light-error dark:border-dark-error' : 'border-light-outline-variant dark:border-dark-outline-variant'"
        class="w-full h-10 rounded-lg border bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        @blur="touched.newUsername = true"
      >
      <p v-if="newUsernameError.length > 0" class="font-body text-label-sm text-light-error dark:text-dark-error">{{ newUsernameError }}</p>
    </label>

    <label class="flex flex-col gap-1.5">
      <span class="sui-field-label">{{ $t('admin.newPass') }}</span>
      <input
        v-model="newData.newPass"
        type="password"
        autocomplete="new-password"
        required
        :class="newPassError.length > 0 ? 'border-light-error dark:border-dark-error' : 'border-light-outline-variant dark:border-dark-outline-variant'"
        class="w-full h-10 rounded-lg border bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        @blur="touched.newPass = true"
      >
      <p v-if="newPassError.length > 0" class="font-body text-label-sm text-light-error dark:text-dark-error">{{ newPassError }}</p>
    </label>

    <template #footer>
      <button
        type="button"
        class="inline-flex items-center justify-center px-gutter-lg py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer sui-btn"
        @click="closeModal"
      >
        <span class="font-label text-label-lg">{{ $t('actions.cancel') }}</span>
      </button>
      <button
        type="button"
        class="inline-flex items-center justify-center gap-2 px-gutter-lg py-2 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer sui-btn"
        @click="saveChanges"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">save</span>
        <span class="font-label text-label-lg">{{ $t('actions.save') }}</span>
      </button>
    </template>
  </ModalShell>
</template>

<script lang="ts">
import { i18n } from '@/locales'
import ModalShell from '@/components/ModalShell.vue'
import type { PropType } from 'vue'

// The parent hands over a whole admin row; only these two are read here.
interface AdminUser {
  id?: number
  username?: string
}

export default {
  components: { ModalShell },
  props: {
    visible: { type: Boolean, required: true },
    user: { type: Object as PropType<AdminUser>, required: true },
  },
  emits: ['close', 'save'],
  data() {
    return {
      attempted: false,
      touched: {
        oldPass: false,
        newUsername: false,
        newPass: false,
      },
      newData: {
        id: <number | undefined>0,
        oldPass: "",
        newUsername: "",
        newPass: ""
      },
      usernameRules: [
        (value: string) => {
          if (value?.length > 0) return true
          return i18n.global.t('login.unRules')
        },
      ],
      passwordRules: [
        (value: string) => {
          if (value?.length > 0) return true
          return i18n.global.t('login.pwRules')
        },
      ]
    }
  },
  computed: {
    oldPassError(): string {
      return (this.attempted || this.touched.oldPass) && this.newData.oldPass.length == 0 ? i18n.global.t('login.pwRules') : ''
    },
    newUsernameError(): string {
      return (this.attempted || this.touched.newUsername) && this.newData.newUsername.length == 0 ? i18n.global.t('login.unRules') : ''
    },
    newPassError(): string {
      return (this.attempted || this.touched.newPass) && this.newData.newPass.length == 0 ? i18n.global.t('login.pwRules') : ''
    },
  },
  watch: {
    visible(newValue) {
      if (newValue) {
        this.resetData()
      }
    },
  },
  methods: {
    resetData() {
      this.attempted = false
      this.touched = { oldPass: false, newUsername: false, newPass: false }
      this.newData.id = this.$props.user.id
      this.newData.oldPass = ""
      this.newData.newUsername = ""
      this.newData.newPass = ""
    },
    closeModal() {
      this.resetData() // reset
      this.$emit('close')
    },
    saveChanges() {
      this.attempted = true
      if (this.newData.oldPass == '' || this.newData.newUsername == '' || this.newData.newPass == '') return
      this.$emit('save', this.newData)
    },
  },
}
</script>
