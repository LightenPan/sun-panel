<script setup lang="ts">
import type { VNodeChild } from 'vue'
import { computed, h, ref, watch } from 'vue'
import type { DataTableColumns } from 'naive-ui'
import {
  NAlert, NButton, NCheckbox, NDataTable, NEmpty, NFlex, NInput, NModal, NSelect, NSpin, NTag,
} from 'naive-ui'
import { getList as getDockerContainerList } from '@/api/docker/container'
import { getList as getGroupList } from '@/api/panel/itemIconGroup'
import { getListByGroupId } from '@/api/panel/itemIcon'
import { DockerContainerInfoState } from '@/enums/docker'
import { PanelCardType, PanelItemIconTypeEnum, PanelItemOpenMethodEnum } from '@/enums'
import { defaultItemCardBackgroundColor } from '@/utils/defaultData'
import { buildGenericSubFilters, buildSubRouteIconUrl } from '@/utils/cmn/subRoute'
import { t } from '@/locales'

type TagType = 'default' | 'success' | 'error' | 'warning' | 'info'

interface ImportPayload {
  routes: SubRoute.Info[]
  cards: Panel.ItemInfo[]
}

const props = withDefaults(defineProps<{
  visible: boolean
  routes?: SubRoute.Info[]
}>(), {
  routes: () => [],
})

const emit = defineEmits<Emit>()

interface Emit {
  (e: 'update:visible', visible: boolean): void
  (e: 'imported', payload: ImportPayload): void
}

const COMMON_WEB_PORTS = [80, 8080, 3000, 8000, 5000, 8888, 9000, 4000]

const show = computed({
  get: () => props.visible,
  set: (value: boolean) => emit('update:visible', value),
})

const containers = ref<Docker.Container.Info[]>([])
const loading = ref(false)
const loadError = ref('')
const checkedRowKeys = ref<Array<string | number>>([])
const portChoices = ref<Record<string, number>>({})
const manualTargets = ref<Record<string, string>>({})
const autoSubFilter = ref(true)
const groups = ref<Panel.ItemGroupInfo[]>([])
const groupsLoading = ref(false)
const groupsError = ref('')
const addToDesktop = ref(true)
const selectedGroupId = ref<number | null>(null)
const groupItems = ref<Panel.ItemInfo[]>([])

const selectedContainers = computed(() => {
  const checked = new Set(checkedRowKeys.value)
  return containers.value.filter(row => checked.has(row.id))
})

const selectedCount = computed(() => selectedContainers.value.length)

const groupOptions = computed(() => groups.value.map(group => ({
  label: group.title || group.onlyName || `#${group.id}`,
  value: group.id as number,
})))

const canImport = computed(() =>
  selectedCount.value > 0
  && selectedContainers.value.every(row => canImportRow(row))
  && (!addToDesktop.value || (!!selectedGroupId.value && !groupsLoading.value)),
)

const hasInvalidSelection = computed(() =>
  selectedContainers.value.some(row => !canImportRow(row)),
)

const selectedPathMap = computed<Record<string, string>>(() => {
  const used = new Set(props.routes.map(route => route.path))
  const map: Record<string, string> = {}
  for (const row of selectedContainers.value)
    map[row.id] = nextUniquePath(slugify(row.name), used)
  return map
})

function errorText(fallback: string, error: unknown): string {
  const msg = (error as { msg?: string })?.msg
  return msg ? `${fallback}: ${msg}` : fallback
}

function importablePorts(row: Docker.Container.Info): Docker.Container.Port[] {
  return (row.ports || []).filter(port => port.type === 'tcp' && port.publicPort > 0)
}

function defaultPort(ports: Docker.Container.Port[]): Docker.Container.Port {
  for (const commonPort of COMMON_WEB_PORTS) {
    const matched = ports.find(port => port.publicPort === commonPort)
    if (matched)
      return matched
  }
  return ports[0]
}

function chosenPort(row: Docker.Container.Info): Docker.Container.Port | undefined {
  const ports = importablePorts(row)
  if (ports.length === 0)
    return undefined
  const publicPort = portChoices.value[row.id]
  return ports.find(port => port.publicPort === publicPort) || defaultPort(ports)
}

