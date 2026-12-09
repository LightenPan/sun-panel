package dockerApiStructs

// ---------------------------------------------------------------------------
// Container management
// ---------------------------------------------------------------------------

type ContainerDetail struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	Image         string             `json:"image"`
	Command       string             `json:"command"`
	State         string             `json:"state"`
	Status        string             `json:"status"`
	Health        string             `json:"health"`
	RestartCount  int                `json:"restartCount"`
	Created       string             `json:"created"`
	RestartPolicy string             `json:"restartPolicy"`
	NetworkMode   string             `json:"networkMode"`
	Ports         []ContainerPort    `json:"ports"`
	Networks      []ContainerNetwork `json:"networks"`
	Mounts        []ContainerMount   `json:"mounts"`
	Env           []string           `json:"env"`
	Labels        map[string]string  `json:"labels"`
}

type ContainerNetwork struct {
	Name      string `json:"name"`
	IPAddress string `json:"ipAddress"`
	Gateway   string `json:"gateway"`
}

type ContainerMount struct {
	Type        string `json:"type"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
	ReadOnly    bool   `json:"readOnly"`
}

type ContainerActionReq struct {
	IDs           []string `json:"ids"`
	Action        string   `json:"action"`
	Force         bool     `json:"force"`
	RemoveVolumes bool     `json:"removeVolumes"`
}

type ContainerActionResult struct {
	ID      string `json:"id"`
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

type ContainerActionResp struct {
	Results []ContainerActionResult `json:"results"`
}

type ContainerRenameReq struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ContainerLogsReq struct {
	ID         string `json:"id"`
	Tail       int    `json:"tail"`
	Since      string `json:"since"`
	Timestamps bool   `json:"timestamps"`
}

type ContainerLogsResp struct {
	Lines     []string `json:"lines"`
	NextSince string   `json:"nextSince"`
}

type ContainerCreateReq struct {
	Name          string         `json:"name"`
	Image         string         `json:"image"`
	NetworkMode   string         `json:"networkMode"`
	RestartPolicy string         `json:"restartPolicy"`
	Ports         []MarketPort   `json:"ports"`
	Volumes       []MarketVolume `json:"volumes"`
	Env           []MarketEnv    `json:"env"`
}

type ContainerCreateResp struct {
	ID string `json:"id"`
}

type ContainerRecreateReq struct {
	ID        string `json:"id"`
	PullImage bool   `json:"pullImage"`
}

type ContainerFileListReq struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

type ContainerFileEntry struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Type     string `json:"type"`
	Size     int64  `json:"size"`
	Mode     string `json:"mode"`
	Modified string `json:"modified"`
}

type ContainerFileListResp struct {
	Path    string               `json:"path"`
	Entries []ContainerFileEntry `json:"entries"`
}

type ContainerFilePathReq struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

type ContainerFileMkdirReq struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

type ContainerFileRenameReq struct {
	ID      string `json:"id"`
	Path    string `json:"path"`
	NewName string `json:"newName"`
}

type ContainerFileDeleteReq struct {
	ID        string `json:"id"`
	Path      string `json:"path"`
	Recursive bool   `json:"recursive"`
}

type ContainerFileReadReq struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

type ContainerFileReadResp struct {
	Name     string `json:"name"`
	Encoding string `json:"encoding"`
	Content  string `json:"content"`
}

type ContainerFileWriteReq struct {
	ID        string `json:"id"`
	Path      string `json:"path"`
	Name      string `json:"name"`
	Encoding  string `json:"encoding"`
	Content   string `json:"content"`
	Overwrite bool   `json:"overwrite"`
}

// ---------------------------------------------------------------------------
// Images
// ---------------------------------------------------------------------------

type ImageInfo struct {
	ID          string   `json:"id"`
	RepoTags    []string `json:"repoTags"`
	RepoDigests []string `json:"repoDigests"`
	Size        int64    `json:"size"`
	Created     int64    `json:"created"`
	Containers  int64    `json:"containers"`
}

type ImagePullReq struct {
	Reference string `json:"reference"`
}

type ImageRemoveReq struct {
	ID    string `json:"id"`
	Force bool   `json:"force"`
}

type ImagePruneReq struct {
	DanglingOnly *bool `json:"danglingOnly"`
}

type ImageCheckUpdateReq struct {
	Reference string `json:"reference"`
}

type ImageCheckUpdateResp struct {
	CurrentDigest   string `json:"currentDigest"`
	RemoteDigest    string `json:"remoteDigest"`
	UpdateAvailable bool   `json:"updateAvailable"`
}

type ImageTagReq struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

type RegistryLoginReq struct {
	Server   string `json:"server"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegistryLoginResp struct {
	IdentityToken string `json:"identityToken,omitempty"`
	Status        string `json:"status"`
}

// ---------------------------------------------------------------------------
// Networks
// ---------------------------------------------------------------------------

type NetworkInfo struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Driver     string            `json:"driver"`
	Scope      string            `json:"scope"`
	Internal   bool              `json:"internal"`
	Subnet     string            `json:"subnet"`
	Gateway    string            `json:"gateway"`
	IPAM       []NetworkIPAM     `json:"ipam"`
	Containers map[string]string `json:"containers"`
}

type NetworkIPAM struct {
	Subnet  string `json:"subnet"`
	Gateway string `json:"gateway"`
}

type NetworkCreateReq struct {
	Name    string `json:"name"`
	Driver  string `json:"driver"`
	Subnet  string `json:"subnet"`
	Gateway string `json:"gateway"`
}

type NetworkIDReq struct {
	ID string `json:"id"`
}

