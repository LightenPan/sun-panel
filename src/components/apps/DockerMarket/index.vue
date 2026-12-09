<script setup lang="ts">
import type { DataTableColumns, MenuOption } from 'naive-ui'
import { computed, h, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  NAlert, NAvatar, NButton, NCard, NCheckbox, NDataTable, NDivider, NDrawer, NDrawerContent,
  NEllipsis, NEmpty, NFlex, NForm, NFormItem, NInput, NInputNumber, NMenu, NModal, NProgress, NSelect,
  NSpin, NTabPane, NTabs, NTag, useDialog, useMessage,
} from 'naive-ui'
import moment from 'moment'
import {
  getCategories as getMarketCategories,
  getDetail as getMarketDetail,
  getInstalled as getMarketInstalled,
  getJobStatus as getMarketJobStatus,
  install as installMarket,
  prepare as prepareMarket,
  removeContainer as removeMarketContainer,
  search as searchMarket,
  startContainer as startMarketContainer,
  stopContainer as stopMarketContainer,
} from '@/api/docker/market'
import { DockerContainerInfoState } from '@/enums/docker'
import { t } from '@/locales'

type TagType = 'default' | 'success' | 'error' | 'warning' | 'info'

const PAGE_SIZE = 24

const message = useMessage()
const dialog = useDialog()

const activeTab = ref('market')

const categories = ref<DockerMarket.Category[]>([])
const categoriesError = ref('')
const selectedCategory = ref('all')
const searchInput = ref('')
const searchQuery = ref('')
const marketList = ref<DockerMarket.SearchItem[]>([])
const marketPage = ref(0)
const marketHasMore = ref(false)
const marketCount = ref(0)
const marketLoading = ref(false)
const marketError = ref('')
let marketRequestSeq = 0
let marketEnrichSeq = 0
const marketDetailCache = new Map<string, DockerMarket.Detail>()

const appDetailVisible = ref(false)
const appDetailApp = ref<DockerMarket.SearchItem | null>(null)
const appDetail = ref<DockerMarket.Detail | null>(null)
const appDetailLoading = ref(false)
const appDetailError = ref('')
let appDetailRequestSeq = 0

const installVisible = ref(false)
const installApp = ref<DockerMarket.SearchItem | null>(null)
const detail = ref<DockerMarket.Detail | null>(null)
const detailLoading = ref(false)
const detailError = ref('')
const selectedTag = ref('latest')
const form = ref<DockerMarket.InstallForm>(createEmptyForm())
const ports = ref<DockerMarket.PortRow[]>([])
const volumes = ref<DockerMarket.VolumeMapping[]>([])
const envVars = ref<DockerMarket.EnvVar[]>([])
const preparing = ref(false)
const prepared = ref(false)
const prepareResult = ref<DockerMarket.PrepareResult | null>(null)
const prepareStatus = ref<DockerMarket.JobStatus | ''>('')
const prepareMessage = ref('')
const prepareProgress = ref(0)
const prepareError = ref('')
const installing = ref(false)
const installStatus = ref<DockerMarket.JobStatus | ''>('')
const installMessage = ref('')
const installProgress = ref(0)
const installError = ref('')

const installedList = ref<DockerMarket.InstalledItem[]>([])
const installedLoading = ref(false)
const installedError = ref('')
const actionLoadingId = ref('')

let prepareTimer: ReturnType<typeof setInterval> | null = null
let installTimer: ReturnType<typeof setInterval> | null = null
let preparePollingRequest = false
let installPollingRequest = false
let detailRequestSeq = 0

function createEmptyForm(): DockerMarket.InstallForm {
  return {
    name: '',
    networkMode: 'bridge',
    restartPolicy: 'unless-stopped',
  }
}

function errorText(fallback: string, error: unknown): string {
  const msg = (error as { msg?: string })?.msg
  return msg ? `${fallback}: ${msg}` : fallback
}

const categoryOptions = computed<MenuOption[]>(() => [
  { label: t('dockerMarket.all'), key: 'all' },
  { label: t('dockerMarket.popular'), key: 'popular' },
  { type: 'divider', key: 'divider' },
  ...categories.value.map(category => ({
    label: category.name,
    key: category.slug,
  })),
])

const tagOptions = computed(() => {
  const tags = detail.value?.tags?.length ? detail.value.tags : ['latest']
  return tags.map(tag => ({ label: tag, value: tag }))
})

const networkOptions: Array<{ label: string; value: DockerMarket.NetworkMode }> = [
  { label: t('dockerMarket.networkBridge'), value: 'bridge' },
  { label: t('dockerMarket.networkHost'), value: 'host' },
]

const restartPolicyOptions: Array<{ label: string; value: DockerMarket.RestartPolicy }> = [
  { label: 'unless-stopped', value: 'unless-stopped' },
  { label: 'always', value: 'always' },
  { label: 'on-failure', value: 'on-failure' },
  { label: 'no', value: 'no' },
]

const protocolOptions: Array<{ label: string; value: DockerMarket.Protocol }> = [
  { label: 'tcp', value: 'tcp' },
  { label: 'udp', value: 'udp' },
]

const installTitle = computed(() => t('dockerMarket.installTitle', {
  name: installApp.value?.name || '',
}))
const dockerHubURL = computed(() => {
  const app = appDetailApp.value
  if (!app)
    return ''
  return app.repo.includes('/')
    ? `https://hub.docker.com/r/${app.repo}`
    : `https://hub.docker.com/_/${app.repo}`
})

function formatCount(value: number): string {
  if (!value)
    return '0'
  if (value >= 1e9)
    return `${(value / 1e9).toFixed(1)}B`
  if (value >= 1e6)
    return `${(value / 1e6).toFixed(1)}M`
  if (value >= 1e3)
    return `${(value / 1e3).toFixed(1)}K`
  return String(value)
}

const simpleIconAliases: Record<string, string> = {
  alpine: 'alpinelinux',
  httpd: 'apache',
  mongo: 'mongodb',
  node: 'nodedotjs',
  postgres: 'postgresql',
}

const logoProxyHosts = new Set([
  'raw.githubusercontent.com',
  'cdn.simpleicons.org',
  'djeqr6to3dedg.cloudfront.net',
])

