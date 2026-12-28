package init

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	config "ankillus/pkg/configuration"

	"github.com/nexidian/gocliselect"
)

func addServices(newReader *bufio.Reader) ([]config.ServiceConfiguration, error) {

	var serviceConfigurations []config.ServiceConfiguration

	for {
		fmt.Println("Service Name:")
		fmt.Print(">")

		var serviceConfiguration config.ServiceConfiguration

		serviceConfiguration, err := addServiceConfiguration(serviceConfiguration, newReader)
		if err != nil {
			return nil, err
		}

		serviceConfigurations = append(serviceConfigurations, serviceConfiguration)

		addServicesMenu := gocliselect.NewMenu("Would you like to add a new Service:")
		addServicesMenu.AddItem("Yes", "y")
		addServicesMenu.AddItem("No", "n")

		choice := addServicesMenu.Display()

		if choice == "y" {
			continue
		}

		return serviceConfigurations, nil
	}
}

func addServiceConfiguration(serviceConfiguration config.ServiceConfiguration, newReader *bufio.Reader) (config.ServiceConfiguration, error) {

	// Service Name
	serviceName, err := newReader.ReadString('\n')
	if err != nil {
		return config.ServiceConfiguration{}, err
	}

	serviceNameTrimmed := strings.TrimSpace(serviceName)
	if err = isValidName(&serviceNameTrimmed); err != nil {
		return config.ServiceConfiguration{}, err
	}

	serviceConfiguration.ServiceName = serviceNameTrimmed

	// Language Choice
	languageMenu := gocliselect.NewMenu("Language:")
	languageMenu.AddItem("Node.js", "node")
	languageMenu.AddItem("Go", "go")
	languageMenu.AddItem("Python", "python")
	languageMenu.AddItem("Java", "java")

	languageChoice := languageMenu.Display()

	var language config.Language

	switch languageChoice {
	case "node":
		language = config.LanguageNodeJS
	case "go":
		language = config.LanguageGo
	case "python":
		language = config.LanguagePython
	case "java":
		language = config.LanguageJava
	}

	serviceConfiguration.Language = language

	// Runtime Version
	fmt.Println("Runtime Version:")
	fmt.Print(">")

	runtimeVersion, err := newReader.ReadString('\n')
	if err != nil {
		return config.ServiceConfiguration{}, err
	}

	runtimeVersionTrimmed := strings.TrimSpace(runtimeVersion)
	if err = isValidName(&runtimeVersionTrimmed); err != nil {
		return config.ServiceConfiguration{}, err
	}

	serviceConfiguration.RuntimeVersion = runtimeVersionTrimmed

	// Entry Points
	entryPoints, err := addEntryPoints(newReader)
	if err != nil {
		return config.ServiceConfiguration{}, err
	}

	serviceConfiguration.EntryPoints = entryPoints

	// Build Command
	fmt.Println("Build Command:")
	fmt.Print(">")

	buildCommand, err := newReader.ReadString('\n')
	if err != nil {
		return config.ServiceConfiguration{}, err
	}

	buildCommandTrimmed := strings.TrimSpace(buildCommand)
	if err = isValidName(&buildCommandTrimmed); err != nil {
		return config.ServiceConfiguration{}, err
	}

	serviceConfiguration.BuildCommand = buildCommandTrimmed

	// Start Command
	fmt.Println("Start Command:")
	fmt.Print(">")

	startCommand, err := newReader.ReadString('\n')
	if err != nil {
		return config.ServiceConfiguration{}, err
	}

	startCommandTrimmed := strings.TrimSpace(startCommand)
	if err = isValidName(&startCommandTrimmed); err != nil {
		return config.ServiceConfiguration{}, err
	}

	serviceConfiguration.StartCommand = startCommandTrimmed

	// Ports
	ports, err := addPorts(newReader)
	if err != nil {
		return config.ServiceConfiguration{}, err
	}

	serviceConfiguration.Ports = ports

	// Environment Variables
	environmentVariables, err := addEnvironmentVariables(newReader)
	if err != nil {
		return config.ServiceConfiguration{}, err
	}

	serviceConfiguration.EnvironmentVariables = environmentVariables

	// Infrastructure Configuration
	fmt.Println("Infrastructure Configuration\n\n\n")

	infrastructureConfiguration, err := configureInfrastructure(newReader)
	if err != nil {
		return config.ServiceConfiguration{}, err
	}

	serviceConfiguration.Infrastructure = infrastructureConfiguration

	return serviceConfiguration, nil
}

// ENTRY POINTS

func addEntryPoints(newReader *bufio.Reader) ([]string, error) {

	var entryPoints []string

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

	for {
		entryPointQuestions := gocliselect.NewMenu("Would you like to add another entry point?")
		entryPointQuestions.AddItem("Yes", "y")
		entryPointQuestions.AddItem("No", "n")

		choice := entryPointQuestions.Display()

		if choice == "n" {
			break
		}

		fmt.Println("New Entry Point:")
		fmt.Print(">")

		entryPoint, err = newReader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		entryPointTrimmed = strings.TrimSpace(entryPoint)
		if err = isValidName(&entryPointTrimmed); err != nil {
			return nil, err
		}

		entryPoints = append(entryPoints, entryPointTrimmed)
	}

	return entryPoints, nil
}

// PORTS

func addPorts(newReader *bufio.Reader) ([]int, error) {

	var ports []int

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

	port, err := strconv.Atoi(portNumberTrimmed)
	if err != nil {
		return nil, err
	}

	if err = isValidPort(port); err != nil {
		return nil, err
	}

	ports = append(ports, port)

	for {
		addPortQuestions := gocliselect.NewMenu("Would you like to add another mapped port?")
		addPortQuestions.AddItem("Yes", "y")
		addPortQuestions.AddItem("No", "n")

		choice := addPortQuestions.Display()

		if choice == "n" {
			break
		}

		fmt.Println("New Port:")
		fmt.Print(">")

		portNumber, err = newReader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		portNumberTrimmed = strings.TrimSpace(portNumber)
		if err = isValidName(&portNumberTrimmed); err != nil {
			return nil, err
		}

		port, err = strconv.Atoi(portNumberTrimmed)
		if err != nil {
			return nil, err
		}

		if err = isValidPort(port); err != nil {
			return nil, err
		}

		ports = append(ports, port)
	}

	return ports, nil
}

// ENVIRONMENT VARIABLES

func addEnvironmentVariables(newReader *bufio.Reader) (map[string]string, error) {

	environmentVariables := make(map[string]string)

	for {
		envChoiceQuestions := gocliselect.NewMenu("Would you like to add an Environment Variable?")
		envChoiceQuestions.AddItem("Yes", "y")
		envChoiceQuestions.AddItem("No", "n")

		choice := envChoiceQuestions.Display()

		if choice == "n" {
			break
		}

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

		environmentVariableSecret, err := newReader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		environmentVariableSecret = strings.TrimRight(environmentVariableSecret, "\r\n")

		environmentVariables[environmentVariableTrimmed] = environmentVariableSecret
	}

	return environmentVariables, nil
}
