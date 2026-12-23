package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Print a friendly greeting",
	// Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var projectName string
		fmt.Println("Project Name: ")
		fmt.Scan(&projectName)
		if err := isValidName(&projectName); err != nil {
			return err
		}
		return nil
	},
}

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