function proxiedLogoURL(imageURL: string): string {
  try {
    const parsed = new URL(imageURL)
    if (logoProxyHosts.has(parsed.hostname)) {
      const apiBase = import.meta.env.VITE_GLOB_API_URL || '/api'
      return `${apiBase}/docker/market/logo?url=${encodeURIComponent(imageURL)}`
    }
  }
  catch {
    return imageURL
  }
  return imageURL
}

function marketIconSrc(app?: DockerMarket.SearchItem | null): string {
  if (!app)
    return ''
  if (app.logoUrl)
    return proxiedLogoURL(app.logoUrl)
  const slug = app.name.toLowerCase().replace(/[^a-z0-9]/g, '')
  return proxiedLogoURL(`https://cdn.simpleicons.org/${simpleIconAliases[slug] || slug}`)
}

function clampProgress(value: number | undefined): number {
  if (typeof value !== 'number' || Number.isNaN(value))
    return 0
  return Math.max(0, Math.min(100, Math.round(value)))
}

function jobStatusLabel(status: DockerMarket.JobStatus | ''): string {
  if (!status)
    return ''
  return t(`dockerMarket.jobStatus.${status}`)
}

function parseExposedPorts(list?: string[]): DockerMarket.PortRow[] {
  const result: DockerMarket.PortRow[] = []
  for (const item of list || []) {
    const [portText, protocolText] = item.split('/')
    const containerPort = Number(portText)
    if (!containerPort || containerPort < 1 || containerPort > 65535)
      continue
    result.push({
      hostPort: null,
      containerPort,
      protocol: protocolText === 'udp' ? 'udp' : 'tcp',
    })
  }
  return result
}

function parseEnv(list?: string[]): DockerMarket.EnvVar[] {
  return (list || [])
    .map((item) => {
      const index = item.indexOf('=')
      if (index === -1)
        return { key: item, value: '' }
      return { key: item.slice(0, index), value: item.slice(index + 1) }
    })
    .filter(item => /^[A-Za-z_][A-Za-z0-9_]*$/.test(item.key))
}

async function loadCategories() {
  categoriesError.value = ''
  try {
    const { data } = await getMarketCategories<Common.ListResponse<DockerMarket.Category[]>>()
    categories.value = data.list || []
  }
  catch (error) {
    categories.value = []
    categoriesError.value = errorText(t('dockerMarket.categoryLoadFail'), error)
  }
}

function buildSearchRequest(page: number): DockerMarket.SearchRequest {
  const request: DockerMarket.SearchRequest = {
    query: '',
    category: '',
    page,
    pageSize: PAGE_SIZE,
  }
  if (selectedCategory.value === 'popular')
    request.query = '*'
  else if (selectedCategory.value !== 'all')
    request.category = selectedCategory.value
  else if (searchQuery.value)
    request.query = searchQuery.value
  return request
}

async function loadMarket(reset: boolean) {
  if (!reset && marketLoading.value)
    return

  const page = reset ? 1 : marketPage.value + 1
  const requestSeq = ++marketRequestSeq
  marketLoading.value = true
  marketError.value = ''

  try {
    const { data } = await searchMarket<DockerMarket.SearchResponse>(buildSearchRequest(page))
    if (requestSeq !== marketRequestSeq)
      return

    let list = data.list || []
    if (selectedCategory.value === 'popular')
      list = [...list].sort((a, b) => (b.pulls || 0) - (a.pulls || 0))

    marketList.value = reset ? list : [...marketList.value, ...list]
    marketPage.value = data.page || page
    marketHasMore.value = !!data.hasMore
    marketCount.value = data.count || 0
    enrichMarketItems(list)
  }
  catch (error) {
    if (requestSeq !== marketRequestSeq)
      return
    marketError.value = errorText(t('dockerMarket.loadFail'), error)
    if (reset)
      marketList.value = []
  }
  finally {
    if (requestSeq === marketRequestSeq)
      marketLoading.value = false
  }
}

async function enrichMarketItems(items: DockerMarket.SearchItem[]) {
  const queue = items.filter(item => !item.logoUrl || !item.categories?.length)
  if (!queue.length)
    return

  const enrichSeq = ++marketEnrichSeq
  let cursor = 0
  const worker = async () => {
    while (cursor < queue.length) {
      if (enrichSeq !== marketEnrichSeq)
        return
      const item = queue[cursor++]
      let appDetail = marketDetailCache.get(item.repo)
      if (!appDetail) {
        try {
          const { data } = await getMarketDetail<DockerMarket.Detail>(item.repo)
          appDetail = data
          marketDetailCache.set(item.repo, data)
        }
        catch {
          continue
        }
      }
      if (enrichSeq !== marketEnrichSeq)
        return
      const target = marketList.value.find(app => app.repo === item.repo)
      if (!target)
        continue
      target.logoUrl = appDetail.logoUrl || target.logoUrl
      if (appDetail.categories?.length)
        target.categories = appDetail.categories
      if (appDetail.stars)
        target.stars = appDetail.stars
      if (appDetail.pulls)
        target.pulls = appDetail.pulls
    }
  }

  await Promise.all(
    Array.from({ length: Math.min(4, queue.length) }, () => worker()),
  )
}

function loadMore() {
  if (!marketLoading.value && marketHasMore.value)
    loadMarket(false)
}

function refreshMarket() {
  loadMarket(true)
}

async function loadAppDetail(app: DockerMarket.SearchItem) {
  const cached = marketDetailCache.get(app.repo)
  if (cached) {
    appDetail.value = cached
    appDetailLoading.value = false
    appDetailError.value = ''
    return
  }

  const requestSeq = ++appDetailRequestSeq
  appDetailLoading.value = true
  appDetailError.value = ''
  appDetail.value = null
  try {
    const { data } = await getMarketDetail<DockerMarket.Detail>(app.repo)
    if (requestSeq !== appDetailRequestSeq)
      return
    appDetail.value = data
    marketDetailCache.set(app.repo, data)
  }
  catch (error) {
    if (requestSeq !== appDetailRequestSeq)
      return
    appDetailError.value = errorText(t('dockerMarket.detailLoadFail'), error)
  }
  finally {
    if (requestSeq === appDetailRequestSeq)
      appDetailLoading.value = false
  }
}

function openAppDetail(app: DockerMarket.SearchItem) {
  appDetailApp.value = app
  appDetailVisible.value = true
  loadAppDetail(app)
}

