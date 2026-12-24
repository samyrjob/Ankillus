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
	"gopkg.in/yaml.v2"
)

var InitCmd = &cobra.Command{
	Use:   "init",
	Short: "Print a friendly greeting",
	// Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {

		// One buffer reader used across all operations
		newReader := bufio.NewReader(os.Stdin)

		//Declaration of the entry of the configuration file
		var newEntry Entry

		//Declaration of the main configuration bloc
		var configuration Configuration

		// Declaration of all Configuration blocks
		var projectConfiguration ProjectConfiguration
		var serviceConfigurations []ServiceConfiguration
		var infrastructureConfiguration InfrastructureConfiguration

		// Project Configuration Settings Part
		fmt.Println("Project Settings Configuration \n\n\n")
		var err error
		projectConfiguration, err = addProjectConfiguration(newReader)
		if err != nil {
			return err
		}

		fmt.Println("Project Created !\n\n\n")

		// Services Configuration
		fmt.Println("Services Configuration \n\n\n")
		serviceConfigurations, err = addServices(newReader)
		if err != nil {
			return err
		}

		// Infrastructure Configuration
		fmt.Println("Infrastructure Configuration \n\n\n")
		infrastructureConfiguration, err = configureInfrastructure(newReader)
		if err != nil {
			return err
		}

		configuration.Project = projectConfiguration
		configuration.Services = serviceConfigurations
		configuration.Infrastructure = infrastructureConfiguration

		newEntry.Path = "./ankillus.yaml"
		newEntry.Config = &configuration
		err = newEntry.Save()
		if err != nil {
			return err
		}

		return nil
	},
}

func (r *Entry) Save() error {
	buf, err := yaml.Marshal(r.Config)
	if err != nil {
		return err
	}

	return os.WriteFile(r.Path, buf, 0644)

}

func (r *Entry) Load() error {

	buf, err := os.ReadFile(r.Path)
	if err != nil {
		return err
	}

	c := &Configuration{}
	err = yaml.Unmarshal(buf, c)
	if err != nil {
		return err
	}

	r.Config = c
	return nil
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

func addProjectConfiguration(newReader *bufio.Reader) (ProjectConfiguration, error) {

	var projectConfiguration ProjectConfiguration

	// variables Declaration
	var projectName string
	var projectDescription string

	fmt.Println("Project Configuration \n\n\n")
	fmt.Println("Project Name: ")
	projectName, err := newReader.ReadString('\n')
	if err != nil {
		return ProjectConfiguration{}, err
	}

	projectNameTrimmed := strings.TrimSpace(projectName)
	if err = isValidName(&projectNameTrimmed); err != nil {
		return ProjectConfiguration{}, err
	}

	fmt.Println("Description \n\n\n")
	projectDescription, err = newReader.ReadString('\n')
	if err != nil {
		return ProjectConfiguration{}, err
	}

	projectDescriptionTrimmed := strings.TrimSpace(projectDescription)

	projectConfiguration.ProjectName = projectNameTrimmed
	projectConfiguration.ProjectDescription = projectDescriptionTrimmed

	return projectConfiguration, nil

}

func addServices(newReader *bufio.Reader) ([]ServiceConfiguration, error) {

	var serviceConfigurations = []ServiceConfiguration{}

	for {
		// Service Name
		fmt.Println("Service Name:")
		fmt.Print(">")
		var serviceConfiguration ServiceConfiguration
		serviceConfiguration, err := addServiceConfiguration(serviceConfiguration, newReader)
		if err != nil {
			return []ServiceConfiguration{}, err
		}
		serviceConfigurations = append(serviceConfigurations, serviceConfiguration)

		// Proposing to add a new Service
		addServicesMenu := gocliselect.NewMenu("Would you like to add a new Service:")
		addServicesMenu.AddItem("Yes", "y")
		addServicesMenu.AddItem("No", "n")
		choice := addServicesMenu.Display()
		if choice == "y" {
			continue
		} else {
			return serviceConfigurations, nil
		}
	}

}

func addServiceConfiguration(serviceConfiguration ServiceConfiguration, newReader *bufio.Reader) (ServiceConfiguration, error) {

	// VARIABLES DEFINTION
	var serviceName string
	var language Language
	var runtimeVersion string
	var entryPoints []string
	var buildCommand string
	var startCommand string
	var ports []int
	var environmentVariables map[string]string

	serviceName, err := newReader.ReadString('\n')
	if err != nil {
		return ServiceConfiguration{}, err
	}
	serviceNameTrimmed := strings.TrimSpace(serviceName)
	if err = isValidName(&serviceNameTrimmed); err != nil {
		return ServiceConfiguration{}, err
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
		return ServiceConfiguration{}, err2
	}
	runtimeVersionTrimmed := strings.TrimSpace(runtimeVersion)
	if err = isValidName(&runtimeVersionTrimmed); err != nil {
		return ServiceConfiguration{}, err
	}

	serviceConfiguration.RuntimeVersion = runtimeVersionTrimmed

	//ENTRY POINT(S)
	entryPoints, err3 := addEntryPoints(entryPoints, newReader)
	if err3 != nil {
		return ServiceConfiguration{}, err3
	}
	serviceConfiguration.EntryPoints = entryPoints

	// Build command
	fmt.Println("Build Command:")
	fmt.Print(">")
	buildCommand, err4 := newReader.ReadString('\n')
	if err4 != nil {
		return ServiceConfiguration{}, err4
	}

	buildCommandTrimmed := strings.TrimSpace(buildCommand)
	if err = isValidName(&buildCommandTrimmed); err != nil {
		return ServiceConfiguration{}, err
	}

	serviceConfiguration.BuildCommand = buildCommandTrimmed

	// Start command
	fmt.Println("Start Command:")
	fmt.Print(">")
	startCommand, err5 := newReader.ReadString('\n')
	if err5 != nil {
		return ServiceConfiguration{}, err5
	}
	startCommandTrimmed := strings.TrimSpace(startCommand)
	if err = isValidName(&startCommandTrimmed); err != nil {
		return ServiceConfiguration{}, err
	}

	serviceConfiguration.StartCommand = startCommandTrimmed

	// Ports registration
	ports, err6 := addPorts(ports, newReader)
	if err6 != nil {
		return ServiceConfiguration{}, err6
	}
	serviceConfiguration.Ports = ports

	// Environement variables registration
	environmentVariables, err = addEnvironmentVariables(environmentVariables, newReader)
	if err != nil {
		return ServiceConfiguration{}, err
	}
	serviceConfiguration.EnvironmentVariables = environmentVariables

	return serviceConfiguration, nil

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
			environmentVariableSecret = strings.TrimRight(environmentVariableSecret, "\r\n")
			environmentVariables[environmentVariableTrimmed] = environmentVariableSecret
		} else if choice == "n" {
			flag = false
		}

	}
	return environmentVariables, nil

}

