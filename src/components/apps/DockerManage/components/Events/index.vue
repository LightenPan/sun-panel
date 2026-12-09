<script setup lang="ts">
import type { DataTableColumns } from 'naive-ui'
import { computed, h, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  NAlert, NButton, NDataTable, NEllipsis, NFlex, NSelect, NTag, useMessage,
} from 'naive-ui'
import { errorMessage, formatUnixTime } from '../resourceUtils'
import { list as getEvents } from '@/api/docker/events'
import { t } from '@/locales'

const props = withDefaults(defineProps<{
  active?: boolean
}>(), {
  active: true,
})

const message = useMessage()
const events = ref<DockerResources.DockerEvent[]>([])
const loading = ref(false)
const error = ref('')
const paused = ref(false)
const typeFilter = ref('all')
const notificationEnabled = ref(false)
let timer: ReturnType<typeof setTimeout> | null = null
let cursor = 0
let pollingRequest = false

const typeOptions = computed(() => {
  const types = new Set(events.value.map(event => event.type).filter(Boolean))
  return [
    { label: t('dockerEvents.allTypes'), value: 'all' },
    ...Array.from(types).sort().map(type => ({ label: type, value: type })),
  ]
})

const filteredEvents = computed(() => {
  if (typeFilter.value === 'all')
    return events.value
  return events.value.filter(event => event.type === typeFilter.value)
})

function eventKey(event: DockerResources.DockerEvent): string {
  return `${event.time}-${event.type}-${event.action}-${event.actorId}-${event.actorName}`
}

function isAbnormal(event: DockerResources.DockerEvent): boolean {
  return ['die', 'oom', 'kill'].includes(event.action)
    || event.action.includes('unhealthy')
}

function clearTimer() {
  if (timer) {
    clearTimeout(timer)
    timer = null
  }
}

function scheduleNext() {
  clearTimer()
  if (!props.active || paused.value)
    return
  timer = setTimeout(() => {
    loadEvents()
  }, 2000)
}

function notifyEvent(event: DockerResources.DockerEvent) {
  if (!notificationEnabled.value || !isAbnormal(event) || !('Notification' in window))
    return
  if (Notification.permission !== 'granted')
    return

  const notification = new Notification(`Docker: ${event.action}`, {
    body: `${event.actorName || event.actorId}\n${event.type}`,
  })
  window.setTimeout(() => notification.close(), 8000)
}

async function loadEvents() {
  if (pollingRequest)
    return
  pollingRequest = true
  loading.value = events.value.length === 0
  error.value = ''

  try {
    const { data } = await getEvents<DockerResources.EventListResponse>(cursor, 0, 200)
    const incoming = data?.events || []
    if (incoming.length) {
      const known = new Set(events.value.map(eventKey))
      const deduplicated = incoming.filter(event => !known.has(eventKey(event)))
      deduplicated.forEach(notifyEvent)
      events.value = [...deduplicated, ...events.value]
        .sort((left, right) => right.time - left.time)
        .slice(0, 1000)

      const newestTime = Math.max(...incoming.map(event => event.time || 0))
      if (newestTime > 0)
        cursor = Math.max(1, newestTime - 1)
    }
    else if (cursor === 0) {
      cursor = Math.floor(Date.now() / 1000)
    }
  }
  catch (err) {
    error.value = errorMessage(t('dockerEvents.loadFail'), err)
  }
  finally {
    loading.value = false
    pollingRequest = false
    scheduleNext()
  }
}

async function enableNotifications() {
  if (!('Notification' in window)) {
    message.warning(t('dockerEvents.notificationUnsupported'))
    return
  }
  const permission = await Notification.requestPermission()
  notificationEnabled.value = permission === 'granted'
  if (notificationEnabled.value)
    message.success(t('dockerEvents.notificationEnabled'))
}

function handlePauseToggle() {
  paused.value = !paused.value
}

function clearEvents() {
  events.value = []
  cursor = Math.floor(Date.now() / 1000)
}

function rowClassName(row: DockerResources.DockerEvent): string {
  return isAbnormal(row) ? 'docker-event-abnormal' : ''
}

const columns = computed<DataTableColumns<DockerResources.DockerEvent>>(() => [
  {
    title: t('dockerEvents.time'),
    key: 'time',
    width: 170,
    render(row) {
      return formatUnixTime(row.time)
    },
  },
  {
    title: t('dockerEvents.type'),
    key: 'type',
    width: 100,
    render(row) {
      return h(NTag, { size: 'small' }, { default: () => row.type || '-' })
    },
  },
  {
    title: t('dockerEvents.action'),
    key: 'action',
    width: 180,
    render(row) {
      return h(NTag, {
        size: 'small',
        type: isAbnormal(row) ? 'error' : 'info',
      }, { default: () => row.action || '-' })
    },
  },
  {
    title: t('dockerEvents.actor'),
    key: 'actor',
    minWidth: 180,
    render(row) {
      return h('div', [
        h('div', row.actorName || '-'),
        h('div', { class: 'font-mono text-xs text-gray-500' }, (row.actorId || '').slice(0, 16)),
      ])
    },
  },
  {
    title: t('dockerEvents.attributes'),
    key: 'attributes',
    minWidth: 220,
    render(row) {
      const entries = Object.entries(row.attributes || {})
      if (!entries.length)
        return '-'
      return h(NEllipsis, { lineClamp: 2 }, {
        default: () => entries.map(([key, value]) => `${key}=${value}`).join('  '),
      })
    },
  },
])

watch(() => props.active, (active) => {
  if (active && !paused.value)
    loadEvents()
  else
    clearTimer()
})

watch(paused, (value) => {
  if (value)
    clearTimer()
  else if (props.active)
    loadEvents()
})

onMounted(() => {
  if (props.active)
    loadEvents()
})

onUnmounted(clearTimer)
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <NFlex justify="space-between" align="center" wrap class="mb-3">
      <div>
        <div class="text-base font-bold">
          {{ t('dockerEvents.title') }}
        </div>
        <div class="text-xs text-gray-500">
          {{ t('dockerEvents.subtitle') }}
        </div>
      </div>
      <NFlex :size="8" wrap>
        <NSelect
          v-model:value="typeFilter"
          size="small"
          :options="typeOptions"
          style="width: 150px;"
        />
        <NButton size="small" :loading="loading" @click="loadEvents">
          {{ t('common.refresh') }}
        </NButton>
        <NButton size="small" @click="handlePauseToggle">
          {{ paused ? t('dockerEvents.resume') : t('dockerEvents.pause') }}
        </NButton>
        <NButton size="small" @click="enableNotifications">
          {{ t('dockerEvents.notifications') }}
        </NButton>
        <NButton size="small" @click="clearEvents">
          {{ t('dockerEvents.clear') }}
        </NButton>
      </NFlex>
    </NFlex>

    <NAlert v-if="error" type="error" :bordered="false" class="mb-3">
      {{ error }}
    </NAlert>

    <div class="min-h-0 flex-1">
      <NDataTable
        class="h-full"
        flex-height
        :bordered="false"
        size="small"
        :columns="columns"
        :data="filteredEvents"
        :scroll-x="960"
        :pagination="false"
        :row-class-name="rowClassName"
      />
    </div>
  </div>
</template>

<style scoped>
:deep(.docker-event-abnormal td) {
  background-color: rgba(208, 48, 80, 0.06);
}
</style>
