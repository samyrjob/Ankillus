package init

import (
	"bufio"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var InitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize an Ankillus project configuration",
	RunE: func(cmd *cobra.Command, args []string) error {

		newReader := bufio.NewReader(os.Stdin)

		var configuration Configuration

		// Project Configuration
		fmt.Println("Project Settings Configuration\n\n\n")

		projectConfiguration, err := addProjectConfiguration(newReader)
		if err != nil {
			return err
		}

		fmt.Println("Project Created !\n\n\n")

		// Services Configuration
		fmt.Println("Services Configuration\n\n\n")

		serviceConfigurations, err := addServices(newReader)
		if err != nil {
			return err
		}

		// Infrastructure Configuration
		fmt.Println("Infrastructure Configuration\n\n\n")

		infrastructureConfiguration, err := configureInfrastructure(newReader)
		if err != nil {
			return err
		}

		// Assemble Configuration
		configuration.Project = projectConfiguration
		configuration.Services = serviceConfigurations
		configuration.Infrastructure = infrastructureConfiguration

		// Save Configuration
		newEntry := Entry{
			Path:   "./ankillus.yaml",
			Config: &configuration,
		}

		return newEntry.Save()
	},
}
