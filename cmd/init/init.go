package init

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var InitCmd = &cobra.Command{
	Use:   "init",
	Short: "Print a friendly greeting",
	// Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {

		// Project COnfiguration Settings Part
		var projectConfiguration ProjectConfiguration

		var projectName string
		var projectDescription string

		newReader := bufio.NewReader(os.Stdin)

		fmt.Println("Project Configuration: \n\n\n")
		fmt.Println("Project Name: ")
		projectName, err := newReader.ReadString('\n')
		if err != nil {
			return err
		}

		projectNameTrimmed := strings.TrimSpace(projectName)
		if err = isValidName(&projectNameTrimmed); err != nil {
			return err
		}

		fmt.Println("Description: ")
		projectDescription, err = newReader.ReadString('\n')
		if err != nil {
			return err
		}

		projectConfiguration.ProjectName = projectNameTrimmed
		projectConfiguration.ProjectDescription = strings.TrimSpace(projectDescription)

		fmt.Println("Project Created !")

		// // Services Configuration
		// fmt.Println("Services Configuration: \n\n\n")

		// serviceQuestions := gocliselect.NewMenu("Would you like to add a new service ? ")
		// serviceQuestions.AddItem("Yes", "y")
		// serviceQuestions.AddItem("No", "n")
		// choice := serviceQuestions.Display()
		// if choice == "yes" {

		// 	var serviceName string
		// 	var language Language
		// 	var runtimeVersion string
		// 	var entryPoint string

		// 	fmt.Println("Service Name:")
		// 	fmt.Scan(&serviceName)
		// 	languageMenu := gocliselect.NewMenu("Language:")
		// 	languageMenu.AddItem("Node.js", "node")
		// 	languageMenu.AddItem("Go", "go")
		// 	languageMenu.AddItem("Python", "python")
		// 	languageMenu.AddItem("Java", "java")
		// 	languageChoice := languageMenu.Display()
		// 	switch languageChoice {
		// 	case "Node.js":
		// 		language = LanguageNodeJS
		// 	case "Go":
		// 		language = LanguageGo
		// 	case "Python":
		// 		language = LanguagePython
		// 	case "Java":
		// 		language = LanguageJava
		// 	}
		// 	fmt.Println("Runtime Version:")
		// 	fmt.Scan(&runtimeVersion)

		// 	fmt.Println("Add an entry Point:")
		// 	fmt.Scan(&entryPoint)

		// 	noEntryPoint = false;

		// 	while (noEntryPoint){

		// 		entryPointQuestions := gocliselect.NewMenu("Would you like to add another entry point ? ")
		// 		entryPointQuestions.AddItem("Yes", "y")
		// 		entryPointQuestions.AddItem("No", "n")
		// 		addEntryPointchoice := entryPointQuestions.Display()
		// 	}

		// }

		return nil
	},
}

// VALIDATORS

func isValidName(projectName *string) error {
	// 1. Check whether the pointer is nil
	if projectName == nil {
		return errors.New("project name cannot be empty")
	}

	// 2. Check whether the string is empty after trimming whitespace
	if strings.TrimSpace(*projectName) == "" {
		return errors.New("project name cannot be empty")
	}

	// 3. Return true if both validations pass
	return nil
}