function targetHost(port: Docker.Container.Port): string {
  const ip = (port.ip || '').trim()
  if (!ip || ip === '0.0.0.0' || ip === '::')
    return '127.0.0.1'
  return ip
}

function isValidTarget(target: string): boolean {
  if (!target)
    return false
  try {
    const url = new URL(target)
    return ['http:', 'https:'].includes(url.protocol) && !!url.hostname && !url.hash
  }
  catch {
    return false
  }
}

function manualTargetOf(row: Docker.Container.Info): string {
  return (manualTargets.value[row.id] || '').trim()
}

function suggestedPort(row: Docker.Container.Info): number | undefined {
  const command = row.command || ''
  const explicit = command.match(/--(?:addr|listen|port)[= ](?:[^ ]*:)?(\d{2,5})\b/)
  const value = explicit?.[1] || command.match(/:(\d{2,5})\b/)?.[1]
  if (!value)
    return undefined
  const port = Number(value)
  return (port > 0 && port < 65536) ? port : undefined
}

function suggestedTarget(row: Docker.Container.Info): string {
  const port = suggestedPort(row)
  return port ? `http://127.0.0.1:${port}` : ''
}

function initManualTargets() {
  const targets: Record<string, string> = {}
  for (const row of containers.value) {
    if (importablePorts(row).length === 0) {
      const target = suggestedTarget(row)
      if (target)
        targets[row.id] = target
    }
  }
  manualTargets.value = targets
}

function canImportRow(row: Docker.Container.Info): boolean {
  return isValidTarget(targetOf(row))
}

function targetOf(row: Docker.Container.Info): string {
  const manualTarget = manualTargetOf(row)
  if (manualTarget)
    return manualTarget
  const port = chosenPort(row)
  if (port)
    return `http://${targetHost(port)}:${port.publicPort}`
  return ''
}

function slugify(name: string): string {
  const slug = name
    .toLowerCase()
    .replace(/[^a-z0-9_-]/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 32)
  // Keep the generated path valid even for unusual container names.
  if (!slug || !/^[a-z0-9]/.test(slug))
    return 'docker'
  return slug
}

function nextUniquePath(base: string, used: Set<string>): string {
  let path = base
  let suffix = 2
  while (used.has(path)) {
    const suffixText = `-${suffix}`
    const prefix = base.slice(0, Math.max(1, 32 - suffixText.length)).replace(/-+$/g, '')
    path = `${prefix}${suffixText}`
    suffix += 1
  }
  used.add(path)
  return path
}

function pathPreview(row: Docker.Container.Info): string {
  const selectedPath = selectedPathMap.value[row.id]
  if (selectedPath)
    return selectedPath
  const used = new Set(props.routes.map(route => route.path))
  for (const path of Object.values(selectedPathMap.value))
    used.add(path)
  return nextUniquePath(slugify(row.name), used)
}

function isAlreadyImported(row: Docker.Container.Info): boolean {
  const target = targetOf(row)
  const path = slugify(row.name)
  return props.routes.some(route =>
    (!!target && route.target === target)
    || route.name === row.name
    || route.path === path,
  )
}

function portOptions(row: Docker.Container.Info) {
  return importablePorts(row).map(port => ({
    label: `TCP ${port.publicPort} -> ${port.privatePort}`,
    value: port.publicPort,
  }))
}

function stateTag(state: string): { type: TagType; label: string } {
  switch (state) {
    case DockerContainerInfoState.created:
      return { type: 'info', label: t('apps.dockerManage.created') }
    case DockerContainerInfoState.restarting:
      return { type: 'warning', label: t('apps.dockerManage.restarting') }
    case DockerContainerInfoState.removing:
      return { type: 'warning', label: t('apps.dockerManage.removing') }
    case DockerContainerInfoState.paused:
      return { type: 'warning', label: t('apps.dockerManage.paused') }
    case DockerContainerInfoState.exited:
      return { type: 'default', label: t('apps.dockerManage.exited') }
    case DockerContainerInfoState.dead:
      return { type: 'error', label: t('apps.dockerManage.dead') }
    case DockerContainerInfoState.running:
      return { type: 'success', label: t('apps.dockerManage.running') }
    default:
      return { type: 'default', label: t('apps.dockerManage.unknown') }
  }
}

