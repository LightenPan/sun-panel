<script setup lang="ts">
import { computed, h, onActivated, onDeactivated, onMounted, onUnmounted, ref, watch } from 'vue'
import type { DataTableColumns, DataTableRowKey } from 'naive-ui'
import {
  NAlert, NButton, NDataTable, NEllipsis, NInput, NSelect,
  NSwitch, NTag, useDialog, useMessage,
} from 'naive-ui'
import { useDockerStore } from '../../store/docker'
import ContainerDetail from './ContainerDetail.vue'
import CreateContainer from './CreateContainer.vue'
import RecreateContainer from './RecreateContainer.vue'
import ResourceUsage from './ResourceUsage.vue'
import { RowAction, RowName } from './table'
import { execContainerAction } from '@/api/docker/container'
import { DockerContainerInfoState } from '@/enums/docker'
import {
  PanelCardType, PanelItemIconTypeEnum, PanelItemOpenMethodEnum,
} from '@/enums'
import { useDomainLinks } from '@/hooks/useDomainLinks'
import { useTriggerUpdateItemData } from '@/hooks/useTriggerUpdateItemData'
import { t } from '@/locales'
import { EditItem } from '@/views/home/components'

const dockerState = useDockerStore()
const domainLinks = useDomainLinks()
const message = useMessage()
const dialog = useDialog()

const checkedRowKeys = ref<DataTableRowKey[]>([])
const searchKeyword = ref('')
const stateFilter = ref('all')
const projectFilter = ref('all')
const autoRefresh = ref(true)
const refreshIntervalSec = ref(5)
const actionLoadingIds = ref<string[]>([])
const bulkLoading = ref(false)

const createShow = ref(false)
const recreateShow = ref(false)
const recreateTarget = ref<Docker.Container.Info | null>(null)

const detailShow = ref(false)
const detailContainerId = ref('')
const detailInitialTab = ref('overview')

const editItemInfo = ref<Panel.Info | null>(null)
const editItemInfoShow = ref(false)

const stateOptions = [
  { label: t('apps.dockerManage.allStates'), value: 'all' },
  { label: t('apps.dockerManage.running'), value: DockerContainerInfoState.running },
  { label: t('apps.dockerManage.exited'), value: DockerContainerInfoState.exited },
  { label: t('apps.dockerManage.paused'), value: DockerContainerInfoState.paused },
  { label: t('apps.dockerManage.created'), value: DockerContainerInfoState.created },
  { label: t('apps.dockerManage.restarting'), value: DockerContainerInfoState.restarting },
  { label: t('apps.dockerManage.dead'), value: DockerContainerInfoState.dead },
]

const intervalOptions = [
  { label: '2s', value: 2 },
  { label: '5s', value: 5 },
  { label: '10s', value: 10 },
  { label: '30s', value: 30 },
]

const projectOptions = computed(() => [
  { label: t('apps.dockerManage.allProjects'), value: 'all' },
  ...dockerState.composeProjects.map(project => ({ label: project, value: project })),
])

const filteredContainers = computed(() => {
  const keyword = searchKeyword.value.trim().toLowerCase()
  return dockerState.containerList.filter((item) => {
    if (stateFilter.value !== 'all' && item.state !== stateFilter.value)
      return false
    if (projectFilter.value !== 'all' && item.composeProject !== projectFilter.value)
      return false
    if (!keyword)
      return true
    return [
      item.name,
      item.image,
      item.id,
      item.composeProject,
      item.composeService,
      item.status,
    ].some(value => value?.toLowerCase().includes(keyword))
  })
})

const selectedIds = computed(() => checkedRowKeys.value.map(id => String(id)))

const lastUpdatedText = computed(() => {
  if (!dockerState.lastRefreshAt)
    return '-'
  return new Date(dockerState.lastRefreshAt).toLocaleTimeString()
})

let refreshTimer: ReturnType<typeof setInterval> | null = null
let activatedOnce = false

