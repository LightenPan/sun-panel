<script setup lang="ts">
import { computed, h, onMounted, ref, watch } from 'vue'
import type { DataTableColumns } from 'naive-ui'
import {
  NAlert, NButton, NDataTable, NFlex, NInput, NModal, NSpin,
  useDialog, useMessage,
} from 'naive-ui'
import { formatBytes, formatDateTime } from '../resourceUtils'
import {
  deleteContainerFile,
  getContainerFiles,
  mkdirContainerDirectory,
  readContainerFile,
  renameContainerFile,
  writeContainerFile,
} from '@/api/docker/container'
import { SvgIcon } from '@/components/common'
import { t } from '@/locales'

const props = defineProps<{
  containerId: string
}>()

const message = useMessage()
const dialog = useDialog()

const currentPath = ref('/')
const entries = ref<Docker.Container.FileEntry[]>([])
const loading = ref(false)
const error = ref('')
const uploadInput = ref<HTMLInputElement | null>(null)
const uploadLoading = ref(false)

const mkdirVisible = ref(false)
const mkdirName = ref('')
const mkdirLoading = ref(false)

const renameVisible = ref(false)
const renameTarget = ref<Docker.Container.FileEntry | null>(null)
const renameName = ref('')
const renameLoading = ref(false)

const breadcrumbs = computed(() => {
  const segments = currentPath.value.split('/').filter(Boolean)
  const result = [{ label: '/', path: '/' }]
  let path = ''
  for (const segment of segments) {
    path += `/${segment}`
    result.push({ label: segment, path })
  }
  return result
})

const parentPath = computed(() => {
  const segments = currentPath.value.split('/').filter(Boolean)
  segments.pop()
  return segments.length ? `/${segments.join('/')}` : '/'
})

function joinPath(base: string, name: string) {
  const normalized = base.endsWith('/') ? base.slice(0, -1) : base
  return `${normalized}/${name}`.replace(/\/+/g, '/')
}

function errorText(fallback: string, err: unknown) {
  const msg = (err as { msg?: string })?.msg
  return msg ? `${fallback}: ${msg}` : fallback
}

async function loadFiles(path = currentPath.value) {
  if (!props.containerId)
    return
  loading.value = true
  error.value = ''
  try {
    const { data } = await getContainerFiles<Docker.Container.FileListResponse>(props.containerId, path)
    currentPath.value = data.path || path
    entries.value = data.entries || []
  }
  catch (err) {
    entries.value = []
    error.value = errorText(t('apps.dockerManage.filesLoadFailed'), err)
  }
  finally {
    loading.value = false
  }
}

function openEntry(entry: Docker.Container.FileEntry) {
  if (entry.type === 'directory')
    loadFiles(entry.path)
}

function goParent() {
  if (currentPath.value !== '/')
    loadFiles(parentPath.value)
}

function openMkdir() {
  mkdirName.value = ''
  mkdirVisible.value = true
}

async function submitMkdir() {
  const name = mkdirName.value.trim()
  if (!name) {
    message.warning(t('apps.dockerManage.fileNameRequired'))
    return
  }
  mkdirLoading.value = true
  try {
    await mkdirContainerDirectory(props.containerId, joinPath(currentPath.value, name))
    message.success(t('apps.dockerManage.mkdirSuccess'))
    mkdirVisible.value = false
    await loadFiles()
  }
  catch (err) {
    message.error(errorText(t('apps.dockerManage.mkdirFailed'), err))
  }
  finally {
    mkdirLoading.value = false
  }
}

function openRename(entry: Docker.Container.FileEntry) {
  renameTarget.value = entry
  renameName.value = entry.name
  renameVisible.value = true
}

async function submitRename() {
  if (!renameTarget.value)
    return
  const name = renameName.value.trim()
  if (!name) {
    message.warning(t('apps.dockerManage.fileNameRequired'))
    return
  }
  renameLoading.value = true
  try {
    await renameContainerFile(props.containerId, renameTarget.value.path, name)
    message.success(t('apps.dockerManage.renameSuccess'))
    renameVisible.value = false
    await loadFiles()
  }
  catch (err) {
    message.error(errorText(t('apps.dockerManage.renameFailed'), err))
  }
  finally {
    renameLoading.value = false
  }
}