function retryAppDetail() {
  if (appDetailApp.value)
    loadAppDetail(appDetailApp.value)
}

function installFromDetail() {
  if (!appDetailApp.value)
    return
  const app = appDetailApp.value
  appDetailVisible.value = false
  openInstall(app)
}

function openDockerHub() {
  if (dockerHubURL.value)
    window.open(dockerHubURL.value, '_blank', 'noopener')
}

function handleSearch() {
  selectedCategory.value = 'all'
  searchQuery.value = searchInput.value.trim()
  loadMarket(true)
}

function handleCategoryChange(key: string) {
  if (selectedCategory.value === key)
    return
  selectedCategory.value = key
  searchInput.value = ''
  searchQuery.value = ''
  loadMarket(true)
}

function defaultContainerName(repo: string): string {
  const name = repo
    .toLowerCase()
    .replace(/[^a-z0-9_.-]/g, '-')
    .replace(/^[^a-z0-9]+/, '')
    .slice(0, 63)
  return name || 'container'
}

function stopPreparePolling() {
  if (prepareTimer) {
    clearInterval(prepareTimer)
    prepareTimer = null
  }
}

function stopInstallPolling() {
  if (installTimer) {
    clearInterval(installTimer)
    installTimer = null
  }
}

function resetInstallState() {
  stopPreparePolling()
  stopInstallPolling()
  detail.value = null
  detailError.value = ''
  detailLoading.value = false
  selectedTag.value = 'latest'
  form.value = createEmptyForm()
  if (installApp.value)
    form.value.name = defaultContainerName(installApp.value.repo)
  ports.value = []
  volumes.value = []
  envVars.value = []
  preparing.value = false
  prepared.value = false
  prepareResult.value = null
  prepareStatus.value = ''
  prepareMessage.value = ''
  prepareProgress.value = 0
  prepareError.value = ''
  installing.value = false
  installStatus.value = ''
  installMessage.value = ''
  installProgress.value = 0
  installError.value = ''
}

async function loadDetail() {
  if (!installApp.value)
    return

  const cached = marketDetailCache.get(installApp.value.repo)
  if (cached) {
    detail.value = cached
    detailError.value = ''
    detailLoading.value = false
    const tags = cached.tags || []
    selectedTag.value = tags.includes('latest') ? 'latest' : (tags[0] || 'latest')
    return
  }

  const requestSeq = ++detailRequestSeq
  detailLoading.value = true
  detailError.value = ''
  try {
    const { data } = await getMarketDetail<DockerMarket.Detail>(installApp.value.repo)
    if (requestSeq !== detailRequestSeq)
      return
    detail.value = data
    marketDetailCache.set(installApp.value.repo, data)
    const tags = data.tags || []
    selectedTag.value = tags.includes('latest') ? 'latest' : (tags[0] || 'latest')
  }
  catch (error) {
    if (requestSeq !== detailRequestSeq)
      return
    detail.value = null
    detailError.value = errorText(t('dockerMarket.detailLoadFail'), error)
  }
  finally {
    if (requestSeq === detailRequestSeq)
      detailLoading.value = false
  }
}

function openInstall(app: DockerMarket.SearchItem) {
  installApp.value = app
  resetInstallState()
  installVisible.value = true
  loadDetail()
}

function applyPrepareResult(result?: DockerMarket.PrepareResult) {
  if (!result) {
    prepared.value = false
    prepareError.value = t('dockerMarket.prepareFail')
    return
  }
  prepareResult.value = result
  ports.value = parseExposedPorts(result.exposedPorts)
  volumes.value = (result.volumes || []).map(path => ({
    hostPath: '',
    containerPath: path,
    readOnly: false,
  }))
  envVars.value = parseEnv(result.env)
}

async function handlePrepare() {
  if (!installApp.value || !selectedTag.value || preparing.value || installing.value)
    return

  stopPreparePolling()
  prepareError.value = ''
  prepareMessage.value = ''
  prepareProgress.value = 0
  prepareStatus.value = 'pending'
  prepared.value = false
  prepareResult.value = null
  preparing.value = true

  try {
    const { data } = await prepareMarket<DockerMarket.JobCreated>(installApp.value.repo, selectedTag.value)
    pollPrepare(data.jobId)
  }
  catch (error) {
    preparing.value = false
    prepareError.value = errorText(t('dockerMarket.prepareFail'), error)
  }
}

function pollPrepare(jobId: string) {
  stopPreparePolling()
  prepareTimer = setInterval(async () => {
    if (preparePollingRequest)
      return
    preparePollingRequest = true
    try {
      const { data } = await getMarketJobStatus<DockerMarket.JobState>(jobId)
      if (!preparing.value)
        return

      prepareStatus.value = data.status
      prepareMessage.value = data.message || ''
      prepareProgress.value = clampProgress(data.progress)

      if (data.status === 'done') {
        stopPreparePolling()
        preparing.value = false
        prepared.value = true
        applyPrepareResult(data.result as DockerMarket.PrepareResult)
      }
      else if (data.status === 'error') {
        stopPreparePolling()
        preparing.value = false
        prepareError.value = data.message || t('dockerMarket.prepareFail')
      }
    }
    catch (error) {
      if (!preparing.value)
        return
      stopPreparePolling()
      preparing.value = false
      prepareError.value = errorText(t('dockerMarket.prepareFail'), error)
    }
    finally {
      preparePollingRequest = false
    }
  }, 1000)
}

function addPort() {
  ports.value.push({
    hostPort: null,
    containerPort: null,
    protocol: 'tcp',
  })
}

function removePort(index: number) {
  ports.value.splice(index, 1)
}

function addVolume() {
  volumes.value.push({
    hostPath: '',
    containerPath: '',
    readOnly: false,
  })
}

function removeVolume(index: number) {
  volumes.value.splice(index, 1)
}

function addEnv() {
  envVars.value.push({ key: '', value: '' })
}

function removeEnv(index: number) {
  envVars.value.splice(index, 1)
}