func configureInfrastructure(newReader *bufio.Reader) (InfrastructureConfiguration, error) {

	var infrastructureConfiguration InfrastructureConfiguration

	// VARIABLES DEFINTION
	var cpus int
	var memory int
	var replicas int
	var deploymentRegion DeploymentRegion

	cpus, err := addCpus(cpus, newReader)
	if err != nil {
		return InfrastructureConfiguration{}, err
	}
	infrastructureConfiguration.CPUs = cpus

	// Memory
	memory, err1 := addMemory(memory, newReader)
	if err1 != nil {
		return InfrastructureConfiguration{}, err1
	}
	infrastructureConfiguration.Memory = memory

	// Replicas
	replicas, err2 := addReplicas(replicas, newReader)
	if err2 != nil {
		return InfrastructureConfiguration{}, err2
	}
	infrastructureConfiguration.Replicas = replicas

	// Deployment Region (default: eu-west):
	// > [Enter]

	fmt.Println("Deployment Region (default: eu-west):")
	fmt.Print(">")

	deploymentRegionMenu := gocliselect.NewMenu("Select a deployment region:")

	// Europe
	deploymentRegionMenu.AddItem("Europe West", string(RegionEUWest))
	deploymentRegionMenu.AddItem("Europe Central", string(RegionEUCentral))
	deploymentRegionMenu.AddItem("Europe North", string(RegionEUNorth))
	deploymentRegionMenu.AddItem("Europe South", string(RegionEUSouth))

	// North America
	deploymentRegionMenu.AddItem("US East", string(RegionUSEast))
	deploymentRegionMenu.AddItem("US Central", string(RegionUSCentral))
	deploymentRegionMenu.AddItem("US West", string(RegionUSWest))
	deploymentRegionMenu.AddItem("Canada Central", string(RegionCACentral))
	deploymentRegionMenu.AddItem("Canada West", string(RegionCAWest))

	// South America
	deploymentRegionMenu.AddItem("South America East", string(RegionSAEast))
	deploymentRegionMenu.AddItem("South America West", string(RegionSAWest))

	// Africa
	deploymentRegionMenu.AddItem("Africa South", string(RegionAFSouth))

	// Middle East
	deploymentRegionMenu.AddItem("Middle East Central", string(RegionMECentral))
	deploymentRegionMenu.AddItem("Middle East West", string(RegionMEWest))

	// Asia
	deploymentRegionMenu.AddItem("Asia South", string(RegionAPSouth))
	deploymentRegionMenu.AddItem("Asia Southeast", string(RegionAPSoutheast))
	deploymentRegionMenu.AddItem("Asia Northeast", string(RegionAPNortheast))
	deploymentRegionMenu.AddItem("Asia East", string(RegionAPEast))

	// Oceania
	deploymentRegionMenu.AddItem("Oceania East", string(RegionOCEast))
	deploymentRegionMenu.AddItem("Oceania South", string(RegionOCSouth))

	deploymentRegionChoice := deploymentRegionMenu.Display()

	deploymentRegion = DeploymentRegion(deploymentRegionChoice)
	infrastructureConfiguration.DeploymentRegion = deploymentRegion

	return infrastructureConfiguration, nil

}

