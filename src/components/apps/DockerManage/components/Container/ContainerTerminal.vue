<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { NButton, NFlex, NSelect, NTag, useMessage } from 'naive-ui'
import { FitAddon } from '@xterm/addon-fit'
import { Terminal } from '@xterm/xterm'
import '@xterm/xterm/css/xterm.css'
import { getContainerExecWebSocketURL } from '@/api/docker/container'
import { useAuthStore } from '@/store'
import { t } from '@/locales'

const props = withDefaults(defineProps<{
  containerId: string
  active?: boolean
}>(), {
  active: true,
})

const authStore = useAuthStore()
const message = useMessage()

const terminalEl = ref<HTMLElement | null>(null)
const shell = ref('/bin/sh')
const status = ref<'disconnected' | 'connecting' | 'connected' | 'error'>('disconnected')
const error = ref('')
const shellOptions = [
  { label: '/bin/sh', value: '/bin/sh' },
  { label: '/bin/bash', value: '/bin/bash' },
]

let terminal: Terminal | null = null
let fitAddon: FitAddon | null = null
let socket: WebSocket | null = null
let resizeObserver: ResizeObserver | null = null
let dataDisposable: { dispose: () => void } | null = null
let resizeDisposable: { dispose: () => void } | null = null

const statusText = computed(() => {
  const labels = {
    disconnected: t('apps.dockerManage.terminalDisconnected'),
    connecting: t('apps.dockerManage.terminalConnecting'),
    connected: t('apps.dockerManage.terminalConnected'),
    error: t('apps.dockerManage.terminalError'),
  }
  return labels[status.value]
})

const statusType = computed(() => {
  if (status.value === 'connected')
    return 'success'
  if (status.value === 'connecting')
    return 'warning'
  if (status.value === 'error')
    return 'error'
  return 'default'
})

function fitTerminal() {
  if (!fitAddon || !terminalEl.value || terminalEl.value.offsetWidth <= 0)
    return
  try {
    fitAddon.fit()
  }
  catch {
    // terminal may be hidden while switching tabs
  }
}

function sendResize() {
  if (!socket || socket.readyState !== WebSocket.OPEN || !terminal)
    return
  socket.send(JSON.stringify({
    type: 'resize',
    cols: terminal.cols,
    rows: terminal.rows,
  }))
}

function ensureTerminal() {
  if (terminal || !terminalEl.value)
    return

  terminal = new Terminal({
    cursorBlink: true,
    convertEol: true,
    fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", monospace',
    fontSize: 13,
    lineHeight: 1.25,
    scrollback: 5000,
    theme: {
      background: '#111318',
      foreground: '#e5e7eb',
      cursor: '#22c55e',
      selectionBackground: '#334155',
    },
  })
  fitAddon = new FitAddon()
  terminal.loadAddon(fitAddon)
  terminal.open(terminalEl.value)

  dataDisposable = terminal.onData((data) => {
    if (socket && socket.readyState === WebSocket.OPEN)
      socket.send(data)
  })
  resizeDisposable = terminal.onResize(() => sendResize())
  resizeObserver = new ResizeObserver(() => fitTerminal())
  resizeObserver.observe(terminalEl.value)
  nextTick(() => {
    window.setTimeout(fitTerminal, 30)
  })
}

function closeSocket() {
  const current = socket
  socket = null
  if (current && current.readyState < WebSocket.CLOSING)
    current.close()
}

function connect() {
  if (!props.active || !props.containerId)
    return

  closeSocket()
  error.value = ''
  ensureTerminal()
  if (!terminal) {
    error.value = t('apps.dockerManage.terminalInitFailed')
    status.value = 'error'
    return
  }
  if (!authStore.token) {
    error.value = t('apps.dockerManage.terminalTokenMissing')
    status.value = 'error'
    return
  }

  terminal.clear()
  terminal.focus()
  fitTerminal()
  status.value = 'connecting'

  const ws = new WebSocket(
    getContainerExecWebSocketURL(
      authStore.token,
      props.containerId,
      shell.value,
      terminal.cols,
      terminal.rows,
    ),
  )
  ws.binaryType = 'arraybuffer'
  socket = ws

  ws.onopen = () => {
    if (socket !== ws)
      return
    status.value = 'connected'
    fitTerminal()
    sendResize()
    terminal?.focus()
  }

  ws.onmessage = (event) => {
    if (socket !== ws)
      return

    if (typeof event.data === 'string') {
      terminal?.write(event.data)
      return
    }

    if (event.data instanceof ArrayBuffer) {
      terminal?.write(new Uint8Array(event.data))
      return
    }

    if (event.data instanceof Blob) {
      event.data.arrayBuffer().then((buffer) => {
        if (socket === ws)
          terminal?.write(new Uint8Array(buffer))
      })
    }
  }

  ws.onerror = () => {
    if (socket !== ws)
      return
    status.value = 'error'
    error.value = t('apps.dockerManage.terminalConnectFailed')
  }

  ws.onclose = () => {
    if (socket !== ws)
      return
    socket = null
    if (status.value !== 'error')
      status.value = 'disconnected'
  }
}

function disconnect() {
  closeSocket()
  if (status.value !== 'error')
    status.value = 'disconnected'
}

function reconnect() {
  connect()
}

function clearTerminal() {
  terminal?.clear()
}

async function copySelection() {
  const selection = terminal?.getSelection()
  if (!selection) {
    message.warning(t('apps.dockerManage.terminalNoSelection'))
    return
  }
  try {
    await navigator.clipboard.writeText(selection)
    message.success(t('apps.dockerManage.copySuccess'))
  }
  catch {
    message.error(t('common.failed'))
  }
}

function disposeTerminal() {
  disconnect()
  resizeObserver?.disconnect()
  resizeObserver = null
  dataDisposable?.dispose()
  dataDisposable = null
  resizeDisposable?.dispose()
  resizeDisposable = null
  terminal?.dispose()
  terminal = null
  fitAddon = null
}

watch(() => props.active, (active) => {
  if (active) {
    nextTick(connect)
    return
  }
  disconnect()
})

watch(() => props.containerId, () => {
  if (props.active)
    connect()
})

watch(shell, () => {
  if (props.active)
    connect()
})

onMounted(() => {
  if (props.active)
    nextTick(connect)
})

onUnmounted(disposeTerminal)
</script>

<template>
  <div class="flex min-h-0 flex-col gap-2">
    <NFlex align="center" :size="8" wrap>
      <NTag size="small" :type="statusType">
        {{ statusText }}
      </NTag>
      <NSelect
        v-model:value="shell"
        size="small"
        :options="shellOptions"
        style="width: 120px;"
      />
      <NButton size="small" :disabled="status === 'connecting'" @click="reconnect">
        {{ t('apps.dockerManage.terminalReconnect') }}
      </NButton>
      <NButton size="small" @click="clearTerminal">
        {{ t('apps.dockerManage.terminalClear') }}
      </NButton>
      <NButton size="small" @click="copySelection">
        {{ t('apps.dockerManage.terminalCopy') }}
      </NButton>
    </NFlex>

    <NAlert v-if="error" type="error" :bordered="false">
      {{ error }}
    </NAlert>

    <div ref="terminalEl" class="terminal-host rounded-lg bg-[#111318] p-2" />
  </div>
</template>

<style scoped>
.terminal-host {
  height: calc(100vh - 300px);
  min-height: 360px;
  max-height: 720px;
}

:deep(.xterm) {
  height: 100%;
  padding: 2px;
}

:deep(.xterm-viewport) {
  border-radius: 6px;
}
</style>
