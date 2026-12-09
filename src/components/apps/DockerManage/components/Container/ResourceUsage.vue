<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  stats?: Docker.Container.Stats
}>()

const running = computed(() => props.stats?.runStatus === 'running')

function formatPercent(value?: number) {
  return `${(value || 0).toFixed(2)}%`
}

function formatMB(value?: number) {
  const current = value || 0
  if (current >= 1024)
    return `${(current / 1024).toFixed(2)} GB`
  return `${current.toFixed(1)} MB`
}

function formatKB(value?: number) {
  const current = value || 0
  if (current >= 1024 * 1024)
    return `${(current / 1024 / 1024).toFixed(2)} GB`
  if (current >= 1024)
    return `${(current / 1024).toFixed(2)} MB`
  return `${current.toFixed(1)} KB`
}
</script>

<template>
  <div v-if="running" class="space-y-1 text-xs leading-4">
    <div class="flex flex-wrap gap-x-3">
      <span>CPU {{ formatPercent(stats?.cpuPercent) }}</span>
      <span>RAM {{ formatMB(stats?.memory) }}</span>
    </div>
    <div class="flex flex-wrap gap-x-3 text-slate-500">
      <span>NET ↓{{ formatKB(stats?.networkRX) }}</span>
      <span>↑{{ formatKB(stats?.networkTX) }}</span>
    </div>
    <div class="flex flex-wrap gap-x-3 text-slate-500">
      <span>IO R {{ formatMB(stats?.ioRead) }}</span>
      <span>W {{ formatMB(stats?.ioWrite) }}</span>
    </div>
  </div>
  <span v-else class="text-xs text-slate-400">--</span>
</template>
