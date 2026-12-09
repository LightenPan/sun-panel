<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  NAlert, NButton, NCheckbox, NFlex, NModal, NSpin, NTag, useMessage,
} from 'naive-ui'
import { errorMessage, formatBytes } from '../resourceUtils'
import { getInfo, prune } from '@/api/docker/system'
import { t } from '@/locales'

interface CleanupState extends DockerResources.PruneRequest {}

const message = useMessage()
const loading = ref(false)
const info = ref<DockerResources.SystemInfo | null>(null)
const error = ref('')
const cleanupVisible = ref(false)
const cleanupLoading = ref(false)
const cleanupState = ref<CleanupState>({
  containers: false,
  images: true,
  networks: false,
  volumes: false,
  buildCache: true,
})

const containerTotal = computed(() => info.value?.containers?.total ?? 0)
const containerRunning = computed(() => info.value?.containers?.running ?? 0)
const containerPaused = computed(() => info.value?.containers?.paused ?? 0)
const containerStopped = computed(() => info.value?.containers?.stopped ?? 0)

const diskUsageRows = computed(() => {
  const usage = info.value?.diskUsage
  if (!usage)
    return []
  return [
    { key: 'images', label: t('dockerSystem.images'), value: usage.images },
    { key: 'containers', label: t('dockerSystem.containers'), value: usage.containers },
    { key: 'volumes', label: t('dockerSystem.volumes'), value: usage.volumes },
    { key: 'buildCache', label: t('dockerSystem.buildCache'), value: usage.buildCache },
  ]
})

const summaryCards = computed(() => [
  {
    label: t('dockerSystem.containers'),
    value: containerTotal.value,
    detail: `${t('dockerSystem.running')} ${containerRunning.value}`,
    color: 'text-sky-600',
  },
  {
    label: t('dockerSystem.paused'),
    value: containerPaused.value,
    detail: `${t('dockerSystem.stopped')} ${containerStopped.value}`,
    color: 'text-amber-600',
  },
  {
    label: t('dockerSystem.images'),
    value: info.value?.images ?? 0,
    detail: t('dockerSystem.localResources'),
    color: 'text-violet-600',
  },
  {
    label: t('dockerSystem.networks'),
    value: info.value?.networks ?? 0,
    detail: `${t('dockerSystem.volumes')} ${info.value?.volumes ?? 0}`,
    color: 'text-emerald-600',
  },
])

async function loadInfo() {
  loading.value = true
  error.value = ''
  try {
    const { data } = await getInfo<DockerResources.SystemInfo>()
    info.value = data
  }
  catch (err) {
    info.value = null
    error.value = errorMessage(t('dockerSystem.loadFail'), err)
  }
  finally {
    loading.value = false
  }
}

async function handlePrune() {
  cleanupLoading.value = true
  try {
    const { data } = await prune<DockerResources.PruneResult>({ ...cleanupState.value })
    const reclaimed = typeof data?.spaceReclaimed === 'number'
      ? ` (${formatBytes(data.spaceReclaimed)})`
      : ''
    message.success(`${t('dockerSystem.cleanupSuccess')}${reclaimed}`)
    cleanupVisible.value = false
    await loadInfo()
  }
  catch (err) {
    message.error(errorMessage(t('dockerSystem.cleanupFail'), err))
  }
  finally {
    cleanupLoading.value = false
  }
}

onMounted(loadInfo)
</script>