function confirmDelete(entry: Docker.Container.FileEntry) {
  dialog.warning({
    title: t('common.warning'),
    content: t('apps.dockerManage.fileDeleteConfirm', { name: entry.name }),
    positiveText: t('common.delete'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      try {
        await deleteContainerFile(
          props.containerId,
          entry.path,
          entry.type === 'directory',
        )
        message.success(t('apps.dockerManage.fileDeleteSuccess'))
        await loadFiles()
      }
      catch (err) {
        message.error(errorText(t('apps.dockerManage.fileDeleteFailed'), err))
      }
    },
  })
}

function arrayBufferToBase64(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer)
  const chunks: string[] = []
  const chunkSize = 0x8000
  for (let index = 0; index < bytes.length; index += chunkSize) {
    const chunk = bytes.subarray(index, index + chunkSize)
    chunks.push(String.fromCharCode(...chunk))
  }
  return btoa(chunks.join(''))
}

function base64ToBlob(content: string, name: string): Blob {
  const binary = atob(content)
  const bytes = new Uint8Array(binary.length)
  for (let index = 0; index < binary.length; index++)
    bytes[index] = binary.charCodeAt(index)
  return new Blob([bytes], { type: guessContentType(name) })
}

function guessContentType(name: string): string {
  if (name.endsWith('.json'))
    return 'application/json'
  if (name.endsWith('.txt') || name.endsWith('.log') || name.endsWith('.yml') || name.endsWith('.yaml'))
    return 'text/plain;charset=utf-8'
  return 'application/octet-stream'
}

async function uploadFiles(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file)
    return
  if (file.size > 20 * 1024 * 1024) {
    message.warning(t('apps.dockerManage.fileTooLarge'))
    input.value = ''
    return
  }

  uploadLoading.value = true
  try {
    const content = arrayBufferToBase64(await file.arrayBuffer())
    await writeContainerFile({
      id: props.containerId,
      path: currentPath.value,
      name: file.name,
      encoding: 'base64',
      content,
      overwrite: true,
    })
    message.success(t('apps.dockerManage.uploadSuccess'))
    await loadFiles()
  }
  catch (err) {
    message.error(errorText(t('apps.dockerManage.uploadFailed'), err))
  }
  finally {
    uploadLoading.value = false
    input.value = ''
  }
}

async function downloadEntry(entry: Docker.Container.FileEntry) {
  try {
    const { data } = await readContainerFile<Docker.Container.FileReadResponse>(
      props.containerId,
      entry.path,
    )
    const blob = base64ToBlob(data.content, entry.name)
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = entry.name
    link.click()
    URL.revokeObjectURL(link.href)
  }
  catch (err) {
    message.error(errorText(t('apps.dockerManage.downloadFailed'), err))
  }
}

const columns = computed<DataTableColumns<Docker.Container.FileEntry>>(() => [
  {
    title: t('apps.dockerManage.fileName'),
    key: 'name',
    minWidth: 260,
    render(row) {
      return h('button', {
        type: 'button',
        class: 'flex min-w-0 items-center gap-2 text-left',
        onClick: () => openEntry(row),
      }, [
        h(SvgIcon, {
          icon: row.type === 'directory' ? 'tabler:folder' : 'tabler:file',
          class: row.type === 'directory' ? 'text-amber-500' : 'text-slate-500',
        }),
        h('span', { class: 'truncate', title: row.name }, row.name),
      ])
    },
  },
  {
    title: t('apps.dockerManage.fileSize'),
    key: 'size',
    width: 110,
    render(row) {
      return row.type === 'directory' ? '-' : formatBytes(row.size)
    },
  },
  {
    title: t('apps.dockerManage.fileMode'),
    key: 'mode',
    width: 130,
    render(row) {
      return h('span', { class: 'font-mono text-xs' }, row.mode || '-')
    },
  },
  {
    title: t('apps.dockerManage.fileModified'),
    key: 'modified',
    width: 180,
    render(row) {
      return formatDateTime(row.modified)
    },
  },
  {
    title: t('common.action'),
    key: 'actions',
    width: 220,
    fixed: 'right',
    render(row) {
      const actions = [
        h(NButton, {
          size: 'tiny',
          quaternary: true,
          onClick: () => openRename(row),
        }, { default: () => t('apps.dockerManage.rename') }),
      ]
      if (row.type !== 'directory') {
        actions.push(h(NButton, {
          size: 'tiny',
          quaternary: true,
          onClick: () => downloadEntry(row),
        }, { default: () => t('common.download') }))
      }
      actions.push(h(NButton, {
        size: 'tiny',
        quaternary: true,
        type: 'error',
        onClick: () => confirmDelete(row),
      }, { default: () => t('common.delete') }))
      return h(NFlex, { size: 4, justify: 'end' }, { default: () => actions })
    },
  },
])

