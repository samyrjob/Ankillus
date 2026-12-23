package init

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
	CPU              string
	Memory           string
	Replicas         int
	DeploymentRegion string
}