type NetworkConnectReq struct {
	ID          string   `json:"id"`
	ContainerID string   `json:"containerId"`
	Aliases     []string `json:"aliases"`
}

type NetworkDisconnectReq struct {
	ID          string `json:"id"`
	ContainerID string `json:"containerId"`
	Force       bool   `json:"force"`
}

// ---------------------------------------------------------------------------
// Volumes
// ---------------------------------------------------------------------------

type VolumeInfo struct {
	Name       string            `json:"name"`
	Driver     string            `json:"driver"`
	Mountpoint string            `json:"mountpoint"`
	CreatedAt  string            `json:"createdAt"`
	Scope      string            `json:"scope"`
	Labels     map[string]string `json:"labels"`
	RefCount   int64             `json:"refCount"`
	Size       int64             `json:"size"`
	UsageData  *VolumeUsageData  `json:"usageData,omitempty"`
}

type VolumeUsageData struct {
	RefCount int64 `json:"refCount"`
	Size     int64 `json:"size"`
}

type VolumeCreateReq struct {
	Name   string            `json:"name"`
	Driver string            `json:"driver"`
	Labels map[string]string `json:"labels"`
}

type VolumeRemoveReq struct {
	Name  string `json:"name"`
	Force bool   `json:"force"`
}

type VolumePruneResp struct {
	VolumesDeleted []string `json:"volumesDeleted"`
	SpaceReclaimed uint64   `json:"spaceReclaimed"`
}

// ---------------------------------------------------------------------------
// System
// ---------------------------------------------------------------------------

type SystemContainerCount struct {
	Total   int `json:"total"`
	Running int `json:"running"`
	Paused  int `json:"paused"`
	Stopped int `json:"stopped"`
}

type SystemDiskUsageItem struct {
	Total       int64 `json:"total"`
	Active      int64 `json:"active"`
	Size        int64 `json:"size"`
	Reclaimable int64 `json:"reclaimable"`
}

type SystemDiskUsage struct {
	Images     SystemDiskUsageItem `json:"images"`
	Containers SystemDiskUsageItem `json:"containers"`
	Volumes    SystemDiskUsageItem `json:"volumes"`
	BuildCache SystemDiskUsageItem `json:"buildCache"`
}

type SystemInfoResp struct {
	Version     string               `json:"version"`
	APIVersion  string               `json:"apiVersion"`
	OS          string               `json:"os"`
	Arch        string               `json:"arch"`
	CPUs        int                  `json:"cpus"`
	MemoryTotal int64                `json:"memoryTotal"`
	Containers  SystemContainerCount `json:"containers"`
	Images      int                  `json:"images"`
	Networks    int                  `json:"networks"`
	Volumes     int                  `json:"volumes"`
	DiskUsage   SystemDiskUsage      `json:"diskUsage"`
}

type SystemPruneReq struct {
	Containers bool `json:"containers"`
	Images     bool `json:"images"`
	Networks   bool `json:"networks"`
	Volumes    bool `json:"volumes"`
	BuildCache bool `json:"buildCache"`
}

type SystemPruneResp struct {
	Containers     SpaceReclaimed `json:"containers"`
	Images         SpaceReclaimed `json:"images"`
	Networks       SpaceReclaimed `json:"networks"`
	Volumes        SpaceReclaimed `json:"volumes"`
	BuildCache     SpaceReclaimed `json:"buildCache"`
	SpaceReclaimed uint64         `json:"spaceReclaimed"`
}

type SpaceReclaimed struct {
	Deleted        []string `json:"deleted"`
	SpaceReclaimed uint64   `json:"spaceReclaimed"`
}

// ---------------------------------------------------------------------------
// Compose
// ---------------------------------------------------------------------------

type ComposeServiceInfo struct {
	Name        string `json:"name"`
	ContainerID string `json:"containerId"`
	State       string `json:"state"`
	Status      string `json:"status"`
	Image       string `json:"image"`
}

type ComposeProjectInfo struct {
	Name        string               `json:"name"`
	WorkingDir  string               `json:"workingDir"`
	ConfigFiles []string             `json:"configFiles"`
	Services    []ComposeServiceInfo `json:"services"`
}

type ComposeActionReq struct {
	Name   string `json:"name"`
	Action string `json:"action"`
}

type ComposeLogsReq struct {
	Name       string `json:"name"`
	Tail       int    `json:"tail"`
	Since      string `json:"since"`
	Timestamps bool   `json:"timestamps"`
}

type ComposeServiceLogs struct {
	Service     string   `json:"service"`
	ContainerID string   `json:"containerId"`
	Lines       []string `json:"lines"`
	Error       string   `json:"error,omitempty"`
}

type ComposeLogsResp struct {
	NextSince string               `json:"nextSince"`
	Services  []ComposeServiceLogs `json:"services"`
}

// ---------------------------------------------------------------------------
// Events
// ---------------------------------------------------------------------------

type DockerEventInfo struct {
	Time       int64             `json:"time"`
	Type       string            `json:"type"`
	Action     string            `json:"action"`
	ActorID    string            `json:"actorId"`
	ActorName  string            `json:"actorName"`
	Attributes map[string]string `json:"attributes"`
}

type DockerEventsReq struct {
	Since int64 `json:"since"`
	Until int64 `json:"until"`
	Limit int   `json:"limit"`
}

type DockerEventsResp struct {
	Events []DockerEventInfo `json:"events"`
}

// ---------------------------------------------------------------------------
// Exec
// ---------------------------------------------------------------------------

type ContainerExecMessage struct {
	Type string `json:"type"`
	Data string `json:"data,omitempty"`
	Cols uint   `json:"cols,omitempty"`
	Rows uint   `json:"rows,omitempty"`
}