function stateLabel(state: string) {
  const labels: Record<string, string> = {
    [DockerContainerInfoState.created]: t('apps.dockerManage.created'),
    [DockerContainerInfoState.restarting]: t('apps.dockerManage.restarting'),
    [DockerContainerInfoState.removing]: t('apps.dockerManage.removing'),
    [DockerContainerInfoState.paused]: t('apps.dockerManage.paused'),
    [DockerContainerInfoState.exited]: t('apps.dockerManage.exited'),
    [DockerContainerInfoState.dead]: t('apps.dockerManage.dead'),
    [DockerContainerInfoState.running]: t('apps.dockerManage.running'),
  }
  return labels[state] || t('apps.dockerManage.unknown')
}

function stateTagType(state: string): 'default' | 'success' | 'error' | 'warning' | 'info' {
  if (state === DockerContainerInfoState.running)
    return 'success'
  if (state === DockerContainerInfoState.dead || state === DockerContainerInfoState.error)
    return 'error'
  if (state === DockerContainerInfoState.restarting || state === DockerContainerInfoState.paused)
    return 'warning'
  if (state === DockerContainerInfoState.created)
    return 'info'
  return 'default'
}

function isRowLoading(id: string) {
  return actionLoadingIds.value.includes(id)
}

function markRowsLoading(ids: string[], loading: boolean) {
  if (loading) {
    actionLoadingIds.value = [...new Set([...actionLoadingIds.value, ...ids])]
    return
  }
  const idSet = new Set(ids)
  actionLoadingIds.value = actionLoadingIds.value.filter(id => !idSet.has(id))
}

function setupTimer() {
  if (refreshTimer) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
  if (!autoRefresh.value)
    return
  refreshTimer = setInterval(() => {
    dockerState.refreshContainerList(true)
  }, refreshIntervalSec.value * 1000)
}

async function refreshAll(silent = false, force = false) {
  await dockerState.refreshContainerList(silent, force)
}

async function executeAction(ids: string[], action: Docker.Container.Action) {
  if (!ids.length)
    return

  bulkLoading.value = ids.length > 1
  markRowsLoading(ids, true)
  try {
    const res = await execContainerAction<Docker.Container.ActionResponse>({
      ids,
      action,
      force: action === 'remove',
      removeVolumes: false,
    })
    const results = res.data.results || []
    const failed = results.filter(item => !item.success)
    if (failed.length) {
      message.warning(t('apps.dockerManage.actionPartial', {
        success: results.length - failed.length,
        failed: failed.length,
      }))
    }
    else {
      message.success(t('apps.dockerManage.actionSuccess', { count: ids.length }))
    }
    refreshAll(true, true)
  }
  catch (error) {
    message.error(`${t('common.failed')}: ${(error as { msg?: string })?.msg || t('common.failed')}`)
  }
  finally {
    markRowsLoading(ids, false)
    bulkLoading.value = false
  }
}

function confirmRemove(ids: string[]) {
  if (!ids.length)
    return
  dialog.warning({
    title: t('common.warning'),
    content: t('apps.dockerManage.removeConfirm', { count: ids.length }),
    positiveText: t('common.delete'),
    negativeText: t('common.cancel'),
    onPositiveClick: () => executeAction(ids, 'remove'),
  })
}

function handleRowAction(row: Docker.Container.Info, action: Docker.Container.Action) {
  if (action === 'remove') {
    confirmRemove([row.id])
    return
  }
  executeAction([row.id], action)
}

function handleBulkAction(action: Docker.Container.Action) {
  if (action === 'remove') {
    confirmRemove(selectedIds.value)
    return
  }
  executeAction(selectedIds.value, action)
}

function openDetail(row: Docker.Container.Info, tab = 'overview') {
  detailContainerId.value = row.id
  detailInitialTab.value = tab
  detailShow.value = true
}

function openDetailById(id: string, tab = 'overview') {
  detailContainerId.value = id
  detailInitialTab.value = tab
  detailShow.value = true
}

function openRecreate(row: Docker.Container.Info) {
  recreateTarget.value = row
  recreateShow.value = true
}