function renderPortTarget(row: Docker.Container.Info): VNodeChild {
  const ports = importablePorts(row)
  if (ports.length === 0) {
    const manualTarget = manualTargetOf(row)
    const suggested = suggestedPort(row)
    const isHostNetwork = row.networkMode === 'host'
    const children: VNodeChild[] = [
      h(NTag, { type: isHostNetwork ? 'info' : 'warning', size: 'small', bordered: false }, {
        default: () => isHostNetwork ? t('subRoute.dockerHostNetwork') : t('subRoute.dockerNoTcpPort'),
      }),
    ]
    if (suggested) {
      children.push(h('div', { class: 'mt-1 text-xs text-gray-500' }, t('subRoute.dockerSuggestedTargetHint', { port: suggested })))
    }
    children.push(h(NInput, {
      value: manualTargets.value[row.id] || '',
      size: 'tiny',
      placeholder: t('subRoute.dockerManualTargetPlaceholder'),
      style: { width: '220px', marginTop: '4px' },
      onUpdateValue: (value: string) => {
        manualTargets.value[row.id] = value
      },
    }))

    if (manualTarget && !isValidTarget(manualTarget)) {
      children.push(h('div', { class: 'mt-1 text-xs text-red-500' }, t('subRoute.dockerManualTargetInvalid')))
    }

    if (isAlreadyImported(row)) {
      children.push(h(NTag, {
        type: 'success',
        size: 'tiny',
        bordered: false,
        style: { marginTop: '4px' },
      }, { default: () => t('subRoute.dockerAlreadyImported') }))
    }

    return h('div', children)
  }

  const children: VNodeChild[] = [
    h(NSelect, {
      value: portChoices.value[row.id],
      options: portOptions(row),
      size: 'tiny',
      style: { width: '180px' },
      onUpdateValue: (value: number) => {
        portChoices.value[row.id] = value
      },
    }),
    h('div', { class: 'mt-1 break-all text-xs' }, targetOf(row)),
    h(NInput, {
      value: manualTargets.value[row.id] || '',
      size: 'tiny',
      placeholder: t('subRoute.dockerFullTargetPlaceholder'),
      style: { width: '220px', marginTop: '4px' },
      onUpdateValue: (value: string) => {
        manualTargets.value[row.id] = value
      },
    }),
  ]

  const manualTarget = manualTargetOf(row)
  if (manualTarget && !isValidTarget(manualTarget)) {
    children.push(h('div', { class: 'mt-1 text-xs text-red-500' }, t('subRoute.dockerManualTargetInvalid')))
  }

  if (isAlreadyImported(row)) {
    children.push(h(NTag, {
      type: 'success',
      size: 'tiny',
      bordered: false,
      style: { marginTop: '4px' },
    }, { default: () => t('subRoute.dockerAlreadyImported') }))
  }

  return h('div', children)
}

const columns: DataTableColumns<Docker.Container.Info> = [
  {
    type: 'selection',
    disabled: (row: Docker.Container.Info) => isAlreadyImported(row),
  },
  {
    title: t('subRoute.dockerContainerName'),
    key: 'name',
    minWidth: 140,
    ellipsis: { tooltip: true },
  },
  {
    title: t('subRoute.dockerState'),
    key: 'state',
    width: 90,
    render(row) {
      const tag = stateTag(row.state)
      return h(NTag, {
        type: tag.type,
        size: 'small',
        bordered: false,
        round: true,
        title: row.status,
      }, { default: () => tag.label })
    },
  },
  {
    title: t('subRoute.dockerImage'),
    key: 'image',
    minWidth: 160,
    ellipsis: { tooltip: true },
  },
  {
    title: t('subRoute.dockerPortTarget'),
    key: 'port',
    minWidth: 220,
    render(row) {
      return renderPortTarget(row)
    },
  },
  {
    title: t('subRoute.dockerPathPreview'),
    key: 'path',
    minWidth: 160,
    render(row) {
      return h('span', { class: 'font-mono text-xs' }, `/app/${pathPreview(row)}/`)
    },
  },
]

function initPortChoices() {
  const choices: Record<string, number> = {}
  for (const row of containers.value) {
    const ports = importablePorts(row)
    if (ports.length > 0)
      choices[row.id] = defaultPort(ports).publicPort
  }
  portChoices.value = choices
}

