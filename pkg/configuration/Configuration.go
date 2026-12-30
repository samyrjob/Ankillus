package configuration

type Configuration struct {
	Project  ProjectConfiguration   `yaml:"project" json:"project"`
	Services []ServiceConfiguration `yaml:"services" json:"services"`
}

type ProjectConfiguration struct {
	ProjectName        string `yaml:"name" json:"name"`
	ProjectDescription string `yaml:"description,omitempty" json:"description,omitempty"`
}

type ServiceConfiguration struct {
	ServiceName          string                      `yaml:"name" json:"name"`
	Language             Language                    `yaml:"language" json:"language"`
	RuntimeVersion       string                      `yaml:"runtime_version" json:"runtime_version"`
	EntryPoints          []string                    `yaml:"entry_points" json:"entry_points"`
	BuildCommand         string                      `yaml:"build_command" json:"build_command"`
	StartCommand         string                      `yaml:"start_command" json:"start_command"`
	Ports                []int                       `yaml:"ports" json:"ports"`
	EnvironmentVariables map[string]string           `yaml:"environment_variables,omitempty" json:"environment_variables,omitempty"`
	Infrastructure       InfrastructureConfiguration `yaml:"infrastructure" json:"infrastructure"`
}

type Language string

const (
	LanguageGo     Language = "go"
	LanguageNodeJS Language = "nodejs"
	LanguagePython Language = "python"
	LanguageJava   Language = "java"
)

type InfrastructureConfiguration struct {
	CPUs             int              `yaml:"cpus" json:"cpus"`
	Memory           int              `yaml:"memory" json:"memory"`
	Replicas         int              `yaml:"replicas" json:"replicas"`
	DeploymentRegion DeploymentRegion `yaml:"deployment_region" json:"deployment_region"`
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