function validateInstall(): string {
  const name = form.value.name.trim()
  if (name && !/^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,62}$/.test(name))
    return t('dockerMarket.containerNameInvalid')

  if (form.value.networkMode === 'bridge') {
    for (const port of ports.value) {
      if (port.containerPort === null || port.containerPort < 1 || port.containerPort > 65535)
        return t('dockerMarket.portInvalid')
      if (port.hostPort !== null && (port.hostPort < 1 || port.hostPort > 65535))
        return t('dockerMarket.portInvalid')
    }
  }

  for (const volume of volumes.value) {
    const hostPath = volume.hostPath.trim()
    if (!hostPath)
      continue
    if (!hostPath.startsWith('/') || hostPath.includes('..'))
      return t('dockerMarket.volumePathInvalid')
    const containerPath = volume.containerPath.trim()
    if (!containerPath.startsWith('/') || containerPath.includes('..'))
      return t('dockerMarket.volumePathInvalid')
  }

  for (const item of envVars.value) {
    const key = item.key.trim()
    if (!key)
      continue
    if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(key))
      return t('dockerMarket.envKeyInvalid')
    if (item.value.length > 4096)
      return t('dockerMarket.envValueTooLong')
  }

  return ''
}

function buildInstallRequest(): DockerMarket.InstallRequest {
  const app = installApp.value as DockerMarket.SearchItem
  return {
    repo: app.repo,
    tag: selectedTag.value || 'latest',
    name: form.value.name.trim(),
    networkMode: form.value.networkMode,
    restartPolicy: form.value.restartPolicy,
    ports: form.value.networkMode === 'bridge'
      ? ports.value
        .filter(port => port.containerPort !== null && port.containerPort > 0)
        .map(port => ({
          containerPort: port.containerPort as number,
          protocol: port.protocol,
          ...(port.hostPort ? { hostPort: port.hostPort } : {}),
        }))
      : [],
    volumes: volumes.value
      .filter(volume => volume.hostPath.trim() !== '')
      .map(volume => ({
        hostPath: volume.hostPath.trim(),
        containerPath: volume.containerPath.trim(),
        readOnly: volume.readOnly,
      })),
    env: envVars.value
      .filter(item => item.key.trim() !== '')
      .map(item => ({ key: item.key.trim(), value: item.value })),
  }
}

async function handleInstall() {
  if (!installApp.value || installing.value || preparing.value)
    return

  const validationError = validateInstall()
  if (validationError) {
    message.warning(validationError)
    return
  }

  installError.value = ''
  installMessage.value = ''
  installProgress.value = 0
  installStatus.value = 'pending'
  installing.value = true

  try {
    const { data } = await installMarket<DockerMarket.JobCreated>(buildInstallRequest())
    pollInstall(data.jobId)
  }
  catch (error) {
    installing.value = false
    installError.value = errorText(t('dockerMarket.installFail'), error)
  }
}

function pollInstall(jobId: string) {
  stopInstallPolling()
  installTimer = setInterval(async () => {
    if (installPollingRequest)
      return
    installPollingRequest = true
    try {
      const { data } = await getMarketJobStatus<DockerMarket.JobState>(jobId)
      if (!installing.value)
        return

      installStatus.value = data.status
      installMessage.value = data.message || ''
      installProgress.value = clampProgress(data.progress)

      if (data.status === 'done') {
        stopInstallPolling()
        installing.value = false
        message.success(t('dockerMarket.installSuccess'))
        installVisible.value = false
        if (activeTab.value === 'installed')
          refreshInstalled()
        else
          activeTab.value = 'installed'
      }
      else if (data.status === 'error') {
        stopInstallPolling()
        installing.value = false
        installError.value = data.message || t('dockerMarket.installFail')
      }
    }
    catch (error) {
      if (!installing.value)
        return
      stopInstallPolling()
      installing.value = false
      installError.value = errorText(t('dockerMarket.installFail'), error)
    }
    finally {
      installPollingRequest = false
    }
  }, 1000)
}

function closeInstall() {
  stopPreparePolling()
  stopInstallPolling()
  preparing.value = false
  installing.value = false
  installVisible.value = false
}

function formatCreated(created: number): string {
  if (!created)
    return '-'
  return moment.unix(created).format('YYYY-MM-DD HH:mm:ss')
}

function installedStateTag(state: string): { type: TagType; label: string } {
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
    case DockerContainerInfoState.error:
      return { type: 'error', label: t('apps.dockerManage.unknown') }
    default:
      return { type: 'default', label: state || t('apps.dockerManage.unknown') }
  }
}

function openablePort(row: DockerMarket.InstalledItem): DockerMarket.InstalledPort | undefined {
  return (row.ports || []).find(port => port.type === 'tcp' && port.publicPort > 0)
}

function openInstalled(row: DockerMarket.InstalledItem) {
  const port = openablePort(row)
  if (!port) {
    message.warning(t('dockerMarket.openUnavailable'))
    return
  }
  window.open(`http://${window.location.hostname}:${port.publicPort}`, '_blank')
}

async function refreshInstalled() {
  installedLoading.value = true
  installedError.value = ''
  try {
    const { data } = await getMarketInstalled<DockerMarket.InstalledResponse>()
    installedList.value = data.list || []
  }
  catch (error) {
    installedList.value = []
    installedError.value = errorText(t('dockerMarket.installedLoadFail'), error)
  }
  finally {
    installedLoading.value = false
  }
}

async function handleStart(row: DockerMarket.InstalledItem) {
  if (actionLoadingId.value)
    return
  actionLoadingId.value = row.id
  try {
    await startMarketContainer(row.id)
    message.success(t('dockerMarket.startSuccess'))
    await refreshInstalled()
  }
  catch (error) {
    message.error(errorText(t('dockerMarket.actionFail'), error))
  }
  finally {
    actionLoadingId.value = ''
  }
}

async function handleStop(row: DockerMarket.InstalledItem) {
  if (actionLoadingId.value)
    return
  actionLoadingId.value = row.id
  try {
    await stopMarketContainer(row.id)
    message.success(t('dockerMarket.stopSuccess'))
    await refreshInstalled()
  }
  catch (error) {
    message.error(errorText(t('dockerMarket.actionFail'), error))
  }
  finally {
    actionLoadingId.value = ''
  }
}

function handleRemove(row: DockerMarket.InstalledItem) {
  if (actionLoadingId.value)
    return
  dialog.warning({
    title: t('common.warning'),
    content: t('dockerMarket.removeConfirm', { name: row.name }),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      actionLoadingId.value = row.id
      try {
        await removeMarketContainer(row.id)
        message.success(t('dockerMarket.removeSuccess'))
        await refreshInstalled()
      }
      catch (error) {
        message.error(errorText(t('dockerMarket.actionFail'), error))
      }
      finally {
        actionLoadingId.value = ''
      }
    },
  })
}

