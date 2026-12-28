package init

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"github.com/nexidian/gocliselect"

	config "ankillus/pkg/configuration"
)

func configureInfrastructure(newReader *bufio.Reader) (config.InfrastructureConfiguration, error) {

	var infrastructureConfiguration config.InfrastructureConfiguration

	// CPUs
	cpus, err := addCpus(newReader)
	if err != nil {
		return config.InfrastructureConfiguration{}, err
	}

	infrastructureConfiguration.CPUs = cpus

	// Memory
	memory, err := addMemory(newReader)
	if err != nil {
		return config.InfrastructureConfiguration{}, err
	}

	infrastructureConfiguration.Memory = memory

	// Replicas
	replicas, err := addReplicas(newReader)
	if err != nil {
		return config.InfrastructureConfiguration{}, err
	}

	infrastructureConfiguration.Replicas = replicas

	// Deployment Region
	fmt.Println("Deployment Region (default: eu-west):")
	fmt.Print(">")

	deploymentRegionMenu := gocliselect.NewMenu("Select a deployment region:")

	// Europe
	deploymentRegionMenu.AddItem("Europe West", string(config.RegionEUWest))
	deploymentRegionMenu.AddItem("Europe Central", string(config.RegionEUCentral))
	deploymentRegionMenu.AddItem("Europe North", string(config.RegionEUNorth))
	deploymentRegionMenu.AddItem("Europe South", string(config.RegionEUSouth))

	// North America
	deploymentRegionMenu.AddItem("US East", string(config.RegionUSEast))
	deploymentRegionMenu.AddItem("US Central", string(config.RegionUSCentral))
	deploymentRegionMenu.AddItem("US West", string(config.RegionUSWest))
	deploymentRegionMenu.AddItem("Canada Central", string(config.RegionCACentral))
	deploymentRegionMenu.AddItem("Canada West", string(config.RegionCAWest))

	// South America
	deploymentRegionMenu.AddItem("South America East", string(config.RegionSAEast))
	deploymentRegionMenu.AddItem("South America West", string(config.RegionSAWest))

	// Africa
	deploymentRegionMenu.AddItem("Africa South", string(config.RegionAFSouth))

	// Middle East
	deploymentRegionMenu.AddItem("Middle East Central", string(config.RegionMECentral))
	deploymentRegionMenu.AddItem("Middle East West", string(config.RegionMEWest))

	// Asia
	deploymentRegionMenu.AddItem("Asia South", string(config.RegionAPSouth))
	deploymentRegionMenu.AddItem("Asia Southeast", string(config.RegionAPSoutheast))
	deploymentRegionMenu.AddItem("Asia Northeast", string(config.RegionAPNortheast))
	deploymentRegionMenu.AddItem("Asia East", string(config.RegionAPEast))

	// Oceania
	deploymentRegionMenu.AddItem("Oceania East", string(config.RegionOCEast))
	deploymentRegionMenu.AddItem("Oceania South", string(config.RegionOCSouth))

	deploymentRegionChoice := deploymentRegionMenu.Display()

	deploymentRegion := config.DeploymentRegion(deploymentRegionChoice)
	infrastructureConfiguration.DeploymentRegion = deploymentRegion

	return infrastructureConfiguration, nil
}

func addCpus(newReader *bufio.Reader) (int, error) {

	fmt.Println("CPU (default: 1 CPU):")
	fmt.Print(">")

	for {
		numberOfCpus, err := newReader.ReadString('\n')
		if err != nil {
			return 1, err
		}

		numberOfCpusTrimmed := strings.TrimSpace(numberOfCpus)

		if err = isValidName(&numberOfCpusTrimmed); err != nil {
			return 1, nil
		}

		cpus, err := strconv.Atoi(numberOfCpusTrimmed)
		if err != nil {
			fmt.Println("Invalid input: please enter an integer.")
			fmt.Print(">")
			continue
		}

		if cpus > 8 || cpus < 1 {
			fmt.Println("Error: CPU must be between 1 and 8.")
			fmt.Println("Please enter a valid value:")
			fmt.Print(">")
			continue
		}

		return cpus, nil
	}
}

func addMemory(newReader *bufio.Reader) (int, error) {

	fmt.Println("Memory (default: 512 MB):")
	fmt.Print(">")

	for {
		numberOfMemory, err := newReader.ReadString('\n')
		if err != nil {
			return 512, err
		}

		numberOfMemoryTrimmed := strings.TrimSpace(numberOfMemory)

		if err = isValidName(&numberOfMemoryTrimmed); err != nil {
			return 512, nil
		}

		memory, err := strconv.Atoi(numberOfMemoryTrimmed)
		if err != nil {
			fmt.Println("Invalid input: please enter an integer.")
			fmt.Print(">")
			continue
		}

		if memory > 32768 || memory < 1 {
			fmt.Println("Error: Memory allocation must be between 1 and 32768 MB.")
			fmt.Println("Please enter a valid value:")
			fmt.Print(">")
			continue
		}

		return memory, nil
	}
}

func addReplicas(newReader *bufio.Reader) (int, error) {

	fmt.Println("Replicas (default: 1):")
	fmt.Print(">")

	for {
		replicasNumber, err := newReader.ReadString('\n')
		if err != nil {
			return 1, err
		}

		replicasTrimmed := strings.TrimSpace(replicasNumber)

		if err = isValidName(&replicasTrimmed); err != nil {
			return 1, nil
		}

		replicas, err := strconv.Atoi(replicasTrimmed)
		if err != nil {
			fmt.Println("Invalid input: please enter an integer.")
			fmt.Print(">")
			continue
		}

		if replicas > 8 || replicas < 1 {
			fmt.Println("Error: Replicas must be between 1 and 8.")
			fmt.Println("Please enter a valid value:")
			fmt.Print(">")
			continue
		}

		return replicas, nil
	}
}
