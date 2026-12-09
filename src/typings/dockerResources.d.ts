declare namespace DockerResources {
  interface DiskUsageEntry {
    total: number
    active: number
    size: number
    reclaimable: number
  }

  interface ContainerSummary {
    total: number
    running: number
    paused: number
    stopped: number
  }

  interface SystemInfo {
    version: string
    apiVersion: string
    os: string
    arch: string
    cpus: number
    memoryTotal: number
    containers: ContainerSummary
    images: number
    networks: number
    volumes: number
    diskUsage: {
      images: DiskUsageEntry
      containers: DiskUsageEntry
      volumes: DiskUsageEntry
      buildCache: DiskUsageEntry
    }
  }

  interface PruneRequest {
    containers: boolean
    images: boolean
    networks: boolean
    volumes: boolean
    buildCache: boolean
  }

  interface PruneResult {
    containersDeleted?: string[]
    imagesDeleted?: Array<{ Deleted?: string, Untagged?: string }>
    networksDeleted?: string[]
    volumesDeleted?: string[]
    buildCacheDeleted?: number
    spaceReclaimed?: number
    [key: string]: unknown
  }

  interface ImageInfo {
    id: string
    repoTags?: string[]
    repoDigests?: string[]
    size: number
    created: number
    containers: number
  }

  interface ImageListResponse {
    list: ImageInfo[]
    count?: number
  }

  interface ImageUpdateCheck {
    currentDigest: string
    remoteDigest: string
    updateAvailable: boolean
  }

  interface RegistryLoginRequest {
    server: string
    username: string
    password: string
  }

  interface NetworkIpam {
    subnet?: string
    gateway?: string
  }

  interface NetworkContainer {
    name: string
    ipv4Address?: string
    ipv6Address?: string
    macAddress?: string
  }

  interface NetworkInfo {
    id: string
    name: string
    driver: string
    scope: string
    internal: boolean
    ipam?: NetworkIpam[]
    containers?: Record<string, NetworkContainer> | NetworkContainer[] | string[]
  }

  interface NetworkListResponse {
    list: NetworkInfo[]
    count?: number
  }

  interface NetworkCreateRequest {
    name: string
    driver?: string
    subnet?: string
    gateway?: string
  }

  interface NetworkConnectRequest {
    id: string
    containerId: string
    aliases?: string[]
  }

  interface NetworkDisconnectRequest {
    id: string
    containerId: string
    force?: boolean
  }

  interface VolumeUsageData {
    size: number
    refCount: number
  }

  interface VolumeInfo {
    name: string
    driver: string
    mountpoint: string
    createdAt: string
    labels?: Record<string, string>
    usageData?: VolumeUsageData
  }

  interface VolumeListResponse {
    list: VolumeInfo[]
    count?: number
  }

  interface VolumeCreateRequest {
    name: string
    driver?: string
    labels?: Record<string, string>
  }

  type ComposeAction = 'start' | 'stop' | 'restart'

  interface ComposeService {
    name: string
    containerId: string
    state: string
    status: string
    image: string
  }

  interface ComposeProject {
    name: string
    workingDir: string
    configFiles: string[]
    services: ComposeService[]
  }

  interface ComposeListResponse {
    list: ComposeProject[]
  }

  interface ComposeActionRequest {
    name: string
    action: ComposeAction
  }

  interface ComposeActionResult {
    id: string
    success: boolean
    error?: string
  }

  interface ComposeActionResponse {
    results: ComposeActionResult[]
  }

  interface ComposeLogsRequest {
    name: string
    tail: number
    since?: string
    timestamps?: boolean
  }

  interface ComposeServiceLogs {
    service: string
    containerId: string
    lines: string[]
    error?: string
  }

  interface ComposeLogsResponse {
    nextSince: string
    services: ComposeServiceLogs[]
  }

  interface DockerEvent {
    time: number
    type: string
    action: string
    actorId: string
    actorName: string
    attributes?: Record<string, string>
  }

  interface EventListRequest {
    since: number
    until: number
    limit: number
  }

  interface EventListResponse {
    events: DockerEvent[]
  }
}
