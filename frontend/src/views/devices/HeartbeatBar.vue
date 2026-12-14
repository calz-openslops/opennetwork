<template>
  <!-- Uptime-Kuma style heartbeat strip: newest beat on the right -->
  <div class="flex items-center justify-end w-full" :class="size === 'lg' ? 'gap-[4px]' : 'gap-[3px]'">
    <div
      v-for="(beat, i) in slots"
      :key="i"
      class="rounded-full shrink transition-transform"
      :class="[
        beat ? beatClass(beat.status) : 'bg-on-border-subtle',
        size === 'lg' ? 'h-8 w-[7px] min-w-[3px] hover:scale-y-110' : 'h-5 w-[5px] min-w-[2px]'
      ]"
      :title="beat ? tooltip(beat) : ''"
    ></div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { beatClass, formatDateTime, formatLatency } from './status'

const props = defineProps({
  beats: { type: Array, default: () => [] },
  max: { type: Number, default: 30 },
  size: { type: String, default: 'sm' } // 'sm' | 'lg'
})

// Always render `max` slots so bars line up; pad the left with empty slots
const slots = computed(() => {
  const recent = props.beats.slice(-props.max)
  return [...Array(Math.max(0, props.max - recent.length)).fill(null), ...recent]
})

const tooltip = (b) => {
  const label = b.status === 1 ? 'UP' : b.status === 0 ? 'DOWN' : 'PENDING'
  const lat = b.latency_ms !== null && b.latency_ms !== undefined ? ` · ${formatLatency(b.latency_ms)}` : ''
  return `${formatDateTime(b.timestamp)}\n${label}${lat}${b.message ? '\n' + b.message : ''}`
}
</script>
