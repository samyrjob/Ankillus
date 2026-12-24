package init

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/nexidian/gocliselect"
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

		projectDescriptionTrimmed := strings.TrimSpace(projectDescription)

		projectConfiguration.ProjectName = projectNameTrimmed
		projectConfiguration.ProjectDescription = projectDescriptionTrimmed

		fmt.Println("Project Created !")

		// Services Configuration
		fmt.Println("Services Configuration: \n\n\n")
		addService(newReader)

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

	// 3. Return nil if both validations pass
	return nil
}

func isValidPort(portNumber int) error {

	//Validate the inserted port between 1–65535
	if portNumber > 65535 || portNumber < 1 {
		return errors.New("Port number must be between range 1-65535")
	}

	// 3. Return nil if port number is within range 1 - 65535
	return nil
}

// HELPERS

func addService(newReader *bufio.Reader) error {

	var serviceConfiguration ServiceConfiguration

	// VARIABLES DEFINTION
	var serviceName string
	var language Language
	var runtimeVersion string
	var entryPoints []string
	var buildCommand string
	var startCommand string
	var ports []int
	var environmentVariables map[string]string

	// Service Name
	fmt.Println("Service Name:")
	fmt.Print(">")

	serviceName, err := newReader.ReadString('\n')
	if err != nil {
		return err
	}
	serviceNameTrimmed := strings.TrimSpace(serviceName)
	if err = isValidName(&serviceNameTrimmed); err != nil {
		return err
	}

	serviceConfiguration.ServiceName = serviceNameTrimmed

	// language Choice
	languageMenu := gocliselect.NewMenu("Language:")
	languageMenu.AddItem("Node.js", "node")
	languageMenu.AddItem("Go", "go")
	languageMenu.AddItem("Python", "python")
	languageMenu.AddItem("Java", "java")
	languageChoice := languageMenu.Display()

	switch languageChoice {
	case "node":
		language = LanguageNodeJS
	case "go":
		language = LanguageGo
	case "python":
		language = LanguagePython
	case "java":
		language = LanguageJava
	}
	serviceConfiguration.Language = language

	// runtime version
	fmt.Println("Runtime Version:")
	fmt.Print(">")
	runtimeVersion, err2 := newReader.ReadString('\n')
	if err2 != nil {
		return err2
	}
	runtimeVersionTrimmed := strings.TrimSpace(runtimeVersion)
	if err = isValidName(&runtimeVersionTrimmed); err != nil {
		return err
	}

	serviceConfiguration.RuntimeVersion = runtimeVersionTrimmed

	//ENTRY POINT(S)
	entryPoints, err3 := addEntryPoints(entryPoints, newReader)
	if err3 != nil {
		return err3
	}
	serviceConfiguration.EntryPoints = entryPoints

	// Build command
	fmt.Println("Build Command:")
	fmt.Print(">")
	buildCommand, err4 := newReader.ReadString('\n')
	if err4 != nil {
		return err4
	}

	buildCommandTrimmed := strings.TrimSpace(buildCommand)
	if err = isValidName(&buildCommandTrimmed); err != nil {
		return err
	}

	serviceConfiguration.BuildCommand = buildCommandTrimmed

	// Start command
	fmt.Println("Start Command:")
	fmt.Print(">")
	startCommand, err5 := newReader.ReadString('\n')
	if err5 != nil {
		return err5
	}
	startCommandTrimmed := strings.TrimSpace(startCommand)
	if err = isValidName(&startCommandTrimmed); err != nil {
		return err
	}

	serviceConfiguration.StartCommand = startCommandTrimmed

	// Ports registration
	ports, err6 := addPorts(ports, newReader)
	if err6 != nil {
		return err6
	}
	serviceConfiguration.Ports = ports

	// Environement variables registration
	environmentVariables, err = addEnvironmentVariables(environmentVariables, newReader)
	if err != nil {
		return err
	}

	return nil

}

// HELPER METHOD OF SERVICE CONFIGURATION

