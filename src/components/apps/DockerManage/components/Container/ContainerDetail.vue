<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  NAlert, NDrawer, NDrawerContent, NEmpty, NSpin, NTabPane, NTabs, NTag,
} from 'naive-ui'
import ContainerLogs from './ContainerLogs.vue'
import ContainerTerminal from './ContainerTerminal.vue'
import ContainerFiles from './ContainerFiles.vue'
import { getContainerDetail } from '@/api/docker/container'
import { t } from '@/locales'

const props = withDefaults(defineProps<{
  show: boolean
  containerId: string
  initialTab?: string
}>(), {
  initialTab: 'overview',
})

const emit = defineEmits<{
  (e: 'update:show', show: boolean): void
}>()

const activeTab = ref('overview')
const detail = ref<Docker.Container.Detail | null>(null)
const loading = ref(false)
const error = ref('')
let requestSeq = 0

const drawerShow = computed({
  get: () => props.show,
  set: (show: boolean) => emit('update:show', show),
})

const statusType = computed<'default' | 'success' | 'error' | 'warning' | 'info'>(() => {
  switch (detail.value?.state) {
    case 'running':
      return 'success'
    case 'paused':
    case 'restarting':
      return 'warning'
    case 'dead':
      return 'error'
    case 'created':
      return 'info'
    default:
      return 'default'
  }
})

const healthType = computed<'default' | 'success' | 'error' | 'warning'>(() => {
  if (detail.value?.health === 'healthy')
    return 'success'
  if (detail.value?.health === 'unhealthy')
    return 'error'
  if (detail.value?.health === 'starting')
    return 'warning'
  return 'default'
})

const healthText = computed(() => {
  if (!detail.value?.health)
    return ''
  const textMap: Record<string, string> = {
    healthy: t('apps.dockerManage.healthHealthy'),
    unhealthy: t('apps.dockerManage.healthUnhealthy'),
    starting: t('apps.dockerManage.healthStarting'),
    none: t('apps.dockerManage.healthNone'),
  }
  return textMap[detail.value.health] || detail.value.health
})

const envText = computed(() => detail.value?.env?.join('\n') || '-')
const labels = computed(() => Object.entries(detail.value?.labels || {}))

async function loadDetail() {
  if (!props.show || !props.containerId)
    return

  const seq = ++requestSeq
  loading.value = true
  error.value = ''
  try {
    const res = await getContainerDetail<Docker.Container.Detail>(props.containerId)
    if (seq !== requestSeq)
      return
    detail.value = res.data
  }
  catch (err) {
    if (seq !== requestSeq)
      return
    error.value = `${t('apps.dockerManage.detailLoadFailed')}: ${(err as { msg?: string })?.msg || t('common.failed')}`
  }
  finally {
    if (seq === requestSeq)
      loading.value = false
  }
}

watch(() => props.show, (show) => {
  if (show) {
    activeTab.value = props.initialTab || 'overview'
    loadDetail()
  }
  else {
    requestSeq++
  }
})

watch(() => props.containerId, () => {
  detail.value = null
  if (props.show)
    loadDetail()
})

watch(() => props.initialTab, (tab) => {
  if (props.show)
    activeTab.value = tab || 'overview'
})
</script>

