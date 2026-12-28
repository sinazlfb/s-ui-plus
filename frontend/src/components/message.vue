<template>
  <Notivue v-slot="item" class="sui-notifications">
    <NotivueSwipe :item="item">
      <div
        class="sui-toast"
        :data-type="item.type"
        role="status"
        @click="item.clear"
      >
        <span class="material-symbols-outlined sui-toast-icon" aria-hidden="true">{{ iconOf(item.type) }}</span>
        <div class="sui-toast-text" :aria-live="item.ariaLive" :role="item.ariaRole" aria-atomic="true">
          <span v-if="item.title" class="sui-toast-title">{{ item.title }}</span>
          <span v-if="item.message" class="sui-toast-message">{{ item.message }}</span>
        </div>
      </div>
    </NotivueSwipe>
  </Notivue>
</template>

<script lang="ts" setup>
import { Notivue, NotivueSwipe } from 'notivue'

// The icon each kind of message carries, as the design draws a status toast.
const icons: Record<string, string> = {
  success: 'check_circle',
  error: 'error',
  warning: 'warning',
  info: 'info',
  promise: 'hourglass_top',
  'promise-resolve': 'check_circle',
  'promise-reject': 'error',
}

const iconOf = (type: string) => icons[type] ?? 'info'
</script>

<style>
:root {
  --nv-z: 10020;
  --nv-root-bottom: 24px;
  --nv-root-left: 16px;
  --nv-root-right: 16px;
}
/* On a phone the toast rides above the bottom tab bar, as the design does. */
@media (max-width: 1023.98px) {
  :root {
    --nv-root-bottom: 80px;
  }
}

/* The toast rises in and fades out the way the design's floating toast does,
   instead of Notivue's pop. */
.sui-notifications .Notivue__enter {
  animation: suiToastIn 200ms cubic-bezier(0.2, 0.8, 0.2, 1);
}
.sui-notifications .Notivue__leave {
  animation: suiToastOut 160ms ease;
}
@keyframes suiToastIn {
  from { opacity: 0; transform: translate3d(0, 10px, 0) scale(0.97); }
  to { opacity: 1; transform: none; }
}
@keyframes suiToastOut {
  from { opacity: 1; }
  to { opacity: 0; transform: translate3d(0, 6px, 0) scale(0.98); }
}
</style>
