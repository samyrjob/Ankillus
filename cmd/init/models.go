package init

type Entry struct {
	Path   string
	Config *Configuration
}

type Configuration struct {
	Project        ProjectConfiguration        `yaml:"project"`
	Services       []ServiceConfiguration      `yaml:"services"`
	Infrastructure InfrastructureConfiguration `yaml:"infrastructure"`
}

type ProjectConfiguration struct {
	ProjectName        string `yaml:"name"`
	ProjectDescription string `yaml:"description,omitempty"`
}

type ServiceConfiguration struct {
	ServiceName          string            `yaml:"name"`
	Language             Language          `yaml:"language"`
	RuntimeVersion       string            `yaml:"runtime_version"`
	EntryPoints          []string          `yaml:"entry_points"`
	BuildCommand         string            `yaml:"build_command"`
	StartCommand         string            `yaml:"start_command"`
	Ports                []int             `yaml:"ports"`
	EnvironmentVariables map[string]string `yaml:"environment_variables,omitempty"`
}

type Language string

const (
	LanguageGo     Language = "go"
	LanguageNodeJS Language = "nodejs"
	LanguagePython Language = "python"
	LanguageJava   Language = "java"
)

type InfrastructureConfiguration struct {
	CPUs             int              `yaml:"cpus"`
	Memory           int              `yaml:"memory"`
	Replicas         int              `yaml:"replicas"`
	DeploymentRegion DeploymentRegion `yaml:"deployment_region"`
}

type DeploymentRegion string

const (
	// Europe
	RegionEUWest    DeploymentRegion = "eu-west"
	RegionEUCentral DeploymentRegion = "eu-central"
	RegionEUNorth   DeploymentRegion = "eu-north"
	RegionEUSouth   DeploymentRegion = "eu-south"

	// North America
	RegionUSEast    DeploymentRegion = "us-east"
	RegionUSCentral DeploymentRegion = "us-central"
	RegionUSWest    DeploymentRegion = "us-west"
	RegionCACentral DeploymentRegion = "ca-central"
	RegionCAWest    DeploymentRegion = "ca-west"

	// South America
	RegionSAEast DeploymentRegion = "sa-east"
	RegionSAWest DeploymentRegion = "sa-west"

	// Africa
	RegionAFSouth DeploymentRegion = "af-south"

	// Middle East
	RegionMECentral DeploymentRegion = "me-central"
	RegionMEWest    DeploymentRegion = "me-west"

	// Asia
	RegionAPSouth     DeploymentRegion = "ap-south"
	RegionAPSoutheast DeploymentRegion = "ap-southeast"
	RegionAPNortheast DeploymentRegion = "ap-northeast"
	RegionAPEast      DeploymentRegion = "ap-east"

	// Oceania
	RegionOCEast  DeploymentRegion = "oc-east"
	RegionOCSouth DeploymentRegion = "oc-south"
)
