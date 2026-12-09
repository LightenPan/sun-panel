<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import {
  NAlert, NButton, NFlex, NModal, NSelect, NSpin, NSwitch, useMessage,
} from 'naive-ui'
import { logs as getComposeLogs } from '@/api/docker/compose'
import { t } from '@/locales'

const props = defineProps<{
  show: boolean
  projectName: string
}>()

const emit = defineEmits<{
  (e: 'update:show', show: boolean): void
}>()

const message = useMessage()
const visible = computed({
  get: () => props.show,
  set: (show: boolean) => emit('update:show', show),
})

const logsLoading = ref(false)
const logsError = ref('')
const logsServices = ref<DockerResources.ComposeServiceLogs[]>([])
const logsSince = ref('')
const logsTail = ref(200)
const logsFollow = ref(false)
const logsEl = ref<HTMLElement | null>(null)
const tailOptions = [
  { label: '100', value: 100 },
  { label: '200', value: 200 },
  { label: '500', value: 500 },
  { label: '1000', value: 1000 },
  { label: '2000', value: 2000 },
]

let pollTimer: ReturnType<typeof setInterval> | null = null
let requestSeq = 0
let polling = false

function errorText(fallback: string, error: unknown) {
  const msg = (error as { msg?: string })?.msg
  return msg ? `${fallback}: ${msg}` : fallback
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function startPolling() {
  stopPolling()
  if (!logsFollow.value)
    return
  pollTimer = setInterval(() => {
    loadLogs(false)
  }, 1500)
}

function mergeServices(
  current: DockerResources.ComposeServiceLogs[],
  incoming: DockerResources.ComposeServiceLogs[],
) {
  const map = new Map<string, DockerResources.ComposeServiceLogs>()
  for (const item of current) {
    map.set(item.containerId, {
      ...item,
      lines: [...(item.lines || [])],
    })
  }
  for (const item of incoming) {
    const existing = map.get(item.containerId)
    if (!existing) {
      map.set(item.containerId, {
        ...item,
        lines: [...(item.lines || [])],
      })
      continue
    }
    existing.service = item.service
    existing.error = item.error || ''
    existing.lines = [...existing.lines, ...(item.lines || [])].slice(-5000)
  }
  return Array.from(map.values()).sort((left, right) => left.service.localeCompare(right.service))
}

function scrollToBottom() {
  nextTick(() => {
    if (logsEl.value)
      logsEl.value.scrollTop = logsEl.value.scrollHeight
  })
}

async function loadLogs(reset = true) {
  if (!props.show || !props.projectName || polling)
    return
  if (!reset && logsLoading.value)
    return

  polling = true
  const seq = ++requestSeq
  logsLoading.value = reset
  logsError.value = ''

  try {
    const { data } = await getComposeLogs<DockerResources.ComposeLogsResponse>(
      props.projectName,
      reset ? logsTail.value : 200,
      reset ? '' : logsSince.value,
      true,
    )
    if (seq !== requestSeq)
      return
    const incoming = data?.services || []
    if (reset) {
      logsServices.value = mergeServices([], incoming)
      logsSince.value = data?.nextSince || ''
    }
    else {
      logsServices.value = mergeServices(logsServices.value, incoming)
      logsSince.value = data?.nextSince || logsSince.value
    }
    if (logsFollow.value)
      scrollToBottom()
  }
  catch (err) {
    if (seq === requestSeq)
      logsError.value = errorText(t('dockerCompose.logsLoadFail'), err)
  }
  finally {
    if (seq === requestSeq)
      logsLoading.value = false
    polling = false
  }
}

function openLogs() {
  logsServices.value = []
  logsSince.value = ''
  logsError.value = ''
  loadLogs(true)
}

async function copyLogs() {
  const text = logsServices.value
    .map(service => `== ${service.service} ==\n${(service.lines || []).join('\n')}`)
    .join('\n\n')
  if (!text) {
    message.warning(t('dockerCompose.logsEmpty'))
    return
  }
  try {
    await navigator.clipboard.writeText(text)
    message.success(t('apps.dockerManage.copySuccess'))
  }
  catch {
    message.error(t('common.failed'))
  }
}

function downloadLogs() {
  const text = logsServices.value
    .map(service => `== ${service.service} ==\n${(service.lines || []).join('\n')}`)
    .join('\n\n')
  if (!text) {
    message.warning(t('dockerCompose.logsEmpty'))
    return
  }
  const blob = new Blob([text], { type: 'text/plain;charset=utf-8' })
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = `${props.projectName}-compose-logs.txt`
  link.click()
  URL.revokeObjectURL(link.href)
}

watch(() => props.show, (show) => {
  if (show)
    openLogs()
  else {
    stopPolling()
    requestSeq++
  }
})

watch(logsFollow, (follow) => {
  if (follow) {
    loadLogs(false)
    startPolling()
  }
  else {
    stopPolling()
  }
})

watch(logsTail, () => {
  if (props.show && !logsFollow.value)
    loadLogs(true)
})

onUnmounted(() => {
  stopPolling()
  requestSeq++
})
</script>

<template>
  <NModal
    v-model:show="visible"
    preset="card"
    :title="t('dockerCompose.logsTitle', { name: projectName })"
    style="width: min(1000px, 96vw);"
  >
    <div class="flex max-h-[68vh] flex-col gap-3">
      <NFlex align="center" :size="8" wrap>
        <NSelect
          v-model:value="logsTail"
          size="small"
          :options="tailOptions"
          style="width: 110px;"
        />
        <span class="text-xs text-slate-500">{{ t('dockerCompose.followLogs') }}</span>
        <NSwitch v-model:value="logsFollow" size="small" />
        <NButton size="small" :loading="logsLoading" @click="loadLogs(true)">
          {{ t('common.refresh') }}
        </NButton>
        <NButton size="small" :disabled="!logsServices.length" @click="copyLogs">
          {{ t('dockerCompose.copyLogs') }}
        </NButton>
        <NButton size="small" :disabled="!logsServices.length" @click="downloadLogs">
          {{ t('dockerCompose.downloadLogs') }}
        </NButton>
      </NFlex>

      <NAlert v-if="logsError" type="error" :bordered="false">
        {{ logsError }}
      </NAlert>

      <NSpin :show="logsLoading" class="min-h-0 flex-1" content-style="min-height: 280px;">
        <div
          ref="logsEl"
          class="max-h-[58vh] space-y-3 overflow-auto rounded-lg bg-slate-50 p-3 dark:bg-zinc-900"
        >
          <div
            v-for="service in logsServices"
            :key="service.containerId"
            class="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-zinc-700 dark:bg-zinc-800"
          >
            <div class="flex items-center justify-between border-b border-slate-200 px-3 py-2 text-xs font-bold dark:border-zinc-700">
              <span>{{ service.service || service.containerId.slice(0, 12) }}</span>
              <span class="font-mono font-normal text-slate-400">{{ service.containerId.slice(0, 12) }}</span>
            </div>
            <NAlert v-if="service.error" type="error" :bordered="false" class="m-2">
              {{ service.error }}
            </NAlert>
            <pre
              v-else
              class="max-h-[280px] overflow-auto whitespace-pre-wrap break-all bg-[#111318] p-3 text-xs leading-5 text-slate-200"
            >{{ service.lines?.join('\n') || t('dockerCompose.logsEmpty') }}</pre>
          </div>
          <div v-if="!logsServices.length && !logsLoading" class="py-10 text-center text-sm text-slate-400">
            {{ t('dockerCompose.logsEmpty') }}
          </div>
        </div>
      </NSpin>
    </div>
  </NModal>
</template>
