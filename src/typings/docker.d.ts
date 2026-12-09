declare namespace Docker {
  interface State {
    actionMenuBar: string | 'container'
    containerList: Docker.Container.Info[]
  }
}

declare namespace Docker.Container {
  type Action = 'start' | 'stop' | 'restart' | 'pause' | 'unpause' | 'kill' | 'remove'

  interface Port {
    ip: string
    privatePort: number
    publicPort: number
    type: 'tcp' | 'udp' | 'sctp'
  }

  interface Info {
    id: string
    name: string
    image: string
    imageID?: string
    command?: string
    networkMode?: string
    createTime: string
    ports: Port[]
    state: string
    status: string
    composeProject?: string
    composeService?: string
    health?: string
    restartCount?: number
    labels?: Record<string, string>
  }

  interface NetworkInfo {
    name: string
    ipAddress: string
    gateway?: string
  }

  interface MountInfo {
    type: string
    source: string
    destination: string
    readOnly: boolean
  }

  interface Detail {
    id: string
    name: string
    image: string
    command: string
    state: string
    status: string
    health?: string
    restartCount?: number
    created: string
    restartPolicy: string
    networkMode: string
    ports: Port[]
    networks: NetworkInfo[]
    mounts: MountInfo[]
    env: string[]
    labels: Record<string, string>
  }

  interface ExecSwitchActionReq {
    id: string
    action: boolean
  }

  interface Stats {
    cpuPercent: number
    memory: number
    cache: number
    ioRead: number
    ioWrite: number
    networkRX: number
    networkTX: number
    shotTime?: string
    runStatus: string
    errorMessage: string
  }

  interface ActionRequest {
    ids: string[]
    action: Action
    force?: boolean
    removeVolumes?: boolean
  }

  interface ActionResult {
    id: string
    success: boolean
    error?: string
  }

  interface ActionResponse {
    results: ActionResult[]
  }

  interface LogsRequest {
    id: string
    tail?: number
    since?: string
    timestamps?: boolean
  }

  interface LogsResponse {
    lines: string[]
    nextSince: string
  }

  interface PortMapping {
    hostPort?: number | null
    containerPort: number
    protocol: 'tcp' | 'udp'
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

  interface CreateRequest {
    name: string
    image: string
    networkMode: 'bridge' | 'host'
    restartPolicy: 'unless-stopped' | 'always' | 'on-failure' | 'no'
    ports: PortMapping[]
    volumes: VolumeMapping[]
    env: EnvVar[]
  }

  interface CreateResponse {
    id: string
  }

  interface RecreateRequest {
    id: string
    pullImage: boolean
  }

  interface RenameRequest {
    id: string
    name: string
  }

  interface FileEntry {
    name: string
    path: string
    type: 'file' | 'directory' | 'symlink' | 'other'
    size: number
    mode: string
    modified: string
  }

  interface FileListResponse {
    path: string
    entries: FileEntry[]
  }

  interface FileReadResponse {
    name: string
    encoding: 'base64'
    content: string
  }

  interface FileWriteRequest {
    id: string
    path: string
    name: string
    encoding: 'base64'
    content: string
    overwrite: boolean
  }
}