async function loadContainers() {
  loading.value = true
  loadError.value = ''
  try {
    const { data } = await getDockerContainerList<Common.ListResponse<Docker.Container.Info[]>>()
    containers.value = data.list || []
    initManualTargets()
    checkedRowKeys.value = []
    initPortChoices()
  }
  catch (error) {
    containers.value = []
    checkedRowKeys.value = []
    loadError.value = errorText(t('subRoute.dockerLoadFail'), error)
  }
  finally {
    loading.value = false
  }
}

async function loadGroupItems(groupId: number) {
  try {
    const { data } = await getListByGroupId<Common.ListResponse<Panel.ItemInfo[]>>(groupId)
    groupItems.value = data.list || []
  }
  catch {
    groupItems.value = []
  }
}

async function loadGroups() {
  groupsLoading.value = true
  groupsError.value = ''
  try {
    const { data } = await getGroupList<Common.ListResponse<Panel.ItemGroupInfo[]>>()
    groups.value = data.list || []
    if (groups.value.length === 0) {
      addToDesktop.value = false
      selectedGroupId.value = null
      groupItems.value = []
      return
    }
    if (!groups.value.some(group => group.id === selectedGroupId.value))
      selectedGroupId.value = groups.value[0].id as number
    addToDesktop.value = true
  }
  catch (error) {
    groups.value = []
    addToDesktop.value = false
    selectedGroupId.value = null
    groupItems.value = []
    groupsError.value = errorText(t('subRoute.dockerGroupLoadFail'), error)
  }
  finally {
    groupsLoading.value = false
  }
}

function nextUniqueName(base: string, used: Set<string>): string {
  let name = base
  let suffix = 2
  while (used.has(name)) {
    name = `${base}-${suffix}`
    suffix += 1
  }
  used.add(name)
  return name
}

function resetAndLoad() {
  containers.value = []
  checkedRowKeys.value = []
  portChoices.value = {}
  manualTargets.value = {}
  loadError.value = ''
  groups.value = []
  groupsError.value = ''
  groupItems.value = []
  selectedGroupId.value = null
  addToDesktop.value = true
  autoSubFilter.value = true
  loadContainers()
  loadGroups()
}

function handleImport() {
  if (selectedCount.value === 0)
    return

  const selected = selectedContainers.value.filter(row => canImportRow(row))
  const maxSort = props.routes.reduce((max, route) => Math.max(max, route.sort), -1)
  const importedRoutes = selected.map<SubRoute.Info>((row, index) => {
    const path = selectedPathMap.value[row.id]
    return {
      id: '',
      name: row.name,
      mode: 'path',
      path,
      host: '',
      target: targetOf(row),
      stripPrefix: autoSubFilter.value,
      subFilters: autoSubFilter.value
        ? buildGenericSubFilters(`/app/${path}/`, targetOf(row), true)
        : [],
      subFilterTypes: autoSubFilter.value
        ? ['text/html', 'text/css', 'application/javascript', 'text/javascript', 'application/json', 'application/manifest+json', 'image/svg+xml']
        : ['text/html'],
      subFilterOnce: false,
      subFilterLastModified: false,
      enabled: true,
      sort: maxSort + index + 1,
    }
  })

  if (importedRoutes.length === 0)
    return

  let cards: Panel.ItemInfo[] = []
  if (addToDesktop.value && selectedGroupId.value) {
    const usedOnlyNames = new Set(
      groupItems.value
        .map(item => item.onlyName)
        .filter((name): name is string => !!name),
    )
    const maxCardSort = groupItems.value.reduce((max, item) => Math.max(max, item.sort ?? 0), -1)
    cards = selected.map<Panel.ItemInfo>((row, index) => ({
      icon: {
        itemType: PanelItemIconTypeEnum.url,
        src: buildSubRouteIconUrl(importedRoutes[index].path),
      },
      title: row.name.slice(0, 50),
      url: `/app/${importedRoutes[index].path}/`,
      description: row.image || '',
      openMethod: PanelItemOpenMethodEnum.newTab,
      cardType: PanelCardType.Normal,
      itemIconGroupId: selectedGroupId.value as number,
      onlyName: nextUniqueName(selectedPathMap.value[row.id], usedOnlyNames),
      sort: maxCardSort + index + 1,
      backgroundColor: defaultItemCardBackgroundColor,
      expandParam: {},
    }))
  }

  emit('imported', { routes: importedRoutes, cards })
  show.value = false
}