<template>
  <NDrawer v-model:show="drawerShow" width="min(720px, 96vw)" placement="right">
    <NDrawerContent
      :title="detail?.name || containerId"
      closable
      body-content-style="height: 100%; display: flex; flex-direction: column;"
    >
      <NSpin :show="loading" class="min-h-0 flex-1">
        <NAlert v-if="error" type="error" :bordered="false" class="mb-3">
          {{ error }}
        </NAlert>

        <NTabs v-model:value="activeTab" type="line" animated class="h-full">
          <NTabPane name="overview" :tab="t('apps.dockerManage.overview')">
            <div v-if="detail" class="space-y-3 overflow-auto pb-3">
              <div class="rounded-xl border border-slate-200 p-3 dark:border-zinc-700">
                <div class="mb-3 flex flex-wrap items-center gap-2">
                  <NTag :type="statusType" :bordered="false">
                    {{ detail.status || detail.state }}
                  </NTag>
                  <NTag v-if="healthText" :type="healthType" :bordered="false">
                    {{ healthText }}
                  </NTag>
                  <span class="text-xs text-slate-500">{{ detail.image }}</span>
                </div>

                <div class="detail-grid">
                  <div>
                    <div class="detail-label">
                      {{ t('apps.dockerManage.containerId') }}
                    </div>
                    <div class="detail-value break-all">
                      {{ detail.id }}
                    </div>
                  </div>
                  <div>
                    <div class="detail-label">
                      {{ t('apps.dockerManage.created') }}
                    </div>
                    <div class="detail-value">
                      {{ detail.created }}
                    </div>
                  </div>
                  <div>
                    <div class="detail-label">
                      {{ t('apps.dockerManage.restartPolicy') }}
                    </div>
                    <div class="detail-value">
                      {{ detail.restartPolicy || '-' }}
                    </div>
                  </div>
                  <div>
                    <div class="detail-label">
                      {{ t('apps.dockerManage.networkMode') }}
                    </div>
                    <div class="detail-value">
                      {{ detail.networkMode || '-' }}
                    </div>
                  </div>
                  <div>
                    <div class="detail-label">
                      {{ t('apps.dockerManage.restartCount') }}
                    </div>
                    <div class="detail-value">
                      {{ detail.restartCount || 0 }}
                    </div>
                  </div>
                  <div class="md:col-span-2">
                    <div class="detail-label">
                      {{ t('apps.dockerManage.command') }}
                    </div>
                    <div class="detail-value break-all">
                      {{ detail.command || '-' }}
                    </div>
                  </div>
                </div>
              </div>

              <div class="rounded-xl border border-slate-200 p-3 dark:border-zinc-700">
                <div class="detail-section-title">
                  {{ t('apps.dockerManage.ports') }}
                </div>
                <div v-if="detail.ports?.length" class="flex flex-wrap gap-1">
                  <NTag v-for="port in detail.ports" :key="`${port.ip}-${port.publicPort}-${port.privatePort}`" size="small">
                    {{ port.publicPort ? `${port.ip}:${port.publicPort} -> ` : '' }}{{ port.privatePort }}/{{ port.type }}
                  </NTag>
                </div>
                <span v-else class="text-xs text-slate-400">-</span>
              </div>

              <div class="rounded-xl border border-slate-200 p-3 dark:border-zinc-700">
                <div class="detail-section-title">
                  {{ t('apps.dockerManage.networks') }}
                </div>
                <div v-if="detail.networks?.length" class="space-y-1 text-sm">
                  <div v-for="network in detail.networks" :key="network.name" class="flex flex-wrap gap-x-4">
                    <span class="font-medium">{{ network.name }}</span>
                    <span class="text-slate-500">{{ network.ipAddress || '-' }}</span>
                    <span class="text-slate-500">{{ network.gateway || '-' }}</span>
                  </div>
                </div>
                <span v-else class="text-xs text-slate-400">-</span>
              </div>

              <div class="rounded-xl border border-slate-200 p-3 dark:border-zinc-700">
                <div class="detail-section-title">
                  {{ t('apps.dockerManage.mounts') }}
                </div>
                <div v-if="detail.mounts?.length" class="space-y-1 text-sm">
                  <div v-for="mount in detail.mounts" :key="`${mount.source}-${mount.destination}`" class="flex flex-wrap gap-x-3">
                    <NTag size="tiny">
                      {{ mount.type }}
                    </NTag>
                    <span>{{ mount.source }}</span>
                    <span>-></span>
                    <span>{{ mount.destination }}</span>
                    <NTag v-if="mount.readOnly" size="tiny" type="warning">
                      {{ t('dockerMarket.readOnly') }}
                    </NTag>
                  </div>
                </div>
                <span v-else class="text-xs text-slate-400">-</span>
              </div>

              <div class="rounded-xl border border-slate-200 p-3 dark:border-zinc-700">
                <div class="detail-section-title">
                  {{ t('apps.dockerManage.environment') }}
                </div>
                <pre class="whitespace-pre-wrap break-all text-xs text-slate-600 dark:text-slate-300">{{ envText }}</pre>
              </div>

              <div class="rounded-xl border border-slate-200 p-3 dark:border-zinc-700">
                <div class="detail-section-title">
                  {{ t('apps.dockerManage.labels') }}
                </div>
                <div v-if="labels.length" class="space-y-1 text-xs">
                  <div v-for="[key, value] in labels" :key="key" class="flex gap-2">
                    <span class="min-w-[180px] font-medium">{{ key }}</span>
                    <span class="break-all text-slate-500">{{ value }}</span>
                  </div>
                </div>
                <span v-else class="text-xs text-slate-400">-</span>
              </div>
            </div>
            <NEmpty v-else :description="error || t('apps.dockerManage.noData')" />
          </NTabPane>

          <NTabPane name="logs" :tab="t('apps.dockerManage.logs')">
            <ContainerLogs v-if="containerId" :container-id="containerId" />
          </NTabPane>

          <NTabPane name="terminal" :tab="t('apps.dockerManage.terminal')">
            <ContainerTerminal
              v-if="drawerShow && activeTab === 'terminal' && containerId"
              :container-id="containerId"
              active
            />
          </NTabPane>

          <NTabPane name="files" :tab="t('apps.dockerManage.files')">
            <ContainerFiles
              v-if="drawerShow && activeTab === 'files' && containerId"
              :container-id="containerId"
            />
          </NTabPane>
        </NTabs>
      </NSpin>
    </NDrawerContent>
  </NDrawer>
</template>

<style scoped>
.detail-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px 20px;
}

.detail-label {
  margin-bottom: 2px;
  font-size: 12px;
  color: var(--n-text-color-3);
}

.detail-value {
  font-size: 13px;
  color: var(--n-text-color-2);
}

.detail-section-title {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
}

@media (max-width: 640px) {
  .detail-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
