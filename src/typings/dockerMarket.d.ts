declare namespace DockerMarket {
  type JobStatus = 'pending' | 'pulling' | 'inspecting' | 'creating' | 'starting' | 'done' | 'error'
  type NetworkMode = 'bridge' | 'host'
  type Protocol = 'tcp' | 'udp'
  type RestartPolicy = 'unless-stopped' | 'always' | 'on-failure' | 'no'

  interface Category {
    name: string
    slug: string
  }

  interface SearchRequest {
    query: string
    category: string
    page: number
    pageSize: number
  }

  interface SearchItem {
    repo: string
    name: string
    description: string
    stars: number
    pulls: number
    official: boolean
    categories: Category[]
    logoUrl: string
  }

  interface SearchResponse {
    list: SearchItem[]
    count: number
    page: number
    hasMore: boolean
    filtered: boolean
  }

  interface Detail {
    repo: string
    description: string
    fullDescription: string
    stars: number
    pulls: number
    official: boolean
    categories: Category[]
    logoUrl: string
    tags: string[]
  }

  interface JobCreated {
    jobId: string
  }

  interface PrepareResult {
    image: string
    exposedPorts: string[]
    volumes: string[]
    env: string[]
    entrypoint: string[]
    cmd: string[]
  }

  interface InstallResult {
    containerId: string
    name: string
  }

  interface JobState {
    status: JobStatus
    message: string
    progress: number
    result?: PrepareResult | InstallResult
  }

  interface PortRow {
    hostPort: number | null
    containerPort: number | null
    protocol: Protocol
  }

  interface PortMapping {
    hostPort?: number
    containerPort: number
    protocol: Protocol
  }

  interface VolumeMapping {
    hostPath: string
    containerPath: string
    readOnly: boolean
  }

  interface EnvVar {
    key: string
    value: string
  }

  interface InstallForm {
    name: string
    networkMode: NetworkMode
    restartPolicy: RestartPolicy
  }

  interface InstallRequest {
    repo: string
    tag: string
    name: string
    networkMode: NetworkMode
    restartPolicy: RestartPolicy
    ports: PortMapping[]
    volumes: VolumeMapping[]
    env: EnvVar[]
  }

  interface InstalledPort {
    ip: string
    publicPort: number
    privatePort: number
    type: string
  }

  interface InstalledItem {
    id: string
    name: string
    image: string
    state: string
    status: string
    created: number
    ports: InstalledPort[]
  }

  interface InstalledResponse {
    list: InstalledItem[]
    count: number
  }
}
