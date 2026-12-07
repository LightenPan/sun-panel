package dockerApiStructs

// ---------------------------------------------------------------------------
// Docker market
// ---------------------------------------------------------------------------

type MarketCategory struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type MarketSearchReq struct {
	Query    string `json:"query"`
	Category string `json:"category"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

type MarketSearchItem struct {
	Repo        string           `json:"repo"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Stars       int64            `json:"stars"`
	Pulls       int64            `json:"pulls"`
	Official    bool             `json:"official"`
	Categories  []MarketCategory `json:"categories"`
	LogoURL     string           `json:"logoUrl"`
}

type MarketSearchResp struct {
	List     []MarketSearchItem `json:"list"`
	Count    int64              `json:"count"`
	Page     int                `json:"page"`
	HasMore  bool               `json:"hasMore"`
	Filtered bool               `json:"filtered"`
}

type MarketDetailReq struct {
	Repo string `json:"repo"`
}

type MarketDetailResp struct {
	Repo            string           `json:"repo"`
	Description     string           `json:"description"`
	FullDescription string           `json:"fullDescription"`
	Stars           int64            `json:"stars"`
	Pulls           int64            `json:"pulls"`
	Official        bool             `json:"official"`
	Categories      []MarketCategory `json:"categories"`
	LogoURL         string           `json:"logoUrl"`
	Tags            []string         `json:"tags"`
}

type MarketPrepareReq struct {
	Repo string `json:"repo"`
	Tag  string `json:"tag"`
}

type MarketPort struct {
	HostPort      int    `json:"hostPort"`
	ContainerPort int    `json:"containerPort"`
	Protocol      string `json:"protocol"`
}

type MarketVolume struct {
	HostPath      string `json:"hostPath"`
	ContainerPath string `json:"containerPath"`
	ReadOnly      bool   `json:"readOnly"`
}

type MarketEnv struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type MarketInstallReq struct {
	Repo          string         `json:"repo"`
	Tag           string         `json:"tag"`
	Name          string         `json:"name"`
	NetworkMode   string         `json:"networkMode"`
	RestartPolicy string         `json:"restartPolicy"`
	Ports         []MarketPort   `json:"ports"`
	Volumes       []MarketVolume `json:"volumes"`
	Env           []MarketEnv    `json:"env"`
}

type MarketJobStatusReq struct {
	JobID string `json:"jobId"`
}

type MarketJobStatusResp struct {
	Status   string      `json:"status"`
	Message  string      `json:"message"`
	Progress int         `json:"progress"`
	Result   interface{} `json:"result"`
}

type MarketImageInfo struct {
	Image        string   `json:"image"`
	ExposedPorts []string `json:"exposedPorts"`
	Volumes      []string `json:"volumes"`
	Env          []string `json:"env"`
	Entrypoint   []string `json:"entrypoint"`
	Cmd          []string `json:"cmd"`
}

type MarketInstallResult struct {
	ContainerID string `json:"containerId"`
	Name        string `json:"name"`
}

type MarketContainerPort struct {
	IP          string `json:"ip"`
	PublicPort  uint16 `json:"publicPort"`
	PrivatePort uint16 `json:"privatePort"`
	Type        string `json:"type"`
}

type MarketContainerInfo struct {
	ID      string                `json:"id"`
	Name    string                `json:"name"`
	Image   string                `json:"image"`
	State   string                `json:"state"`
	Status  string                `json:"status"`
	Created int64                 `json:"created"`
	Ports   []MarketContainerPort `json:"ports"`
}

type MarketIDReq struct {
	ID string `json:"id"`
}

type MarketRemoveReq struct {
	ID    string `json:"id"`
	Force *bool  `json:"force"`
}
