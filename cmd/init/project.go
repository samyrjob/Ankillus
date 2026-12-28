package init

import (
	config "ankillus/pkg/configuration"
	"bufio"
	"fmt"
	"strings"
)

func addProjectConfiguration(newReader *bufio.Reader) (config.ProjectConfiguration, error) {

	var projectConfiguration config.ProjectConfiguration

	fmt.Println("Project Configuration\n\n\n")

	fmt.Println("Project Name:")
	projectName, err := newReader.ReadString('\n')
	if err != nil {
		return config.ProjectConfiguration{}, err
	}

	projectNameTrimmed := strings.TrimSpace(projectName)
	if err = isValidName(&projectNameTrimmed); err != nil {
		return config.ProjectConfiguration{}, err
	}

	fmt.Println("Description\n\n\n")

	projectDescription, err := newReader.ReadString('\n')
	if err != nil {
		return config.ProjectConfiguration{}, err
	}

	projectDescriptionTrimmed := strings.TrimSpace(projectDescription)

	projectConfiguration.ProjectName = projectNameTrimmed
	projectConfiguration.ProjectDescription = projectDescriptionTrimmed

	return projectConfiguration, nil
}
