<template>
  <Network :data="inbound" />
</template>

<script lang="ts">
import { PropType } from 'vue'
import Network from '@/components/Network.vue'
import { Inbound } from '@/types/inbounds'

export default {
  components: { Network },
  props: {
    inbound: { type: Object as PropType<Inbound>, required: true }
  },
  data() {
    return {
    }
  }
}
</script>