const installedColumns: DataTableColumns<DockerMarket.InstalledItem> = [
  {
    title: t('dockerMarket.name'),
    key: 'name',
    minWidth: 160,
    ellipsis: { tooltip: true },
  },
  {
    title: t('dockerMarket.image'),
    key: 'image',
    minWidth: 180,
    ellipsis: { tooltip: true },
  },
  {
    title: t('dockerMarket.state'),
    key: 'state',
    width: 110,
    render(row) {
      const tag = installedStateTag(row.state)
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
    title: t('dockerMarket.ports'),
    key: 'ports',
    minWidth: 200,
    render(row) {
      const list = (row.ports || []).filter(port => port.publicPort > 0 && port.privatePort > 0)
      if (list.length === 0)
        return h('span', { class: 'text-xs text-gray-400' }, '-')
      return h(NFlex, { size: 4, wrap: true }, {
        default: () => list.map(port => h(NTag, {
          size: 'tiny',
          type: 'info',
          bordered: false,
          title: `${port.ip || ''}:${port.publicPort} -> ${port.privatePort}/${port.type}`,
        }, {
          default: () => `${port.publicPort}->${port.privatePort}/${port.type}`,
        })),
      })
    },
  },
  {
    title: t('dockerMarket.created'),
    key: 'created',
    width: 170,
    render(row) {
      return formatCreated(row.created)
    },
  },
  {
    title: t('common.action'),
    key: 'action',
    width: 280,
    fixed: 'right',
    render(row) {
      const busy = actionLoadingId.value === row.id
      const running = row.state === DockerContainerInfoState.running
      const openable = !!openablePort(row)
      return h(NFlex, { size: 'small', wrap: true }, {
        default: () => [
          h(NButton, {
            size: 'tiny',
            tertiary: true,
            type: 'success',
            disabled: busy || running
              || row.state === DockerContainerInfoState.restarting
              || row.state === DockerContainerInfoState.removing,
            onClick: () => handleStart(row),
          }, { default: () => t('dockerMarket.start') }),
          h(NButton, {
            size: 'tiny',
            tertiary: true,
            type: 'warning',
            disabled: busy || !running,
            onClick: () => handleStop(row),
          }, { default: () => t('dockerMarket.stop') }),
          h(NButton, {
            size: 'tiny',
            tertiary: true,
            type: 'primary',
            disabled: busy || !openable,
            onClick: () => openInstalled(row),
          }, { default: () => t('dockerMarket.open') }),
          h(NButton, {
            size: 'tiny',
            tertiary: true,
            type: 'error',
            disabled: busy,
            onClick: () => handleRemove(row),
          }, { default: () => t('dockerMarket.remove') }),
        ],
      })
    },
  },
]

watch(selectedTag, () => {
  stopPreparePolling()
  preparing.value = false
  prepared.value = false
  prepareResult.value = null
  prepareStatus.value = ''
  prepareMessage.value = ''
  prepareProgress.value = 0
  prepareError.value = ''
  ports.value = []
  volumes.value = []
  envVars.value = []
})

watch(activeTab, (tab) => {
  if (tab === 'installed')
    refreshInstalled()
})

watch(installVisible, (visible) => {
  if (!visible) {
    stopPreparePolling()
    stopInstallPolling()
    preparing.value = false
    installing.value = false
  }
})

watch(appDetailVisible, (visible) => {
  if (!visible)
    appDetailRequestSeq++
})

onMounted(() => {
  loadCategories()
  loadMarket(true)
})

onUnmounted(() => {
  stopPreparePolling()
  stopInstallPolling()
})
</script>

<template>
  <div class="h-full overflow-auto p-2">
    <NCard style="border-radius:10px" size="small">
      <NTabs v-model:value="activeTab" type="line" animated>
        <NTabPane name="market" :tab="$t('dockerMarket.marketTab')">
          <div class="flex flex-col gap-3 sm:flex-row">
            <div class="border-gray-200 dark:border-zinc-700 sm:w-[180px] sm:shrink-0 sm:border-r sm:pr-2">
              <div class="px-3 py-2 text-xs font-bold text-gray-500">
                {{ $t('dockerMarket.categories') }}
              </div>
              <NMenu
                :value="selectedCategory"
                :options="categoryOptions"
                :indent="16"
                @update:value="handleCategoryChange"
              />
              <div v-if="categoriesError" class="mt-2 px-3 text-xs text-orange-500">
                {{ categoriesError }}
              </div>
            </div>

            <div class="min-w-0 flex-1">
              <NFlex align="center" :size="8" wrap class="mb-3">
                <NInput
                  v-model:value="searchInput"
                  clearable
                  :placeholder="$t('dockerMarket.searchPlaceholder')"
                  style="width: 280px; max-width: 100%;"
                  @keyup.enter="handleSearch"
                />
                <NButton type="primary" size="small" @click="handleSearch">
                  {{ $t('dockerMarket.search') }}
                </NButton>
                <NButton size="small" :loading="marketLoading" @click="refreshMarket">
                  {{ $t('common.refresh') }}
                </NButton>
                <span class="text-xs text-gray-500 sm:ml-auto">
                  {{ $t('dockerMarket.appCount', { count: marketCount }) }}
                </span>
              </NFlex>

              <div v-if="marketLoading && marketList.length === 0" class="flex items-center justify-center gap-2 py-12">
                <NSpin size="small" />
                <span class="text-sm text-gray-500">{{ $t('dockerMarket.loading') }}</span>
              </div>

              <div v-else-if="marketError && marketList.length === 0" class="py-6">
                <NAlert type="error" :bordered="false">
                  {{ marketError }}
                </NAlert>
                <NFlex justify="center" class="mt-3">
                  <NButton size="small" @click="refreshMarket">
                    {{ $t('dockerMarket.retry') }}
                  </NButton>
                </NFlex>
              </div>

              <div v-else-if="marketList.length === 0" class="py-12">
                <NEmpty :description="$t('dockerMarket.empty')" />
              </div>

              <template v-else>
                <NAlert
                  v-if="marketError"
                  type="error"
                  :bordered="false"
                  closable
                  class="mb-3"
                  @close="marketError = ''"
                >
                  {{ marketError }}
                </NAlert>

                <div class="grid grid-cols-1 gap-3 md:grid-cols-2 2xl:grid-cols-3">
                  <NCard
                    v-for="app in marketList"
                    :key="app.repo"
                    size="small"
                    hoverable
                    class="cursor-pointer"
                    @click="openAppDetail(app)"
                  >
                    <div class="flex items-start gap-2">
                      <NAvatar round :size="36" :src="marketIconSrc(app)" class="shrink-0">
                        <template #placeholder>
                          {{ app.name.slice(0, 1).toUpperCase() }}
                        </template>
                        <template #fallback>
                          {{ app.name.slice(0, 1).toUpperCase() }}
                        </template>
                      </NAvatar>
                      <div class="min-w-0 flex-1">
                        <div class="flex items-center gap-2">
                          <span class="truncate font-bold" :title="app.name">{{ app.name }}</span>
                          <NTag v-if="app.official" type="success" size="tiny" :bordered="false">
                            {{ $t('dockerMarket.official') }}
                          </NTag>
                        </div>
                        <NEllipsis :line-clamp="2" class="mt-1 text-xs text-gray-500">
                          {{ app.description || '-' }}
                        </NEllipsis>
                        <div class="mt-2 flex items-center gap-3 text-xs text-gray-500">
                          <span>{{ $t('dockerMarket.stars') }}: {{ formatCount(app.stars) }}</span>
                          <span>{{ $t('dockerMarket.pulls') }}: {{ formatCount(app.pulls) }}</span>
                        </div>
                        <div v-if="app.categories && app.categories.length > 0" class="mt-2 flex flex-wrap gap-1">
                          <NTag v-for="category in app.categories" :key="category.slug" size="tiny" :bordered="false">
                            {{ category.name }}
                          </NTag>
                        </div>
                      </div>
                    </div>
                    <template #footer>
                      <NFlex justify="space-between" align="center">
                        <span class="truncate text-xs text-gray-400" :title="app.repo">{{ app.repo }}</span>
                        <NButton type="primary" size="small" @click.stop="openInstall(app)">
                          {{ $t('dockerMarket.install') }}
                        </NButton>
                      </NFlex>
                    </template>
                  </NCard>
                </div>

                <div class="mt-4 flex items-center justify-center">
                  <NButton v-if="marketHasMore" size="small" :loading="marketLoading" @click="loadMore">
                    {{ $t('dockerMarket.loadMore') }}
                  </NButton>
                  <span v-else class="text-xs text-gray-500">{{ $t('dockerMarket.noMore') }}</span>
                </div>
              </template>
            </div>
          </div>
        </NTabPane>

        <NTabPane name="installed" :tab="$t('dockerMarket.installedTab')">
          <div class="mb-3 flex items-center gap-2">
            <NButton size="small" :loading="installedLoading" @click="refreshInstalled">
              {{ $t('common.refresh') }}
            </NButton>
            <span class="text-xs text-gray-500">
              {{ $t('dockerMarket.installedCount', { count: installedList.length }) }}
            </span>
          </div>

          <NAlert v-if="installedError" type="error" :bordered="false" closable class="mb-3" @close="installedError = ''">
            {{ installedError }}
            <NButton class="ml-2" size="tiny" @click="refreshInstalled">
              {{ $t('dockerMarket.retry') }}
            </NButton>
          </NAlert>

          <NDataTable
            :columns="installedColumns"
            :data="installedList"
            :bordered="false"
            :loading="installedLoading"
            :row-key="(row: DockerMarket.InstalledItem) => row.id"
            :scroll-x="1100"
            size="small"
          >
            <template #empty>
              <NEmpty :description="$t('dockerMarket.installedEmpty')" />
            </template>
          </NDataTable>
        </NTabPane>
      </NTabs>
    </NCard>

    <NDrawer
      v-model:show="appDetailVisible"
      width="min(760px, 96vw)"
      placement="right"
    >
      <NDrawerContent
        :title="appDetailApp?.name || $t('dockerMarket.detail')"
        closable
        body-content-style="height: 100%; display: flex; flex-direction: column;"
      >
        <div class="min-h-0 flex-1 overflow-auto pr-1">
          <div v-if="appDetailLoading" class="flex items-center justify-center gap-2 py-16">
            <NSpin size="small" />
            <span class="text-sm text-gray-500">{{ $t('dockerMarket.loading') }}</span>
          </div>

          <div v-else-if="appDetailError" class="py-8">
            <NAlert type="error" :bordered="false">
              {{ appDetailError }}
            </NAlert>
            <NFlex justify="center" class="mt-3">
              <NButton size="small" @click="retryAppDetail">
                {{ $t('dockerMarket.retry') }}
              </NButton>
            </NFlex>
          </div>

          <template v-else>
            <div class="flex items-start gap-4">
              <NAvatar
                round
                :size="64"
                :src="appDetail?.logoUrl ? proxiedLogoURL(appDetail.logoUrl) : marketIconSrc(appDetailApp)"
                class="shrink-0"
              >
                <template #placeholder>
                  {{ (appDetailApp?.name || '?').slice(0, 1).toUpperCase() }}
                </template>
                <template #fallback>
                  {{ (appDetailApp?.name || '?').slice(0, 1).toUpperCase() }}
                </template>
              </NAvatar>
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-lg font-bold">{{ appDetailApp?.name }}</span>
                  <NTag
                    v-if="appDetail?.official || appDetailApp?.official"
                    type="success"
                    size="small"
                    :bordered="false"
                  >
                    {{ $t('dockerMarket.official') }}
                  </NTag>
                  <span class="text-xs text-gray-400">{{ appDetailApp?.repo }}</span>
                </div>
                <div class="mt-2 flex flex-wrap gap-4 text-xs text-gray-500">
                  <span>{{ $t('dockerMarket.stars') }}: {{ formatCount(appDetail?.stars ?? appDetailApp?.stars ?? 0) }}</span>
                  <span>{{ $t('dockerMarket.pulls') }}: {{ formatCount(appDetail?.pulls ?? appDetailApp?.pulls ?? 0) }}</span>
                </div>
                <div v-if="appDetail?.categories?.length" class="mt-2 flex flex-wrap gap-1">
                  <NTag
                    v-for="category in appDetail.categories"
                    :key="category.slug"
                    size="tiny"
                    :bordered="false"
                  >
                    {{ category.name }}
                  </NTag>
                </div>
              </div>
            </div>

            <div class="mt-4 rounded-xl border border-slate-200 p-3 text-sm dark:border-zinc-700">
              {{ appDetail?.description || appDetailApp?.description || '-' }}
            </div>

            <div v-if="appDetail?.tags?.length" class="mt-4">
              <div class="mb-2 text-sm font-bold">
                {{ $t('dockerMarket.tags') }}
              </div>
              <div class="flex flex-wrap gap-1">
                <NTag v-for="tag in appDetail.tags" :key="tag" size="small" type="info">
                  {{ tag }}
                </NTag>
              </div>
            </div>

            <div class="mt-4">
              <div class="mb-2 text-sm font-bold">
                {{ $t('dockerMarket.fullDescription') }}
              </div>
              <pre class="whitespace-pre-wrap break-words rounded-xl bg-slate-50 p-3 text-xs leading-5 text-slate-600 dark:bg-zinc-900 dark:text-slate-300">{{ appDetail?.fullDescription || appDetail?.description || '-' }}</pre>
            </div>
          </template>
        </div>

        <template #footer>
          <NFlex justify="space-between" align="center">
            <NButton size="small" quaternary :disabled="!dockerHubURL" @click="openDockerHub">
              {{ $t('dockerMarket.viewOnHub') }}
            </NButton>
            <NButton type="primary" size="small" @click="installFromDetail">
              {{ $t('dockerMarket.install') }}
            </NButton>
          </NFlex>
        </template>
      </NDrawerContent>
    </NDrawer>

    <NModal
      v-model:show="installVisible"
      preset="card"
      size="small"
      style="width: 900px; max-width: 95vw; border-radius: 1rem;"
      :title="installTitle"
      :mask-closable="!installing"
      :closable="!installing"
    >
      <div class="max-h-[70vh] overflow-auto pr-1">
        <NAlert type="warning" :bordered="false">
          <div>{{ $t('dockerMarket.warningHub') }}</div>
          <div>{{ $t('dockerMarket.warningCreate') }}</div>
          <div>{{ $t('dockerMarket.warningConfig') }}</div>
        </NAlert>

        <div v-if="detailLoading" class="flex items-center justify-center gap-2 py-8">
          <NSpin size="small" />
          <span class="text-sm text-gray-500">{{ $t('dockerMarket.loading') }}</span>
        </div>

        <div v-else-if="detailError" class="py-4">
          <NAlert type="error" :bordered="false">
            {{ detailError }}
          </NAlert>
          <NFlex justify="center" class="mt-3">
            <NButton size="small" @click="loadDetail">
              {{ $t('dockerMarket.retry') }}
            </NButton>
          </NFlex>
        </div>

        <template v-else>
          <div class="mt-3 flex items-start gap-2">
            <NAvatar round :size="40" :src="detail?.logoUrl ? proxiedLogoURL(detail.logoUrl) : marketIconSrc(installApp)" class="shrink-0">
              <template #placeholder>
                {{ (detail?.repo || installApp?.name || '?').slice(0, 1).toUpperCase() }}
              </template>
              <template #fallback>
                {{ (detail?.repo || installApp?.name || '?').slice(0, 1).toUpperCase() }}
              </template>
            </NAvatar>
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <span class="font-bold">{{ installApp?.name }}</span>
                <NTag v-if="detail?.official || installApp?.official" type="success" size="tiny" :bordered="false">
                  {{ $t('dockerMarket.official') }}
                </NTag>
              </div>
              <div class="mt-1 text-xs text-gray-500">
                {{ $t('dockerMarket.stars') }}: {{ formatCount(detail?.stars ?? installApp?.stars ?? 0) }}
                <span class="mx-2">·</span>
                {{ $t('dockerMarket.pulls') }}: {{ formatCount(detail?.pulls ?? installApp?.pulls ?? 0) }}
              </div>
              <NEllipsis :line-clamp="3" class="mt-1 text-xs text-gray-500">
                {{ detail?.description || installApp?.description || '-' }}
              </NEllipsis>
              <div v-if="detail?.categories?.length" class="mt-2 flex flex-wrap gap-1">
                <NTag v-for="category in detail.categories" :key="category.slug" size="tiny" :bordered="false">
                  {{ category.name }}
                </NTag>
              </div>
            </div>
          </div>

          <NDivider />

          <NForm label-placement="left" label-width="auto" size="small">
            <NFormItem :label="$t('dockerMarket.imageTag')">
              <NFlex align="center" :size="8" wrap>
                <NSelect
                  v-model:value="selectedTag"
                  :options="tagOptions"
                  :loading="detailLoading"
                  :disabled="installing"
                  style="width: 220px;"
                />
                <NButton
                  size="small"
                  :loading="preparing"
                  :disabled="installing || !selectedTag"
                  @click="handlePrepare"
                >
                  {{ $t('dockerMarket.prepareImage') }}
                </NButton>
              </NFlex>
              <div class="mt-1 text-xs text-gray-500">
                {{ $t('dockerMarket.prepareHint') }}
              </div>
              <div v-if="!detail?.tags?.length" class="mt-1 text-xs text-orange-500">
                {{ $t('dockerMarket.noTags') }}
              </div>
            </NFormItem>

            <div v-if="preparing || prepared || prepareError" class="mb-3">
              <NProgress v-if="preparing" type="line" :percentage="prepareProgress" :processing="true" />
              <div v-if="preparing" class="mt-1 text-xs text-gray-500">
                {{ jobStatusLabel(prepareStatus) }} {{ prepareMessage }}
              </div>
              <NAlert v-if="prepared && prepareResult" type="success" :bordered="false" class="mt-2">
                {{ $t('dockerMarket.prepareSuccess') }}: {{ prepareResult.image }}
              </NAlert>
              <div v-if="prepared && prepareResult" class="mt-2 text-xs text-gray-500">
                <div>{{ $t('dockerMarket.exposedPorts') }}: {{ prepareResult.exposedPorts?.join(', ') || '-' }}</div>
                <div>{{ $t('dockerMarket.imageVolumes') }}: {{ prepareResult.volumes?.join(', ') || '-' }}</div>
                <NEllipsis :line-clamp="2">
                  {{ $t('dockerMarket.imageEnv') }}: {{ prepareResult.env?.join(', ') || '-' }}
                </NEllipsis>
              </div>
              <NAlert v-if="prepareError" type="error" :bordered="false" class="mt-2">
                {{ prepareError }}
              </NAlert>
            </div>

            <NFormItem :label="$t('dockerMarket.containerName')">
              <NInput
                v-model:value="form.name"
                :maxlength="63"
                :placeholder="$t('dockerMarket.containerName')"
                :disabled="installing"
              />
            </NFormItem>

            <NFormItem :label="$t('dockerMarket.networkMode')">
              <NSelect
                v-model:value="form.networkMode"
                :options="networkOptions"
                style="width: 220px;"
                :disabled="installing"
              />
            </NFormItem>

            <NFormItem :label="$t('dockerMarket.restartPolicy')">
              <NSelect
                v-model:value="form.restartPolicy"
                :options="restartPolicyOptions"
                style="width: 220px;"
                :disabled="installing"
              />
            </NFormItem>
          </NForm>

          <NAlert v-if="form.networkMode === 'host'" type="warning" :bordered="false" class="mb-3">
            {{ $t('dockerMarket.hostNetworkWarning') }}
          </NAlert>

          <NDivider title-placement="left">
            {{ $t('dockerMarket.ports') }}
          </NDivider>
          <div class="mb-1 flex gap-2 text-xs text-gray-500">
            <span style="width: 140px;">{{ $t('dockerMarket.hostPort') }}</span>
            <span style="width: 140px;">{{ $t('dockerMarket.containerPort') }}</span>
            <span style="width: 90px;">{{ $t('dockerMarket.protocol') }}</span>
          </div>
          <div v-for="(port, index) in ports" :key="index" class="mb-2 flex items-center gap-2">
            <NInputNumber
              v-model:value="port.hostPort"
              :min="1"
              :max="65535"
              :precision="0"
              :placeholder="$t('dockerMarket.autoPort')"
              :disabled="installing || form.networkMode === 'host'"
              size="small"
              style="width: 140px;"
            />
            <NInputNumber
              v-model:value="port.containerPort"
              :min="1"
              :max="65535"
              :precision="0"
              :disabled="installing || form.networkMode === 'host'"
              size="small"
              style="width: 140px;"
            />
            <NSelect
              v-model:value="port.protocol"
              :options="protocolOptions"
              :disabled="installing || form.networkMode === 'host'"
              size="small"
              style="width: 90px;"
            />
            <NButton
              quaternary
              type="error"
              size="small"
              :disabled="installing || form.networkMode === 'host'"
              @click="removePort(index)"
            >
              {{ $t('common.delete') }}
            </NButton>
          </div>
          <NButton size="small" :disabled="installing || form.networkMode === 'host'" @click="addPort">
            {{ $t('dockerMarket.addPort') }}
          </NButton>

          <NDivider title-placement="left">
            {{ $t('dockerMarket.volumes') }}
          </NDivider>
          <div class="mb-1 flex gap-2 text-xs text-gray-500">
            <span class="flex-1">{{ $t('dockerMarket.hostPath') }}</span>
            <span class="flex-1">{{ $t('dockerMarket.containerPath') }}</span>
            <span style="width: 80px;">{{ $t('dockerMarket.readOnly') }}</span>
            <span style="width: 50px;" />
          </div>
          <div v-for="(volume, index) in volumes" :key="index" class="mb-2 flex items-center gap-2">
            <NInput
              v-model:value="volume.hostPath"
              size="small"
              class="flex-1"
              :placeholder="$t('dockerMarket.hostPath')"
              :disabled="installing"
            />
            <NInput
              v-model:value="volume.containerPath"
              size="small"
              class="flex-1"
              :placeholder="$t('dockerMarket.containerPath')"
              :disabled="installing"
            />
            <NCheckbox v-model:checked="volume.readOnly" :disabled="installing" style="width: 80px;" />
            <NButton
              quaternary
              type="error"
              size="small"
              style="width: 50px;"
              :disabled="installing"
              @click="removeVolume(index)"
            >
              {{ $t('common.delete') }}
            </NButton>
          </div>
          <NButton size="small" :disabled="installing" @click="addVolume">
            {{ $t('dockerMarket.addVolume') }}
          </NButton>
          <div class="mt-1 text-xs text-gray-500">
            {{ $t('dockerMarket.volumeSkipHint') }}
          </div>

          <NDivider title-placement="left">
            {{ $t('dockerMarket.env') }}
          </NDivider>
          <div v-for="(item, index) in envVars" :key="index" class="mb-2 flex items-center gap-2">
            <NInput
              v-model:value="item.key"
              size="small"
              style="width: 240px;"
              :placeholder="$t('dockerMarket.envKey')"
              :disabled="installing"
            />
            <NInput
              v-model:value="item.value"
              size="small"
              class="flex-1"
              :placeholder="$t('dockerMarket.envValue')"
              :disabled="installing"
            />
            <NButton quaternary type="error" size="small" :disabled="installing" @click="removeEnv(index)">
              {{ $t('common.delete') }}
            </NButton>
          </div>
          <NButton size="small" :disabled="installing" @click="addEnv">
            {{ $t('dockerMarket.addEnv') }}
          </NButton>

          <div v-if="installing || installError" class="mt-4">
            <NProgress v-if="installing" type="line" :percentage="installProgress" :processing="true" />
            <div v-if="installing" class="mt-1 text-xs text-gray-500">
              {{ jobStatusLabel(installStatus) }} {{ installMessage }}
            </div>
            <NAlert v-if="installError" type="error" :bordered="false" class="mt-2">
              {{ installError }}
            </NAlert>
          </div>
        </template>
      </div>

      <template #footer>
        <NFlex justify="space-between" align="center">
          <span class="text-xs text-gray-500">{{ $t('dockerMarket.installHint') }}</span>
          <NFlex>
            <NButton size="small" :disabled="installing" @click="closeInstall">
              {{ $t('common.cancel') }}
            </NButton>
            <NButton
              type="success"
              size="small"
              :loading="installing"
              :disabled="preparing || detailLoading || !!detailError"
              @click="handleInstall"
            >
              {{ $t('dockerMarket.installButton') }}
            </NButton>
          </NFlex>
        </NFlex>
      </template>
    </NModal>
  </div>
</template>
