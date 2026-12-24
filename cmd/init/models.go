package init

type Entry struct {
	Path   string
	Config *Configuration
}

type Configuration struct {
	Project        ProjectConfiguration
	Services       []ServiceConfiguration
	Infrastructure InfrastructureConfiguration
}

type ProjectConfiguration struct {
	ProjectName        string
	ProjectDescription string
}

type ServiceConfiguration struct {
	ServiceName          string
	Language             Language
	RuntimeVersion       string
	EntryPoints          []string
	BuildCommand         string
	StartCommand         string
	Ports                []int
	EnvironmentVariables map[string]string
}

type Language string

const (
	LanguageGo     Language = "go"
	LanguageNodeJS Language = "nodejs"
	LanguagePython Language = "python"
	LanguageJava   Language = "java"
)

type InfrastructureConfiguration struct {
	CPUs             int
	Memory           int
	Replicas         int
	DeploymentRegion DeploymentRegion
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