function addToGroupCard(row: Docker.Container.Info) {
  editItemInfo.value = {
    title: row.name,
    icon: {
      text: row.name,
      itemType: PanelItemIconTypeEnum.url,
    },
    cardType: PanelCardType.Docker,
    openMethod: PanelItemOpenMethodEnum.newTab,
    url: '',
    expandParam: {
      containerId: row.id,
      containerName: row.name,
    },
  }
  editItemInfoShow.value = true
}

function handleEditSuccess() {
  editItemInfoShow.value = false
  useTriggerUpdateItemData().triggerUpdate()
}

function clearSelection() {
  checkedRowKeys.value = []
}

const columns = computed<DataTableColumns<Docker.Container.Info>>(() => [
  {
    type: 'selection',
    fixed: 'left',
  },
  {
    title: t('apps.dockerManage.containerName'),
    key: 'name',
    minWidth: 280,
    sorter: 'default',
    render(row) {
      return h(RowName, { value: row })
    },
  },
  {
    title: t('apps.dockerManage.state'),
    align: 'center',
    key: 'state',
    width: 100,
    sorter: 'default',
    render(row) {
      return h(
        NTag,
        {
          type: stateTagType(row.state),
          bordered: false,
          round: true,
          size: 'small',
          title: row.status,
        },
        { default: () => stateLabel(row.state) },
      )
    },
  },
  {
    title: t('apps.dockerManage.resourceOverview'),
    key: 'resource',
    width: 230,
    render(row) {
      return h(ResourceUsage, {
        stats: dockerState.containerRuningStats[row.id],
      })
    },
  },
  {
    title: t('apps.dockerManage.ports'),
    key: 'ports',
    width: 210,
    render(row) {
      const ports = (row.ports || []).filter(item => item.publicPort || item.privatePort)
      if (!ports.length)
        return '-'
      return h(
        NEllipsis,
        { lineClamp: 2 },
        {
          default: () => ports.map(item => h(
            NTag,
            {
              size: 'tiny',
              type: 'info',
              style: 'margin: 0 2px 2px 0;',
              title: `(${item.type}) ${item.ip}:${item.publicPort} => ${item.privatePort}`,
            },
            item.publicPort
              ? `${item.publicPort} -> ${item.privatePort}/${item.type}`
              : `${item.privatePort}/${item.type}`,
          )),
        },
      )
    },
  },
  {
    title: t('apps.dockerManage.action'),
    key: 'action',
    fixed: 'right',
    width: 120,
    align: 'center',
    render(row) {
      return h(RowAction, {
        value: row,
        loading: isRowLoading(row.id),
        onAction: (action: Docker.Container.Action) => handleRowAction(row, action),
        onDetail: () => openDetail(row),
        onLogs: () => openDetail(row, 'logs'),
        onTerminal: () => openDetail(row, 'terminal'),
        onFiles: () => openDetail(row, 'files'),
        onRecreate: () => openRecreate(row),
        onDelete: () => confirmRemove([row.id]),
        onAdd: () => addToGroupCard(row),
      })
    },
  },
])

watch(filteredContainers, (rows) => {
  const available = new Set(rows.map(row => row.id))
  checkedRowKeys.value = checkedRowKeys.value.filter((id) => {
    return available.has(String(id))
  })
})

watch([autoRefresh, refreshIntervalSec], setupTimer)

onMounted(async () => {
  await refreshAll()
  setupTimer()
})

onActivated(() => {
  if (!activatedOnce) {
    activatedOnce = true
    return
  }
  refreshAll(true)
  setupTimer()
})

onDeactivated(() => {
  if (refreshTimer) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
})

onUnmounted(() => {
  if (refreshTimer)
    clearInterval(refreshTimer)
})