watch(selectedGroupId, (groupId) => {
  if (groupId)
    loadGroupItems(groupId)
  else
    groupItems.value = []
})

watch(() => props.visible, (visible) => {
  if (visible)
    resetAndLoad()
}, { immediate: true })
</script>

<template>
  <NModal
    v-model:show="show"
    preset="card"
    size="small"
    style="width: 900px; max-width: 95vw; border-radius: 1rem;"
    :title="$t('subRoute.dockerImportTitle')"
  >
    <NAlert type="warning" :bordered="false">
      <div>{{ $t('subRoute.dockerAlertPublished') }}</div>
      <div>{{ $t('subRoute.dockerManualTargetAlert') }}</div>
      <div>{{ $t('subRoute.dockerAlertEditable') }}</div>
      <div>{{ $t('subRoute.dockerAlertBasePath') }}</div>
    </NAlert>

    <div class="my-3">
      <NFlex align="center" :size="12" wrap>
        <NCheckbox v-model:checked="addToDesktop" :disabled="groupsLoading || groups.length === 0">
          {{ $t('subRoute.dockerAddToDesktop') }}
        </NCheckbox>
        <NSelect
          v-if="addToDesktop"
          v-model:value="selectedGroupId"
          :options="groupOptions"
          :loading="groupsLoading"
          size="small"
          style="width: 220px;"
          :placeholder="$t('subRoute.dockerDesktopGroup')"
        />
      </NFlex>
      <div class="text-xs text-gray-500 mt-1">
        {{ $t('subRoute.dockerDesktopHint') }}
      </div>
      <div v-if="!groupsLoading && groups.length === 0" class="text-xs text-orange-500 mt-1">
        {{ $t('subRoute.dockerNoGroups') }}
      </div>
      <div v-if="groupsError" class="text-xs text-orange-500 mt-1">
        {{ groupsError }}
      </div>
    </div>

    <div class="my-2">
      <NCheckbox v-model:checked="autoSubFilter">
        {{ $t('subRoute.dockerAutoSubFilter') }}
      </NCheckbox>
      <div class="text-xs text-gray-500 mt-1">
        {{ $t('subRoute.dockerAutoSubFilterHint') }}
      </div>
    </div>

    <div v-if="loading" class="flex items-center justify-center gap-2 py-10">
      <NSpin size="small" />
      <span class="text-sm">{{ $t('subRoute.dockerLoading') }}</span>
    </div>

    <div v-else-if="loadError" class="py-4">
      <NAlert type="error" :bordered="false">
        {{ loadError }}
      </NAlert>
      <NFlex justify="center" class="mt-3">
        <NButton size="small" @click="loadContainers">
          {{ $t('subRoute.dockerRetry') }}
        </NButton>
      </NFlex>
    </div>

    <div v-else-if="containers.length === 0" class="py-8">
      <NEmpty :description="$t('subRoute.dockerEmpty')" />
    </div>

    <NDataTable
      v-else
      :columns="columns"
      :data="containers"
      :bordered="false"
      :row-key="(row: Docker.Container.Info) => row.id"
      :checked-row-keys="checkedRowKeys"
      :scroll-x="820"
      size="small"
      @update:checked-row-keys="checkedRowKeys = $event"
    />

    <template #footer>
      <NFlex justify="space-between" align="center">
        <NFlex align="center" :size="8">
          <span class="text-xs">
            {{ $t('subRoute.dockerSelectedCount', { count: selectedCount }) }}
          </span>
          <span v-if="hasInvalidSelection" class="text-xs text-red-500">
            {{ $t('subRoute.dockerSelectionInvalid') }}
          </span>
        </NFlex>
        <NFlex>
          <NButton size="small" @click="show = false">
            {{ $t('common.cancel') }}
          </NButton>
          <NButton type="success" size="small" :disabled="!canImport" @click="handleImport">
            {{ $t('common.import') }}
          </NButton>
        </NFlex>
      </NFlex>
    </template>
  </NModal>
</template>