func addEntryPoints(entryPoints []string, newReader *bufio.Reader) ([]string, error) {

	var entryPoint string
	var noEntryPoint = true
	fmt.Println("Add an entry Point:")
	fmt.Print(">")
	entryPoint, err := newReader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	entryPointTrimmed := strings.TrimSpace(entryPoint)
	if err = isValidName(&entryPointTrimmed); err != nil {
		return nil, err
	}
	entryPoints = append(entryPoints, entryPointTrimmed)

	for noEntryPoint {

		entryPointQuestions := gocliselect.NewMenu("Would you like to add another entry point ? ")
		entryPointQuestions.AddItem("Yes", "y")
		entryPointQuestions.AddItem("No", "n")
		addEntryPointchoice := entryPointQuestions.Display()
		if addEntryPointchoice == "n" {
			noEntryPoint = false
		} else {
			var entryPoint string
			fmt.Println("New Entry Point:")
			fmt.Print(">")
			fmt.Scan(&entryPoint)
			entryPoint, err := newReader.ReadString('\n')
			if err != nil {
				return nil, err
			}
			entryPointTrimmed := strings.TrimSpace(entryPoint)
			if err = isValidName(&entryPointTrimmed); err != nil {
				return nil, err
			}
			entryPoints = append(entryPoints, entryPointTrimmed)
		}
	}
	return entryPoints, nil

}

func addPorts(ports []int, newReader *bufio.Reader) ([]int, error) {

	var portNumber string
	var flag = true
	fmt.Println("Type the Port the service listens to:")
	fmt.Print(">")
	portNumber, err := newReader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	portNumberTrimmed := strings.TrimSpace(portNumber)
	if err = isValidName(&portNumberTrimmed); err != nil {
		return nil, err
	}
	port, err1 := strconv.Atoi(portNumberTrimmed)
	if err1 != nil {
		return nil, err1
	}
	err2 := isValidPort(port)
	if err2 != nil {
		return nil, err2
	}
	ports = append(ports, port)

	for flag {

		addPortQuestions := gocliselect.NewMenu("Would you like to add another mapped port ? ")
		addPortQuestions.AddItem("Yes", "y")
		addPortQuestions.AddItem("No", "n")
		addEntryPointchoice := addPortQuestions.Display()
		if addEntryPointchoice == "n" {
			flag = false
		} else {
			var portNumber string
			fmt.Println("New Entry Point:")
			fmt.Print(">")
			portNumber, err := newReader.ReadString('\n')
			if err != nil {
				return nil, err
			}
			portNumberTrimmed := strings.TrimSpace(portNumber)
			if err = isValidName(&portNumberTrimmed); err != nil {
				return nil, err
			}
			port, err1 := strconv.Atoi(portNumberTrimmed)
			if err1 != nil {
				return nil, err1
			}
			err2 := isValidPort(port)
			if err2 != nil {
				return nil, err2
			}
			ports = append(ports, port)

		}
	}
	return ports, nil

}

func addEnvironmentVariables(environmentVariables map[string]string, newReader *bufio.Reader) (map[string]string, error) {

	environmentVariables = make(map[string]string)

	var flag = true

	for flag {
		envChoiceQuestions := gocliselect.NewMenu("Would you like to add an Environement Variable ? ")
		envChoiceQuestions.AddItem("Yes", "y")
		envChoiceQuestions.AddItem("No", "n")
		choice := envChoiceQuestions.Display()
		if choice == "y" {
			var environmentVariable string
			var environmentVariableSecret string
			fmt.Println("Environment Variable Name:")
			fmt.Print(">")
			environmentVariable, err := newReader.ReadString('\n')
			if err != nil {
				return nil, err
			}
			environmentVariableTrimmed := strings.TrimSpace(environmentVariable)
			if err = isValidName(&environmentVariableTrimmed); err != nil {
				return nil, err
			}
			fmt.Println("Secret:")
			fmt.Print(">")
			environmentVariableSecret, err1 := newReader.ReadString('\n')
			if err1 != nil {
				return nil, err1
			}

			environmentVariables[environmentVariableTrimmed] = environmentVariableSecret
		} else if choice == "n" {
			flag = false
		}

	}
	return environmentVariables, nil

}