defineExpose({
  openDetailById,
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-2 overflow-hidden">
    <NAlert type="info" closable>
      {{ t('apps.dockerManage.alertText') }}
    </NAlert>

    <NAlert v-if="dockerState.refreshContainerListErrorMsg" type="error" closable>
      {{ dockerState.refreshContainerListErrorMsg }}
      <a target="_blank" class="text-lime-600" :href="domainLinks.faqLinkWithLang('docker_run_error')">
        [{{ t('common.viewSolution') }}]
      </a>
    </NAlert>

    <NAlert v-if="dockerState.refreshContainerStatsErrorMsg" type="warning" closable>
      {{ dockerState.refreshContainerStatsErrorMsg }}
    </NAlert>

    <div class="flex shrink-0 flex-wrap items-center gap-2">
      <NInput
        v-model:value="searchKeyword"
        clearable
        :placeholder="t('apps.dockerManage.searchPlaceholder')"
        style="width: 220px;"
      />
      <NSelect v-model:value="stateFilter" :options="stateOptions" style="width: 120px;" />
      <NSelect v-model:value="projectFilter" :options="projectOptions" style="width: 150px;" />
      <NButton :loading="dockerState.isLoading" @click="refreshAll()">
        {{ t('common.refresh') }}
      </NButton>
      <NSwitch v-model:value="autoRefresh" size="small" />
      <span class="text-xs text-slate-500">{{ t('apps.dockerManage.autoRefresh') }}</span>
      <NSelect
        v-model:value="refreshIntervalSec"
        :options="intervalOptions"
        :disabled="!autoRefresh"
        style="width: 80px;"
      />
      <span class="text-xs text-slate-400">
        {{ t('apps.dockerManage.lastUpdated') }}: {{ lastUpdatedText }}
      </span>
      <NButton type="primary" class="ml-auto" @click="createShow = true">
        {{ t('apps.dockerManage.createContainer') }}
      </NButton>
    </div>

    <div
      v-if="selectedIds.length"
      class="flex shrink-0 flex-wrap items-center gap-2 rounded-lg border border-slate-200 bg-white px-3 py-2 dark:border-zinc-700 dark:bg-zinc-800"
    >
      <span class="text-sm">
        {{ t('apps.dockerManage.selectedCount', { count: selectedIds.length }) }}
      </span>
      <NButton size="small" :loading="bulkLoading" @click="handleBulkAction('start')">
        {{ t('apps.dockerManage.start') }}
      </NButton>
      <NButton size="small" :loading="bulkLoading" @click="handleBulkAction('stop')">
        {{ t('apps.dockerManage.stop') }}
      </NButton>
      <NButton size="small" :loading="bulkLoading" @click="handleBulkAction('restart')">
        {{ t('apps.dockerManage.restart') }}
      </NButton>
      <NButton size="small" :loading="bulkLoading" @click="handleBulkAction('pause')">
        {{ t('apps.dockerManage.pause') }}
      </NButton>
      <NButton size="small" :loading="bulkLoading" @click="handleBulkAction('unpause')">
        {{ t('apps.dockerManage.unpause') }}
      </NButton>
      <NButton size="small" type="error" :loading="bulkLoading" @click="handleBulkAction('remove')">
        {{ t('common.delete') }}
      </NButton>
      <NButton size="small" quaternary @click="clearSelection">
        {{ t('apps.dockerManage.clearSelection') }}
      </NButton>
    </div>

    <div class="min-h-0 flex-1">
      <NDataTable
        v-model:checked-row-keys="checkedRowKeys"
        flex-height
        :bordered="false"
        size="small"
        :data="filteredContainers"
        :columns="columns"
        :loading="dockerState.isLoading"
        :row-key="(row: Docker.Container.Info) => row.id"
        :scroll-x="1050"
        style="height: 100%;"
      />
    </div>

    <CreateContainer v-model:show="createShow" @created="refreshAll(true, true)" />
    <RecreateContainer
      v-model:show="recreateShow"
      :container="recreateTarget"
      @recreated="refreshAll(true, true)"
    />
    <ContainerDetail
      v-model:show="detailShow"
      :container-id="detailContainerId"
      :initial-tab="detailInitialTab"
    />
    <EditItem
      v-model:visible="editItemInfoShow"
      :item-info="editItemInfo"
      is-out-add
      @done="handleEditSuccess"
    />
  </div>
</template>

<style scoped>
:deep(.add-card:hover) {
  color: var(--n-color-target);
}

:deep(.add-card) {
  transition: color 0.3s ease;
}
</style>