func addCpus(cpus int, newReader *bufio.Reader) (int, error) {

	// Number of CPUs
	// CPU (default: 1 CPU):
	// > 12

	// Error: CPU must be between 1 and 8.
	// Please enter a valid value:
	// > 4
	flag := true

	fmt.Println("CPU (default: 1 CPU):")
	fmt.Print(">")
	for flag {
		numberOfCpus, err := newReader.ReadString('\n')
		if err != nil {
			return 1, err

		}
		numberOfCpusTrimmed := strings.TrimSpace(numberOfCpus)
		if err = isValidName(&numberOfCpusTrimmed); err != nil {
			cpus = 1
			flag = false

		} else {
			var err1 error
			cpus, err1 = strconv.Atoi(numberOfCpusTrimmed)
			if err1 != nil {
				fmt.Println("Invalid input: please enter an integer.")
				fmt.Print(">")
				continue
			}
			if cpus > 8 || cpus < 1 {
				fmt.Println("Error: CPU must be between 1 and 8.")
				fmt.Println("Please enter a valid value")
				fmt.Print(">")

			} else {
				flag = false
			}

		}

	}

	return cpus, nil

}

func addMemory(memory int, newReader *bufio.Reader) (int, error) {

	// Memory
	// Memory (default: 512 MB):
	// >

	// Error: Memory allocation must be between 1 and 32768 MB.
	// Please enter a valid value:
	// > 560
	flag := true

	fmt.Println("Memory (default: 512 MB):")
	fmt.Print(">")
	for flag {
		numberOfMemory, err := newReader.ReadString('\n')
		if err != nil {
			return 512, err

		}
		numberOfMemoryTrimmed := strings.TrimSpace(numberOfMemory)
		if err = isValidName(&numberOfMemoryTrimmed); err != nil {
			memory = 512
			flag = false

		} else {
			var err1 error
			memory, err1 = strconv.Atoi(numberOfMemoryTrimmed)
			if err1 != nil {
				fmt.Println("Invalid input: please enter an integer.")
				fmt.Print(">")
				continue
			}
			if memory > 32768 || memory < 1 {
				fmt.Println("Error: Memory allocation must be between 1 and 32768 MB.")
				fmt.Println("Please enter a valid value")
				fmt.Print(">")

			} else {
				flag = false
			}

		}

	}

	return memory, nil

}

func addReplicas(replicas int, newReader *bufio.Reader) (int, error) {

	// Replicas
	// Replicas (default: 1 ):
	// >

	// Error: Replicas must be between 1 and 8.
	// Please enter a valid value:
	// > 5
	flag := true

	fmt.Println("Replicas (default: 1 ):")
	fmt.Print(">")
	for flag {
		replicasNumber, err := newReader.ReadString('\n')
		if err != nil {
			return 1, err

		}
		replicasTrimmed := strings.TrimSpace(replicasNumber)
		if err = isValidName(&replicasTrimmed); err != nil {
			replicas = 1
			flag = false

		} else {
			var err1 error
			replicas, err1 = strconv.Atoi(replicasTrimmed)
			if err1 != nil {
				fmt.Println("Invalid input: please enter an integer.")
				fmt.Print(">")
				continue
			}
			if replicas > 8 || replicas < 1 {
				fmt.Println("Error: Replicas must be between 1 and 8.")
				fmt.Println("Please enter a valid value")
				fmt.Print(">")

			} else {
				flag = false
			}

		}

	}

	return replicas, nil

}