watch(() => props.containerId, () => {
  currentPath.value = '/'
  loadFiles('/')
})

onMounted(() => loadFiles('/'))
</script>

<template>
  <div class="flex min-h-0 flex-col gap-2">
    <NFlex align="center" :size="6" wrap>
      <NButton size="small" :disabled="currentPath === '/'" @click="goParent">
        {{ t('apps.dockerManage.parentDirectory') }}
      </NButton>
      <NButton size="small" @click="openMkdir">
        {{ t('apps.dockerManage.newFolder') }}
      </NButton>
      <NButton size="small" :loading="uploadLoading" @click="uploadInput?.click()">
        {{ t('apps.dockerManage.uploadFile') }}
      </NButton>
      <NButton size="small" :loading="loading" @click="loadFiles()">
        {{ t('common.refresh') }}
      </NButton>
      <input
        ref="uploadInput"
        type="file"
        class="hidden"
        @change="uploadFiles"
      >
    </NFlex>

    <div class="flex flex-wrap items-center gap-1 text-sm">
      <template v-for="(item, index) in breadcrumbs" :key="item.path">
        <span v-if="index > 0" class="text-slate-400">/</span>
        <button
          type="button"
          class="rounded px-1 py-0.5 hover:bg-slate-100 hover:text-emerald-600 dark:hover:bg-zinc-700"
          @click="loadFiles(item.path)"
        >
          {{ item.label }}
        </button>
      </template>
    </div>

    <NAlert v-if="error" type="error" :bordered="false">
      {{ error }}
    </NAlert>

    <div class="min-h-[360px] flex-1">
      <NSpin :show="loading" class="h-full" content-style="height: 100%;">
        <NDataTable
          flex-height
          :bordered="false"
          size="small"
          :columns="columns"
          :data="entries"
          :row-key="(row: Docker.Container.FileEntry) => row.path"
          :scroll-x="980"
          :pagination="false"
          style="height: calc(100vh - 390px); min-height: 360px;"
        />
      </NSpin>
    </div>

    <NModal
      v-model:show="mkdirVisible"
      preset="card"
      :title="t('apps.dockerManage.newFolder')"
      style="width: 420px; max-width: 92vw;"
    >
      <NInput
        v-model:value="mkdirName"
        :placeholder="t('apps.dockerManage.fileNamePlaceholder')"
        @keyup.enter="submitMkdir"
      />
      <template #footer>
        <NFlex justify="end">
          <NButton :disabled="mkdirLoading" @click="mkdirVisible = false">
            {{ t('common.cancel') }}
          </NButton>
          <NButton type="primary" :loading="mkdirLoading" @click="submitMkdir">
            {{ t('common.confirm') }}
          </NButton>
        </NFlex>
      </template>
    </NModal>

    <NModal
      v-model:show="renameVisible"
      preset="card"
      :title="t('apps.dockerManage.rename')"
      style="width: 420px; max-width: 92vw;"
    >
      <NInput
        v-model:value="renameName"
        :placeholder="t('apps.dockerManage.fileNamePlaceholder')"
        @keyup.enter="submitRename"
      />
      <template #footer>
        <NFlex justify="end">
          <NButton :disabled="renameLoading" @click="renameVisible = false">
            {{ t('common.cancel') }}
          </NButton>
          <NButton type="primary" :loading="renameLoading" @click="submitRename">
            {{ t('common.confirm') }}
          </NButton>
        </NFlex>
      </template>
    </NModal>
  </div>
</template>
