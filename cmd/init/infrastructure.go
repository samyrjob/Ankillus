package init

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"github.com/nexidian/gocliselect"
)

func configureInfrastructure(newReader *bufio.Reader) (InfrastructureConfiguration, error) {

	var infrastructureConfiguration InfrastructureConfiguration

	// CPUs
	cpus, err := addCpus(newReader)
	if err != nil {
		return InfrastructureConfiguration{}, err
	}

	infrastructureConfiguration.CPUs = cpus

	// Memory
	memory, err := addMemory(newReader)
	if err != nil {
		return InfrastructureConfiguration{}, err
	}

	infrastructureConfiguration.Memory = memory

	// Replicas
	replicas, err := addReplicas(newReader)
	if err != nil {
		return InfrastructureConfiguration{}, err
	}

	infrastructureConfiguration.Replicas = replicas

	// Deployment Region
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

	deploymentRegion := DeploymentRegion(deploymentRegionChoice)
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
