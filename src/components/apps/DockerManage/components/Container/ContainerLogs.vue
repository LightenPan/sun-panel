<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { NAlert, NButton, NFlex, NSelect, NSwitch, useMessage } from 'naive-ui'
import { getContainerLogs } from '@/api/docker/container'
import { t } from '@/locales'

const props = defineProps<{
  containerId: string
}>()

const message = useMessage()
const logsEl = ref<HTMLElement | null>(null)
const lines = ref<string[]>([])
const tail = ref(200)
const follow = ref(false)
const loading = ref(false)
const error = ref('')
const nextSince = ref('')

const tailOptions = [
  { label: '100', value: 100 },
  { label: '200', value: 200 },
  { label: '500', value: 500 },
  { label: '1000', value: 1000 },
  { label: '2000', value: 2000 },
]

let pollTimer: ReturnType<typeof setInterval> | null = null
let requestSeq = 0

function stopFollow() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function startFollow() {
  stopFollow()
  pollTimer = setInterval(() => {
    loadLogs(false)
  }, 1000)
}

function scrollToBottom() {
  nextTick(() => {
    if (logsEl.value)
      logsEl.value.scrollTop = logsEl.value.scrollHeight
  })
}

async function loadLogs(reset = true) {
  if (!props.containerId)
    return
  if (!reset && loading.value)
    return

  const seq = ++requestSeq
  loading.value = true
  error.value = ''

  try {
    const res = await getContainerLogs<Docker.Container.LogsResponse>({
      id: props.containerId,
      tail: reset ? tail.value : 200,
      since: reset ? '' : nextSince.value,
      timestamps: true,
    })

    if (seq !== requestSeq)
      return

    if (reset)
      lines.value = [...(res.data.lines || [])]
    else
      lines.value = [...lines.value, ...(res.data.lines || [])].slice(-5000)

    nextSince.value = res.data.nextSince || nextSince.value
    if (follow.value)
      scrollToBottom()
  }
  catch (err) {
    if (seq !== requestSeq)
      return
    error.value = `${t('apps.dockerManage.logLoadFailed')}: ${(err as { msg?: string })?.msg || t('common.failed')}`
  }
  finally {
    if (seq === requestSeq)
      loading.value = false
  }
}

async function copyLogs() {
  try {
    await navigator.clipboard.writeText(lines.value.join('\n'))
    message.success(t('apps.dockerManage.copySuccess'))
  }
  catch {
    message.error(t('common.failed'))
  }
}

function downloadLogs() {
  const blob = new Blob([lines.value.join('\n')], { type: 'text/plain;charset=utf-8' })
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = `${props.containerId.slice(0, 12)}-logs.txt`
  link.click()
  URL.revokeObjectURL(link.href)
}

watch(follow, async (value) => {
  if (value) {
    if (!nextSince.value)
      await loadLogs(true)
    else
      await loadLogs(false)
    if (!follow.value)
      return
    startFollow()
  }
  else {
    stopFollow()
  }
})

watch(tail, () => {
  if (!follow.value)
    loadLogs(true)
})

watch(() => props.containerId, () => {
  lines.value = []
  nextSince.value = ''
  loadLogs(true)
})

onMounted(() => {
  loadLogs(true)
})

onUnmounted(() => {
  stopFollow()
  requestSeq++
})
</script>

<template>
  <div class="flex min-h-[420px] flex-col gap-2">
    <NFlex align="center" :size="8" wrap>
      <NSelect v-model:value="tail" :options="tailOptions" size="small" style="width: 110px;" />
      <span class="text-xs text-slate-500">{{ t('apps.dockerManage.followLogs') }}</span>
      <NSwitch v-model:value="follow" size="small" />
      <NButton size="small" :loading="loading" @click="loadLogs(true)">
        {{ t('common.refresh') }}
      </NButton>
      <NButton size="small" :disabled="!lines.length" @click="copyLogs">
        {{ t('apps.dockerManage.copyLogs') }}
      </NButton>
      <NButton size="small" :disabled="!lines.length" @click="downloadLogs">
        {{ t('common.download') }}
      </NButton>
    </NFlex>

    <NAlert v-if="error" type="error" :bordered="false">
      {{ error }}
    </NAlert>

    <pre
      ref="logsEl"
      class="min-h-0 flex-1 overflow-auto rounded-lg bg-[#111318] p-3 text-xs leading-5 text-slate-200"
    >{{ lines.join('\n') || t('apps.dockerManage.noLogs') }}</pre>
  </div>
</template>
