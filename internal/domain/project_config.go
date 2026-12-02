package domain

// DevToolProjectConfig mirrors the optional devtool.yml / devtool.yaml configuration file inside a project folder.
type DevToolProjectConfig struct {
	Name      string   `yaml:"name" json:"name"`
	Code      string   `yaml:"code" json:"code"`
	Domain    string   `yaml:"domain" json:"domain"`
	HTTPS     bool     `yaml:"https" json:"https"`
	Branch    string   `yaml:"branch" json:"branch"`
	Runtime   string   `yaml:"runtime" json:"runtime"`
	Database  string   `yaml:"database" json:"database"`
	Databases []string `yaml:"databases" json:"databases"`
	Services  []string `yaml:"services" json:"services"`
}

// ProjectDirectoryInspection captures auto-detected workspace metadata and parsed devtool.yml config.
type ProjectDirectoryInspection struct {
	Path           string   `json:"path"`
	FolderName     string   `json:"folder_name"`
	Name           string   `json:"name"`
	Code           string   `json:"code"`
	Domain         string   `json:"domain"`
	UseHTTPS       bool     `json:"use_https"`
	HasGit         bool     `json:"has_git"`
	Branch         string   `json:"branch"`
	Runtime        string   `json:"runtime"`
	Languages      []string `json:"languages"`
	Frameworks     []string `json:"frameworks"`
	DatabaseRefs   []string `json:"database_refs"`
	ServiceRefs    []string `json:"service_refs"`
	HasConfigFile  bool     `json:"has_config_file"`
	ConfigFilePath string   `json:"config_file_path,omitempty"`
}
