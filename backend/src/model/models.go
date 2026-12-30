package model

import "github.com/uptrace/bun"

type ProjectDeployment struct {
	bun.BaseModel `bun:"table:project_deployment,alias:pd"`

	ID                 int64  `bun:"id,pk,autoincrement"`
	ProjectName        string `bun:"project_name,notnull"`
	ProjectDescription string `bun:"project_description"`
}

type Service struct {
	bun.BaseModel `bun:"table:service,alias:s"`

	ID                   int64             `bun:"id,pk,autoincrement"`
	ServiceName          string            `bun:"service_name,notnull"`
	Language             string            `bun:"language,notnull"`
	RuntimeVersion       string            `bun:"runtime_version,notnull"`
	EntryPoints          []string          `bun:"entry_points,type:jsonb,notnull"`
	BuildCommand         string            `bun:"build_command,notnull"`
	StartCommand         string            `bun:"start_command,notnull"`
	Ports                []int             `bun:"ports,type:jsonb,notnull"`
	EnvironmentVariables map[string]string `bun:"environment_variables,type:jsonb"`
	CPUs                 int               `bun:"cpus,notnull"`
	Memory               int               `bun:"memory,notnull"`
	Replicas             int               `bun:"replicas,notnull"`
	DeploymentRegion     string            `bun:"deployment_region,notnull"`
	ProjectDeploymentID  int64             `bun:"project_deployment_id,notnull"`
	ProjectDeployment    ProjectDeployment `bun:"rel:belongs-to,join:project_deployment_id=id"`
}
