<template>
  <div>
    <div class="flex flex-col gap-1">
      <label :for="elId" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ label || $t('date.expiry') }}</label>
      <div class="relative flex items-center">
        <input
          :id="elId"
          :value="dateFormatted"
          type="text"
          readonly
          class="w-full ps-2.5 pe-8 h-9 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-body text-body-sm text-light-on-surface dark:text-dark-on-surface cursor-pointer focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
        <button
          type="button"
          :aria-label="$t('date.expiry')"
          class="absolute end-1.5 p-1 rounded-md text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer"
          @click="openPicker"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">calendar_today</span>
        </button>
      </div>
    </div>
    <DatePicker
      v-model="Input"
      :locale="locale"
      :element="elId"
      compact-time
      type="datetime"
      @input="Input=$event"
    >
      <template #next-month>
        <v-icon icon="mdi-chevron-right" />
      </template>
      <template #prev-month>
        <v-icon icon="mdi-chevron-left" />
      </template>
      <template #submit-btn="{ submit: submitPicker, canSubmit }">
        <v-btn
          :disabled="!canSubmit"
          @click="submitPicker"
        >
          {{ $t('submit') }}
        </v-btn>
      </template>
      <template #cancel-btn="{ vm }">
        <v-btn
          @click="reset(vm)"
        >
          {{ $t('reset') }}
        </v-btn>
      </template>
      <template #now-btn="{ goToday }">
        <v-btn
          @click="goToday"
        >
          {{ $t('now') }}
        </v-btn>
      </template>
    </DatePicker>
  </div>
</template>

<script lang="ts">
import DatePicker from 'vue3-persian-datetime-picker'
import { i18n, locale } from '@/locales'
import 'moment/locale/ru'
import 'moment/locale/vi'
import 'moment/locale/zh-cn'
import 'moment/locale/zh-tw'

// The picker hands its own view-model to the cancel slot; closing the picker is
// all this component needs from it.
interface PickerVm {
  visible: boolean
}

export default {
  components: { DatePicker },
  props: {
    // A unix timestamp in seconds; 0 means no expiry.
    expiry: { type: Number, required: true },
    label: { type: String, required: false, default: undefined },
    inputId: { type: String, required: false, default: undefined }
  },
  emits: ['submit'],
  data() {
    return {
      menu: false,
      input: new Date(),
    }
  },
  computed: {
    locale() {
      return locale
    },
    elId() {
      return this.inputId || 'expiry'
    },
    dateFormatted() {
      if (this.expDate == 0) return i18n.global.t('unlimited')
      const date = new Date(this.expDate*1000)
      return date.toLocaleString(locale)
    },
    expDate() {
      return parseInt(String(this.expiry?? 0))
    },
    Input: {
      get() { return this.expDate == 0 ? new Date() : new Date(this.expDate*1000) },
      set(v:string) {
        this.input = new Date(v)
        this.submit()
      }
    }
  },
  watch: {
    menu(v) {
      if (v) {
        this.input = this.expiry == 0 ? new Date() : new Date(this.expDate*1000)
      }
    }
  },
  methods: {
    // The picker listens for a click on the field it is attached to, so the
    // calendar button opens it by clicking that field.
    openPicker() {
      const el = document.getElementById(this.elId)
      if (el) el.click()
    },
    updateInput(v:Date) {
      this.input = v
    },
    setNow() {
      this.input = new Date()
    },
    submit() {
      this.$emit('submit',Math.floor(this.input.getTime()/1000))
    },
    reset(vm:PickerVm) {
      this.$emit('submit',0)
      this.input = new Date()
      vm.visible = false
    }
  }
}
</script>

<style>
.vpd-addon-list,
.vpd-addon-list-item {
  background-color: rgb(var(--v-theme-background)) !important;
  border-color: rgb(var(--v-theme-background)) !important;
}
.vpd-content {
  background-color: rgb(var(--v-theme-background)) !important;
}
.vpd-addon-list-item.vpd-selected,
.vpd-addon-list-item:hover {
  background-color: rgb(var(--v-theme-primary)) !important;
}
.vpd-close-addon {
  color: rgb(var(--v-theme-on-surface)) !important;
  background-color: transparent;
}
.vpd-controls {
  overflow-x: hidden;
}
.vpd-month-label {
  width: auto;
}
.vpd-actions button:hover {
  background-color: transparent;
}
.vpd-wrapper[data-type=datetime].vpd-compact-time .vpd-time {
  border-top: 0;
}
.vpd-time .vpd-time-h .vpd-counter-item,
.vpd-time .vpd-time-m .vpd-counter-item {
  vertical-align: top;
}
</style>