<template>
  <div class="h-full min-h-0 overflow-auto">
    <NFlex justify="space-between" align="center" class="mb-3">
      <div>
        <div class="text-base font-bold">
          {{ t('dockerSystem.title') }}
        </div>
        <div class="text-xs text-gray-500">
          {{ t('dockerSystem.subtitle') }}
        </div>
      </div>
      <NFlex :size="8">
        <NButton size="small" :loading="loading" @click="loadInfo">
          {{ t('common.refresh') }}
        </NButton>
        <NButton size="small" type="warning" @click="cleanupVisible = true">
          {{ t('dockerSystem.cleanup') }}
        </NButton>
      </NFlex>
    </NFlex>

    <NSpin :show="loading">
      <NAlert v-if="error" type="error" :bordered="false" class="mb-3">
        <div>{{ error }}</div>
        <NButton class="mt-2" size="tiny" @click="loadInfo">
          {{ t('dockerSystem.retry') }}
        </NButton>
      </NAlert>

      <template v-if="info">
        <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
          <div
            v-for="card in summaryCards"
            :key="card.label"
            class="rounded-xl border border-slate-200 bg-slate-50 p-4 dark:border-zinc-700 dark:bg-zinc-800"
          >
            <div class="text-xs text-gray-500">
              {{ card.label }}
            </div>
            <div class="mt-1 text-3xl font-bold" :class="card.color">
              {{ card.value }}
            </div>
            <div class="mt-1 text-xs text-gray-500">
              {{ card.detail }}
            </div>
          </div>
        </div>

        <div class="mt-3 grid grid-cols-1 gap-3 xl:grid-cols-2">
          <div class="rounded-xl border border-slate-200 p-4 dark:border-zinc-700">
            <div class="mb-3 text-sm font-bold">
              {{ t('dockerSystem.systemInfo') }}
            </div>
            <div class="grid grid-cols-2 gap-x-4 gap-y-3 text-sm">
              <div>
                <div class="text-xs text-gray-500">
                  {{ t('dockerSystem.dockerVersion') }}
                </div>
                <NTag size="small">
                  {{ info.version || '-' }}
                </NTag>
              </div>
              <div>
                <div class="text-xs text-gray-500">
                  {{ t('dockerSystem.apiVersion') }}
                </div>
                <div>{{ info.apiVersion || '-' }}</div>
              </div>
              <div>
                <div class="text-xs text-gray-500">
                  {{ t('dockerSystem.osArch') }}
                </div>
                <div>{{ info.os || '-' }} / {{ info.arch || '-' }}</div>
              </div>
              <div>
                <div class="text-xs text-gray-500">
                  {{ t('dockerSystem.cpus') }}
                </div>
                <div>{{ info.cpus || '-' }}</div>
              </div>
              <div>
                <div class="text-xs text-gray-500">
                  {{ t('dockerSystem.memoryTotal') }}
                </div>
                <div>{{ formatBytes(info.memoryTotal) }}</div>
              </div>
              <div>
                <div class="text-xs text-gray-500">
                  {{ t('dockerSystem.running') }}
                </div>
                <div>{{ containerRunning }} / {{ containerTotal }}</div>
              </div>
            </div>
          </div>

          <div class="rounded-xl border border-slate-200 p-4 dark:border-zinc-700">
            <div class="mb-3 text-sm font-bold">
              {{ t('dockerSystem.diskUsage') }}
            </div>
            <div class="space-y-3">
              <div
                v-for="row in diskUsageRows"
                :key="row.key"
                class="rounded-lg bg-slate-50 px-3 py-2 dark:bg-zinc-800"
              >
                <div class="flex items-center justify-between text-sm">
                  <span class="font-medium">{{ row.label }}</span>
                  <span>{{ formatBytes(row.value?.size) }}</span>
                </div>
                <div class="mt-1 flex items-center justify-between text-xs text-gray-500">
                  <span>{{ t('dockerSystem.reclaimable') }}: {{ formatBytes(row.value?.reclaimable) }}</span>
                  <span>{{ row.value?.total || 0 }} {{ t('dockerSystem.items') }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </template>
    </NSpin>

    <NModal
      v-model:show="cleanupVisible"
      preset="card"
      :title="t('dockerSystem.cleanup')"
      style="width: 460px; max-width: 92vw;"
    >
      <div class="space-y-3">
        <NAlert type="warning" :bordered="false">
          {{ t('dockerSystem.cleanupHint') }}
        </NAlert>
        <NCheckbox v-model:checked="cleanupState.images">
          {{ t('dockerSystem.cleanupImages') }}
        </NCheckbox>
        <NCheckbox v-model:checked="cleanupState.containers">
          {{ t('dockerSystem.cleanupContainers') }}
        </NCheckbox>
        <NCheckbox v-model:checked="cleanupState.networks">
          {{ t('dockerSystem.cleanupNetworks') }}
        </NCheckbox>
        <NCheckbox v-model:checked="cleanupState.volumes">
          {{ t('dockerSystem.cleanupVolumes') }}
        </NCheckbox>
        <NCheckbox v-model:checked="cleanupState.buildCache">
          {{ t('dockerSystem.cleanupBuildCache') }}
        </NCheckbox>
      </div>

      <template #footer>
        <NFlex justify="end">
          <NButton :disabled="cleanupLoading" @click="cleanupVisible = false">
            {{ t('common.cancel') }}
          </NButton>
          <NButton type="warning" :loading="cleanupLoading" @click="handlePrune">
            {{ t('common.confirm') }}
          </NButton>
        </NFlex>
      </template>
    </NModal>
  </div>
</template>
